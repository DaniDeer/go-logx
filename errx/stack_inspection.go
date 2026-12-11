package errx

import (
	"reflect"
	"runtime"
	"slices"
)

const maxStackFrames = 32

// stackInspection separates stack presence from normalization.
//
// A present stack may have no normalized frames when its external
// representation is unsupported or its program counters are invalid.
type stackInspection struct {
	present bool
	frames  []StackFrame
}

// inspectStack inspects only the supplied error node.
//
// It deliberately does not unwrap errors or use errors.As.
// Tree traversal is the responsibility of walkErrorTree.
func inspectStack(err error) stackInspection {
	if err == nil {
		return stackInspection{}
	}

	rv := reflect.ValueOf(err)

	if isNilStackValue(rv) {
		return stackInspection{}
	}

	if provider, ok := err.(stackProvider); ok {
		if frames := provider.StackFrames(); len(frames) > 0 {
			return stackInspection{
				present: true,
				frames:  cloneBoundedFrames(frames),
			}
		}
	}

	if tracer, ok := err.(stackTracer); ok {
		return inspectStackValue(
			reflect.ValueOf(tracer.StackTrace()),
		)
	}

	// External libraries may expose a concrete StackTrace return
	// type that cannot satisfy StackTrace() any.
	method := rv.MethodByName("StackTrace")

	if !method.IsValid() {
		return stackInspection{}
	}

	mt := method.Type()

	if mt.NumIn() != 0 ||
		mt.NumOut() != 1 ||
		mt.IsVariadic() {
		return stackInspection{}
	}

	return inspectStackValue(method.Call(nil)[0])
}

// inspectStackValue preserves detection of non-empty external
// representations while normalizing only supported formats.
func inspectStackValue(rv reflect.Value) stackInspection {
	if !rv.IsValid() {
		return stackInspection{}
	}

	for rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return stackInspection{}
		}

		rv = rv.Elem()
	}

	if isNilStackValue(rv) {
		return stackInspection{}
	}

	if !stackValueNonEmpty(rv) {
		return stackInspection{}
	}

	result := stackInspection{
		present: true,
	}

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		result.frames = normalizeStackSequence(rv)
	}

	return result
}

// normalizeStackSequence supports normalized StackFrame values
// and sequences of return program counters, including named types.
func normalizeStackSequence(rv reflect.Value) []StackFrame {
	if rv.Len() == 0 {
		return nil
	}

	limit := min(rv.Len(), maxStackFrames)
	frameType := reflect.TypeFor[StackFrame]()
	elementType := rv.Type().Elem()

	if elementType == frameType {
		frames := make([]StackFrame, 0, limit)

		for i := range limit {
			frames = append(
				frames,
				rv.Index(i).Interface().(StackFrame),
			)
		}

		return frames
	}

	if elementType.Kind() != reflect.Uintptr {
		return nil
	}

	pcs := make([]uintptr, 0, limit)

	for i := range limit {
		pc := uintptr(rv.Index(i).Uint())

		if pc == 0 {
			continue
		}

		pcs = append(pcs, pc)
	}

	return normalizeStackPCs(pcs)
}

// normalizeStackPCs resolves return program counters without
// manufacturing frames for unresolved addresses.
func normalizeStackPCs(pcs []uintptr) []StackFrame {
	if len(pcs) == 0 {
		return nil
	}

	pcs = pcs[:min(len(pcs), maxStackFrames)]

	iterator := runtime.CallersFrames(pcs)
	var frames []StackFrame

	for len(frames) < maxStackFrames {
		frame, more := iterator.Next()

		if frame.Function != "" &&
			frame.File != "" &&
			frame.Line > 0 {
			frames = append(frames, StackFrame{
				Function: frame.Function,
				File:     frame.File,
				Line:     frame.Line,
			})
		}

		if !more {
			break
		}
	}

	return frames
}

// cloneBoundedFrames preserves ownership without copying an
// unbounded number of frames returned by an external provider.
func cloneBoundedFrames(frames []StackFrame) []StackFrame {
	if len(frames) == 0 {
		return nil
	}

	return slices.Clone(
		frames[:min(len(frames), maxStackFrames)],
	)
}

// isNilStackValue handles typed nil values without invoking
// provider methods on nil receivers.
func isNilStackValue(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Chan,
		reflect.Func,
		reflect.Interface,
		reflect.Map,
		reflect.Pointer,
		reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

// stackValueNonEmpty preserves the existing external stack
// presence contract independently of normalization support.
func stackValueNonEmpty(rv reflect.Value) bool {
	if !rv.IsValid() {
		return false
	}

	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		return rv.Len() > 0
	case reflect.Pointer,
		reflect.Interface,
		reflect.Map,
		reflect.Chan,
		reflect.Func:
		return !rv.IsNil()
	default:
		return true
	}
}
