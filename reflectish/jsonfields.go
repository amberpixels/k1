package reflectish

import (
	"reflect"
	"slices"
	"strings"
)

// JSONFields lists the fields of struct type t by the name their json tag
// gives them: the tag text before the first comma. Pointer types are
// dereferenced first; any other non-struct type panics.
//
// Field selection mirrors what encoding/json marshals: fields tagged "-" and
// unexported fields are skipped, an untagged embedded struct (or pointer to
// one) has its fields promoted, and a name claimed at several depths goes to
// the shallowest, a tagged field beating an untagged one at the same depth and
// a remaining tie dropping the name. Fields with no json name of their own
// (no tag, or a tag such as ",omitempty") take part in that resolution but are
// left out of the result.
//
// Each returned StructField carries its full Index path, so
// v.FieldByIndex(f.Index) reaches a promoted field directly.
func JSONFields(t reflect.Type) map[string]reflect.StructField {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		panic("reflectish.JSONFields: " + t.String() + " is not a struct type")
	}

	type walk struct {
		typ   reflect.Type
		index []int
	}

	result := map[string]reflect.StructField{}
	claimed := map[string]bool{} // names settled at a shallower depth
	visited := map[reflect.Type]bool{}

	next := []walk{{typ: t}}
	nextCount := map[reflect.Type]int{t: 1}
	for len(next) > 0 {
		current, count := next, nextCount
		next, nextCount = nil, map[reflect.Type]int{}

		level := map[string][]jsonCandidate{}
		for _, w := range current {
			if visited[w.typ] {
				continue
			}
			visited[w.typ] = true

			for i := range w.typ.NumField() {
				sf := w.typ.Field(i)
				ft := sf.Type
				if ft.Name() == "" && ft.Kind() == reflect.Pointer {
					ft = ft.Elem()
				}
				if sf.Anonymous {
					if !sf.IsExported() && ft.Kind() != reflect.Struct {
						continue
					}
				} else if !sf.IsExported() {
					continue
				}

				tag := sf.Tag.Get("json")
				if tag == "-" {
					continue
				}
				name, _, _ := strings.Cut(tag, ",")
				index := append(slices.Clone(w.index), i)

				if name == "" && sf.Anonymous && ft.Kind() == reflect.Struct {
					// Promoted: its fields are explored one depth further down.
					nextCount[ft]++
					if nextCount[ft] == 1 {
						next = append(next, walk{typ: ft, index: index})
					}
					continue
				}

				tagged := name != ""
				if !tagged {
					name = sf.Name
				}
				sf.Index = index
				c := jsonCandidate{field: sf, tagged: tagged}
				level[name] = append(level[name], c)
				// A type reached more than once at this depth makes each of its
				// fields ambiguous, as encoding/json treats it.
				if count[w.typ] > 1 {
					level[name] = append(level[name], c)
				}
			}
		}

		for name, cands := range level {
			if claimed[name] {
				continue
			}
			claimed[name] = true

			if winner, ok := dominant(cands); ok && winner.tagged {
				result[name] = winner.field
			}
		}
	}

	return result
}

type jsonCandidate struct {
	field  reflect.StructField
	tagged bool
}

// dominant picks the one candidate for a name at a single depth: the only
// one, else the only tagged one; any other tie has no winner.
func dominant(cands []jsonCandidate) (jsonCandidate, bool) {
	if len(cands) == 1 {
		return cands[0], true
	}
	var (
		winner jsonCandidate
		tagged int
	)
	for _, c := range cands {
		if c.tagged {
			winner = c
			tagged++
		}
	}
	return winner, tagged == 1
}
