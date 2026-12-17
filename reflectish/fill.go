package reflectish

import (
	"reflect"
	"time"
)

// fillTime is the instant Fill writes into every time.Time.
var fillTime = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

// maxFillVisits is how many times one struct type may sit on the current fill
// path. Two lets a self-referencing field be filled once before it stops.
const maxFillVisits = 2

// Fill sets every exported field reachable from v to a non-zero sample, so a
// test can populate a value fully, convert it, and check nothing was dropped.
// v must be settable; Fill panics otherwise.
//
// Samples: a new value behind each pointer, one element in each slice, every
// element of an array, one entry in each map, "x" for strings, 1 for every
// number kind, true for bools, and 2026-01-02T03:04:05Z for time.Time.
// Interface, chan, func and unsafe pointer values are left nil, having no
// sensible sample.
//
// A struct type already on the current path twice is left zero, so a
// self-referencing type is filled one level deep and then stops.
func Fill(v reflect.Value) {
	if !v.CanSet() {
		what := "the invalid Value"
		if v.IsValid() {
			what = "a value of type " + v.Type().String()
		}
		panic("reflectish.Fill: " + what + " is not settable")
	}
	fill(v, map[reflect.Type]int{})
}

// Filled returns a T with every exported field set, as Fill does.
func Filled[T any]() T {
	var t T
	Fill(reflect.ValueOf(&t).Elem())
	return t
}

var timeType = reflect.TypeFor[time.Time]()

func fill(v reflect.Value, onPath map[reflect.Type]int) {
	if v.Kind() != reflect.Struct && !v.CanSet() {
		return
	}

	//nolint:exhaustive // Interface, Chan, Func and UnsafePointer stay nil.
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1)
	case reflect.Complex64, reflect.Complex128:
		v.SetComplex(1)
	case reflect.String:
		v.SetString("x")
	case reflect.Pointer:
		if blocked(v.Type().Elem(), onPath) {
			return
		}
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), onPath)
	case reflect.Slice:
		if blocked(v.Type().Elem(), onPath) {
			return
		}
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0), onPath)
	case reflect.Array:
		for i := range v.Len() {
			fill(v.Index(i), onPath)
		}
	case reflect.Map:
		if blocked(v.Type().Key(), onPath) || blocked(v.Type().Elem(), onPath) {
			return
		}
		key := reflect.New(v.Type().Key()).Elem()
		fill(key, onPath)
		elem := reflect.New(v.Type().Elem()).Elem()
		fill(elem, onPath)
		m := reflect.MakeMapWithSize(v.Type(), 1)
		m.SetMapIndex(key, elem)
		v.Set(m)
	case reflect.Struct:
		fillStruct(v, onPath)
	}
}

func fillStruct(v reflect.Value, onPath map[reflect.Type]int) {
	t := v.Type()
	if t == timeType {
		if v.CanSet() {
			v.Set(reflect.ValueOf(fillTime))
		}
		return
	}

	onPath[t]++
	defer func() { onPath[t]-- }()

	for i := range t.NumField() {
		// An unexported embedded struct is walked too: its exported fields are
		// promoted, and reflect lets them be set.
		if f := t.Field(i); f.IsExported() || f.Anonymous {
			fill(v.Field(i), onPath)
		}
	}
}

// blocked reports whether filling a value of type t would enter a struct type
// that already sits on the path as often as allowed.
func blocked(t reflect.Type, onPath map[reflect.Type]int) bool {
	for {
		switch t.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			t = t.Elem()
		case reflect.Map:
			if blocked(t.Key(), onPath) {
				return true
			}
			t = t.Elem()
		case reflect.Struct:
			return onPath[t] >= maxFillVisits
		default:
			return false
		}
	}
}
