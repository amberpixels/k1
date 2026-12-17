package reflectish_test

import (
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/amberpixels/k1/reflectish"
	"github.com/expectto/be"
)

type nested struct {
	Label string
}

type everyKind struct {
	Bool       bool
	Int        int
	Int8       int8
	Int16      int16
	Int32      int32
	Int64      int64
	Uint       uint
	Uint8      uint8
	Uint16     uint16
	Uint32     uint32
	Uint64     uint64
	Uintptr    uintptr
	Float32    float32
	Float64    float64
	Complex64  complex64
	Complex128 complex128
	String     string
	Time       time.Time
	Ptr        *int
	PtrPtr     **string
	Slice      []nested
	Array      [2]nested
	Map        map[string]*nested
	Struct     nested
	StructPtr  *nested

	Interface any
	Chan      chan int
	Func      func()
	Unsafe    unsafe.Pointer

	private string //nolint:unused // proves unexported fields stay untouched
}

type embeddedHidden struct {
	nested

	Own string
}

type tree struct {
	Name     string
	Parent   *tree
	Children []tree
	ByName   map[string]tree
}

func TestFill(t *testing.T) {
	t.Run("sets every exported field of every fillable kind", func(t *testing.T) {
		v := reflect.ValueOf(reflectish.Filled[everyKind]())

		for i := range v.NumField() {
			f := v.Type().Field(i)
			switch f.Name {
			case "Interface", "Chan", "Func", "Unsafe", "private":
				be.Expect(t, v.Field(i).IsZero()).To(be.True())
			default:
				be.Expect(t, v.Field(i).IsZero()).To(be.False())
			}
		}
	})

	t.Run("uses the documented samples", func(t *testing.T) {
		got := reflectish.Filled[everyKind]()

		be.Expect(t, got.String).To(be.Eq("x"))
		be.Expect(t, got.Int).To(be.Eq(1))
		be.Expect(t, got.Float64).To(be.Eq(1.0))
		be.Expect(t, got.Bool).To(be.True())
		be.Expect(t, *got.Ptr).To(be.Eq(1))
		be.Expect(t, **got.PtrPtr).To(be.Eq("x"))
		be.Expect(t, got.Slice).To(be.Eq([]nested{{Label: "x"}}))
		be.Expect(t, got.Array).To(be.Eq([2]nested{{Label: "x"}, {Label: "x"}}))
		be.Expect(t, *got.Map["x"]).To(be.Eq(nested{Label: "x"}))
		be.Expect(t, got.Time).To(be.Eq(time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)))
	})

	t.Run("fills exported fields promoted from an unexported embedded struct", func(t *testing.T) {
		got := reflectish.Filled[embeddedHidden]()

		be.Expect(t, got.Label).To(be.Eq("x"))
		be.Expect(t, got.Own).To(be.Eq("x"))
	})

	t.Run("fills a value in place through reflect", func(t *testing.T) {
		var n nested
		reflectish.Fill(reflect.ValueOf(&n).Elem())

		be.Expect(t, n.Label).To(be.Eq("x"))
	})

	t.Run("fills a self-referencing field once, then stops", func(t *testing.T) {
		got := reflectish.Filled[tree]()

		be.Expect(t, got.Parent).NotTo(be.Nil())
		be.Expect(t, got.Parent.Name).To(be.Eq("x"))
		be.Expect(t, got.Parent.Parent).To(be.Nil())
		be.Expect(t, got.Children).To(be.HaveLength(1))
		be.Expect(t, got.Children[0].Children).To(be.Nil())
		be.Expect(t, got.ByName).To(be.HaveLength(1))
		be.Expect(t, got.ByName["x"].ByName).To(be.Nil())
	})

	t.Run("panics on a value that is not settable", func(t *testing.T) {
		be.Expect(t, func() { reflectish.Fill(reflect.ValueOf(nested{})) }).To(be.Panic())
		be.Expect(t, func() { reflectish.Fill(reflect.Value{}) }).To(be.Panic())
	})
}
