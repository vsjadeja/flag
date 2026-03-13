package flag

import (
	"testing"
)

func TestDeclareIn(t *testing.T) {
	flags := struct {
		Int     int
		Int32   int32
		Int64   int64
		Float32 float32
		Float64 float64
		Str     string
		MapSI   map[string]int
	}{}
	cases := [...]struct {
		P     interface{}
		Value interface{}
		Name  string
	}{
		{&flags.Int, 1, `int`},
		{&flags.Int32, 2, `int32`},
		{&flags.Int64, 3, `int64`},
		{&flags.Float32, 3.5, `float32`},
		{&flags.Float64, 2.71828, `float64`},
		{&flags.MapSI, map[string]int{}, `map-si`},
	}
	f := new(FlagSet)

	for _, c := range cases {
		DeclareIn(f, c.P, c.Value, c.Name, ``, ``)
		if out := f.Lookup(c.Name); out == nil {
			t.Errorf("flag not found: %s\n", c.Name)
		}
	}
}
