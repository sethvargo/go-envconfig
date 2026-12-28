// Copyright The envconfig Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package envconfig

import (
	"context"
	"encoding"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// fuzzByte is a named byte without a custom decoder.
type fuzzByte uint8

func FuzzProcessWithTypes(f *testing.F) {
	bases := []reflect.Type{
		reflect.TypeFor[string](),
		reflect.TypeFor[int](),
		reflect.TypeFor[uint8](),
		reflect.TypeFor[fuzzByte](),

		// Custom decoders
		reflect.TypeFor[byteLevel](),
		reflect.TypeFor[Level](),
		reflect.TypeFor[CustomDecoderType](),
	}

	// Build every combination of pointers, slices, and maps, up to three levels
	// deep.
	types := bases
	level := bases
	for range 3 {
		var next []reflect.Type
		for _, typ := range level {
			next = append(next,
				reflect.PointerTo(typ),
				reflect.SliceOf(typ),
				reflect.MapOf(reflect.TypeFor[string](), typ))
		}
		types = append(types, next...)
		level = next
	}

	for i := range types {
		f.Add(uint(i), false, "")
		for _, val := range []string{
			"", "7", "7, 8", "low", "low,high", "info,error",
			"k:7", "a:7,b:8", "k:low", "k:info", "k:k:7", "k:k:k:7",
		} {
			f.Add(uint(i), true, val)
		}
	}

	f.Fuzz(func(t *testing.T, i uint, set bool, val string) {
		t.Parallel()

		typ := types[i%uint(len(types))]
		target := reflect.New(reflect.StructOf([]reflect.StructField{
			{
				Name: "Field",
				Type: typ,
				Tag:  `env:"FIELD"`,
			},
		}))

		m := make(map[string]string)
		if set {
			m["FIELD"] = val
		}

		ctx := t.Context()
		err := ProcessWith(ctx, &Config{
			Target:   target.Interface(),
			Lookuper: MapLookuper(m),
		})
		got := target.Elem().Field(0)

		// Unset variables never run decoders. Pointers are initialized, unless they
		// point to a custom decoder that is not a struct.
		if !set {
			if err != nil {
				t.Fatalf("expected no error for unset %s (got %v)", typ, err)
			}

			base, isDecoder := testBaseType(typ)
			wantNil := isDecoder && base.Kind() != reflect.Struct
			for got.Kind() == reflect.Pointer {
				if got, want := got.IsNil(), wantNil; got != want {
					t.Fatalf("expected unset %s to be nil: %t (got %t)", typ, want, got)
				}
				if got.IsNil() {
					return
				}
				got = got.Elem()
			}
			if !got.IsZero() {
				t.Errorf("expected unset %s to be zero (got %#v)", typ, got)
			}
			return
		}

		want, wantErr := testDecode(ctx, typ, val)
		if (err != nil) != (wantErr != nil) {
			t.Fatalf("expected error for %s from %q to be %v (got %v)", typ, val, wantErr, err)
		}
		if err != nil {
			return
		}

		opts := cmp.AllowUnexported(CustomDecoderType{})
		if diff := cmp.Diff(want.Interface(), got.Interface(), opts); diff != "" {
			t.Errorf("%s from %q mismatch (-want, +got):\n%s", typ, val, diff)
		}
	})
}

// testBaseType returns the type that typ points to, through any number of
// pointers, and whether it has a custom decoder.
func testBaseType(typ reflect.Type) (reflect.Type, bool) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}

	switch reflect.Zero(reflect.PointerTo(typ)).Interface().(type) {
	case DecoderCtx, encoding.TextUnmarshaler:
		return typ, true
	default:
		return typ, false
	}
}

// testDecode decodes a field of the given type. An empty value sets the field to
// its zero value, unless there is a custom decoder.
func testDecode(ctx context.Context, typ reflect.Type, val string) (reflect.Value, error) {
	if _, isDecoder := testBaseType(typ); !isDecoder && val == "" {
		return reflect.Zero(typ), nil
	}
	return testDecodeValue(ctx, typ, val)
}

// testDecodeValue is a simpler version of processField, for the types that are
// used in tests.
func testDecodeValue(ctx context.Context, typ reflect.Type, val string) (reflect.Value, error) {
	ptr := reflect.New(typ)
	v := ptr.Elem()

	switch d := ptr.Interface().(type) {
	case DecoderCtx:
		return v, d.EnvDecode(ctx, val)
	case encoding.TextUnmarshaler:
		return v, d.UnmarshalText([]byte(val))
	}

	if val == "" && typ.Kind() != reflect.Pointer {
		return v, nil
	}

	switch typ.Kind() {
	case reflect.Pointer:
		elem, err := testDecodeValue(ctx, typ.Elem(), val)
		if err != nil {
			return v, err
		}
		v.Set(elem.Addr())
	case reflect.String:
		v.SetString(val)
	case reflect.Int:
		i, err := strconv.ParseInt(val, 0, typ.Bits())
		if err != nil {
			return v, err
		}
		v.SetInt(i)
	case reflect.Uint8:
		i, err := strconv.ParseUint(val, 0, typ.Bits())
		if err != nil {
			return v, err
		}
		v.SetUint(i)
	case reflect.Slice:
		// Bytes are not split, unless they have a custom decoder.
		if typ.Elem() == reflect.TypeFor[uint8]() || typ.Elem() == reflect.TypeFor[fuzzByte]() {
			v.SetBytes([]byte(val))
			break
		}

		for _, item := range strings.Split(val, ",") {
			elem, err := testDecodeValue(ctx, typ.Elem(), strings.TrimSpace(item))
			if err != nil {
				return v, err
			}
			v.Set(reflect.Append(v, elem))
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(typ))
		for _, item := range strings.Split(val, ",") {
			mKey, mVal, ok := strings.Cut(item, ":")
			if !ok {
				return v, ErrInvalidMapItem
			}

			elem, err := testDecodeValue(ctx, typ.Elem(), strings.TrimSpace(mVal))
			if err != nil {
				return v, err
			}
			v.SetMapIndex(reflect.ValueOf(strings.TrimSpace(mKey)), elem)
		}
	}
	return v, nil
}
