package reflectish_test

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/amberpixels/k1/reflectish"
	"github.com/expectto/be"
)

type plainFields struct {
	ID       int    `json:"id"`
	Name     string `json:"name,omitempty"`
	Skipped  string `json:"-"`
	Untagged string
	OptsOnly string `json:",omitempty"`
	hidden   string `json:"hidden"` //nolint:govet,staticcheck,unused // proves unexported fields are skipped
}

type Base struct {
	Created string `json:"created"`
	Shared  string `json:"shared"`
}

type Extra struct {
	Note string `json:"note"`
}

type embedding struct {
	Base
	*Extra

	Shared string `json:"shared"` // shallower than Base.Shared, so it wins
	Title  string `json:"title"`
}

type Tagged struct {
	Inner string `json:"inner"`
}

type taggedEmbed struct {
	Tagged `json:"tagged"`
}

type unexportedInner struct {
	Deep string `json:"deep"`
}

type unexportedEmbed struct {
	unexportedInner
}

type Left struct {
	Clash string `json:"clash"`
	Wins  string `json:"Wins"`
}

type Right struct {
	Clash string `json:"clash"`
	Wins  string // its Go name is the json name Left.Wins is tagged with
}

type ambiguous struct {
	Left
	Right //nolint:govet // the repeated "clash" tag is the case under test
}

type UntaggedShadow struct {
	Name string `json:"Name"`
}

type shadowedByUntagged struct {
	UntaggedShadow

	Name string
}

type node struct {
	Value string `json:"value"`
	Next  *node  `json:"next"`
}

func keys(m map[string]reflect.StructField) []string {
	return slices.Sorted(maps.Keys(m))
}

func TestJSONFields(t *testing.T) {
	t.Run("lists tagged fields by their json name", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[plainFields]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"id", "name"}))
		be.Expect(t, fields["name"].Name).To(be.Eq("Name"))
	})

	t.Run("accepts a pointer to a struct type", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[**plainFields]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"id", "name"}))
	})

	t.Run("promotes untagged embedded structs, the shallowest name winning", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[embedding]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"created", "note", "shared", "title"}))
		be.Expect(t, fields["shared"].Index).To(be.Eq([]int{2}))
		be.Expect(t, fields["created"].Index).To(be.Eq([]int{0, 0}))
		be.Expect(t, fields["note"].Index).To(be.Eq([]int{1, 0}))
	})

	t.Run("gives promoted fields an Index that FieldByIndex can follow", func(t *testing.T) {
		v := reflect.ValueOf(embedding{Base: Base{Created: "today"}})
		f := reflectish.JSONFields(v.Type())["created"]

		be.Expect(t, v.FieldByIndex(f.Index).String()).To(be.Eq("today"))
	})

	t.Run("treats a tagged embedded struct as a named field", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[taggedEmbed]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"tagged"}))
	})

	t.Run("promotes fields of an unexported embedded struct", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[unexportedEmbed]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"deep"}))
	})

	t.Run("drops a name two fields claim at the same depth, unless one is tagged", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[ambiguous]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"Wins"}))
		be.Expect(t, fields["Wins"].Index).To(be.Eq([]int{0, 1}))
	})

	t.Run("lets a shallower untagged field shadow a deeper tagged one", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[shadowedByUntagged]())

		be.Expect(t, fields).To(be.Empty())
	})

	t.Run("handles a self-referencing type", func(t *testing.T) {
		fields := reflectish.JSONFields(reflect.TypeFor[node]())

		be.Expect(t, keys(fields)).To(be.Eq([]string{"next", "value"}))
	})

	t.Run("panics on a non-struct type", func(t *testing.T) {
		be.Expect(t, func() { reflectish.JSONFields(reflect.TypeFor[*int]()) }).To(be.Panic())
	})
}

type marshalled struct {
	Base
	*Extra
	Tagged `json:"tagged"`

	Shared string            `json:"shared"`
	Count  uint8             `json:"count,omitempty"`
	Items  []string          `json:"items"`
	Lookup map[string]string `json:"lookup"`
	Next   *node             `json:"next"`
}

// For types whose every written field is tagged, the keys json.Marshal writes
// for a fully set value are exactly the keys JSONFields lists. This proves the
// helper follows encoding/json rather than our idea of it.
func TestJSONFieldsMatchesMarshal(t *testing.T) {
	for _, tc := range []struct {
		name string
		val  any
	}{
		{"embedding", reflectish.Filled[embedding]()},
		{"tagged embed", reflectish.Filled[taggedEmbed]()},
		{"unexported embed", reflectish.Filled[unexportedEmbed]()},
		{"ambiguous", reflectish.Filled[ambiguous]()},
		{"marshalled", reflectish.Filled[marshalled]()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.val)
			be.Expect(t, err).To(be.Nil())

			var written map[string]any
			be.Expect(t, json.Unmarshal(raw, &written)).To(be.Nil())

			fields := reflectish.JSONFields(reflect.TypeOf(tc.val))
			be.Expect(t, slices.Sorted(maps.Keys(written))).To(be.Eq(keys(fields)))
		})
	}
}
