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
	"encoding/base64"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/google/go-cmp/cmp"
)

var _ DecoderCtx = (*CustomDecoderType)(nil)

// CustomDecoderType is used to test custom decoding using DecoderCtx.
type CustomDecoderType struct {
	value string
}

func (c *CustomDecoderType) EnvDecode(ctx context.Context, val string) error {
	c.value = "CUSTOM-" + val
	return nil
}

var (
	_ Lookuper            = (*unwrappableTestLookuper)(nil)
	_ unwrappableLookuper = (*unwrappableTestLookuper)(nil)
)

// unwrappableTestLookuper decorates another lookuper and exposes it via
// Unwrap, like a custom decorating lookuper would.
type unwrappableTestLookuper struct {
	l Lookuper
}

func (u *unwrappableTestLookuper) Lookup(key string) (string, bool) {
	return u.l.Lookup(key)
}

func (u *unwrappableTestLookuper) Unwrap() Lookuper {
	return u.l
}

var (
	_ Lookuper      = (*keyedTestLookuper)(nil)
	_ keyedLookuper = (*keyedTestLookuper)(nil)
)

// keyedTestLookuper decorates another lookuper and forwards the keyed
// extension to it via Key.
type keyedTestLookuper struct {
	l Lookuper
}

func (k *keyedTestLookuper) Lookup(key string) (string, bool) {
	return k.l.Lookup(key)
}

func (k *keyedTestLookuper) Key(key string) string {
	if keyer, ok := k.l.(keyedLookuper); ok {
		return keyer.Key(key)
	}
	return key
}

// Level mirrors Zap's level marshalling to reproduce an issue for tests.
type Level int8

const (
	LevelDebug Level = 0
	LevelInfo  Level = 5
	LevelError Level = 100
)

func (l *Level) UnmarshalText(text []byte) error {
	switch string(text) {
	case "debug":
		*l = LevelDebug
		return nil
	case "info", "": // default
		*l = LevelInfo
		return nil
	case "error":
		*l = LevelError
		return nil
	default:
		return fmt.Errorf("unknown level %s", string(text))
	}
}

type byteLevel uint8

var errUnknownByteLevel = errors.New("unknown byte level")

func (l *byteLevel) EnvDecode(_ context.Context, input string) error {
	switch input {
	case "low":
		*l = 1
	case "high":
		*l = 2
	default:
		return errUnknownByteLevel
	}
	return nil
}

var (
	_ encoding.BinaryUnmarshaler = (*CustomStdLibDecodingType)(nil)
	_ encoding.TextUnmarshaler   = (*CustomStdLibDecodingType)(nil)
	_ json.Unmarshaler           = (*CustomStdLibDecodingType)(nil)
	_ gob.GobDecoder             = (*CustomStdLibDecodingType)(nil)
)

// CustomStdLibDecodingType is used to test custom decoding using the standard
// library custom unmarshaling interfaces.
type CustomStdLibDecodingType struct {
	// used to control implementations
	implementsTextUnmarshaler   bool
	implementsBinaryUnmarshaler bool
	implementsJSONUnmarshaler   bool
	implementsGobDecoder        bool

	value string
}

// Equal returns whether the decoded values are equal.
func (c CustomStdLibDecodingType) Equal(c2 CustomStdLibDecodingType) bool {
	return c.value == c2.value
}

func (c *CustomStdLibDecodingType) UnmarshalBinary(data []byte) error {
	if !c.implementsBinaryUnmarshaler {
		return errors.New("binary unmarshaler not implemented")
	}
	c.value = "BINARY-" + string(data)
	return nil
}

func (c *CustomStdLibDecodingType) UnmarshalText(text []byte) error {
	if !c.implementsTextUnmarshaler {
		return errors.New("text unmarshaler not implemented")
	}
	c.value = "TEXT-" + string(text)
	return nil
}

func (c *CustomStdLibDecodingType) UnmarshalJSON(data []byte) error {
	if !c.implementsJSONUnmarshaler {
		return errors.New("JSON unmarshaler not implemented")
	}
	c.value = "JSON-" + string(data)
	return nil
}

func (c *CustomStdLibDecodingType) GobDecode(data []byte) error {
	if !c.implementsGobDecoder {
		return errors.New("Gob decoder not implemented")
	}
	c.value = "GOB-" + string(data)
	return nil
}

var (
	_ DecoderCtx                 = (*CustomTypeError)(nil)
	_ encoding.BinaryUnmarshaler = (*CustomTypeError)(nil)
	_ gob.GobDecoder             = (*CustomTypeError)(nil)
	_ json.Unmarshaler           = (*CustomTypeError)(nil)
	_ encoding.TextUnmarshaler   = (*CustomTypeError)(nil)
)

// CustomTypeError returns a "broken" error via the custom decoder.
type CustomTypeError struct {
	Field string
}

func (c *CustomTypeError) EnvDecode(ctx context.Context, val string) error {
	return fmt.Errorf("broken")
}

func (c *CustomTypeError) UnmarshalBinary(data []byte) error {
	return fmt.Errorf("must never be returned")
}

func (c *CustomTypeError) GobDecode(data []byte) error {
	return fmt.Errorf("must never be returned")
}

func (c *CustomTypeError) UnmarshalJSON(data []byte) error {
	return fmt.Errorf("must never be returned")
}

func (c *CustomTypeError) UnmarshalText(text []byte) error {
	return fmt.Errorf("must never be returned")
}

// valueMutatorFunc is used for testing mutators.
var valueMutatorFunc MutatorFunc = func(ctx context.Context, oKey, rKey, oVal, rVal string) (string, bool, error) {
	return fmt.Sprintf("MUTATED_%s", rVal), false, nil
}

type CustomMutator struct{}

func (m *CustomMutator) EnvMutate(ctx context.Context, oKey, rKey, oVal, rVal string) (string, bool, error) {
	return fmt.Sprintf("CUSTOM_MUTATED_%s", rVal), false, nil
}

// Electron > Lepton > Quark
type Electron struct {
	Name   string `env:"ELECTRON_NAME"`
	Lepton *Lepton
}

type Lepton struct {
	Name  string `env:"LEPTON_NAME"`
	Quark *Quark
}

type Quark struct {
	Value int8 `env:"QUARK_VALUE"`
}

// Sandwich > Bread > Meat
type Sandwich struct {
	Name  string `env:"SANDWICH_NAME"`
	Bread Bread
}

type Bread struct {
	Name string `env:"BREAD_NAME"`
	Meat Meat
}

type Meat struct {
	Type string `env:"MEAT_TYPE"`
}

// Prefixes
type TV struct {
	Remote *Remote `env:",prefix=TV_"`
	Name   string  `env:"NAME"`
}

type VCR struct {
	Remote Remote `env:",prefix=VCR_"`
	Name   string `env:"NAME"`
}

type Remote struct {
	Button *Button `env:",prefix=REMOTE_BUTTON_"`
	Name   string  `env:"REMOTE_NAME,required"`
	Power  bool    `env:"POWER"`
}

type Button struct {
	Name string `env:"NAME, default=POWER"`
}

type SliceStruct struct {
	Field []string `env:"FIELD"`
}

type MapStruct struct {
	Field map[string]string `env:"FIELD"`
}

type Base64ByteSlice []Base64Bytes

// recursiveNode is self-referential through an untagged field: the descent
// recurses into exported struct pointers whether or not they carry an env
// tag.
type recursiveNode struct {
	Next *recursiveNode
}

// recursiveA and recursiveB form a mutually recursive pair.
type recursiveA struct {
	B *recursiveB
}

type recursiveB struct {
	A *recursiveA
}

// recursiveTree carries its self-reference in a slice. Collections decode as
// leaves (element structs are never descended), so the type is not recursive
// for the descent and must keep decoding.
type recursiveTree struct {
	Name     string `env:"NAME"`
	Children []recursiveTree
}

// reusedLeaf is used by two sibling fields at once: repeated use of a type
// that does not cycle must keep decoding.
type reusedLeaf struct {
	Value string `env:"VALUE"`
}

// doublePointerNode's self-reference sits behind a pointer to a pointer:
// materialization reaches the struct at the end of a pointer chain of any
// depth, so the type re-enters the descent path whether the chain is nil or
// populated.
type doublePointerNode struct {
	Value string `env:"VALUE"`
	Next  **doublePointerNode
}

// pointerChainLeaf sits at the end of the multi-level pointer chains in the
// multi_pointer tests.
type pointerChainLeaf struct {
	Value string `env:"VALUE"`
}

// namedLeafPointer and namedDoubleLeafPointer are named pointer types in the
// chain: the write-back must preserve the field's declared type at every
// level rather than rebuilding the chain from unnamed pointer types.
type namedLeafPointer *pointerChainLeaf

type namedDoubleLeafPointer **pointerChainLeaf

// selfPointer dereferences to itself: no chain of it ever reaches a
// non-pointer type to decode into.
type selfPointer *selfPointer

// mutualPointerA and mutualPointerB dereference to each other.
type mutualPointerA *mutualPointerB

type mutualPointerB *mutualPointerA

func TestProcessWithConfigArgument(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	lookuper := MapLookuper(map[string]string{
		"MEAT_TYPE": "chicken",
	})

	firstMutator := MutatorFunc(func(ctx context.Context, originalKey, resolvedKey, originalValue, currentValue string) (newValue string, stop bool, err error) {
		if originalKey == "MEAT_TYPE" && currentValue == "chicken" {
			return "pork", false, nil
		}
		return currentValue, false, nil
	})

	secondMutator := MutatorFunc(func(ctx context.Context, originalKey, resolvedKey, originalValue, currentValue string) (newValue string, stop bool, err error) {
		if originalKey == "MEAT_TYPE" && currentValue == "pork" {
			return "fish", false, nil
		}
		return currentValue, false, nil
	})

	var meatConfig Meat
	cfg := &Config{
		Target:   &meatConfig,
		Lookuper: lookuper,
		Mutators: []Mutator{firstMutator},
	}

	err := Process(ctx, cfg, secondMutator)
	if err != nil {
		t.Errorf("unexpected error from Process: %s", err.Error())
	}

	if diff := cmp.Diff(meatConfig.Type, "fish"); diff != "" {
		t.Errorf("wrong value in meatConfig. Diff (-got +want): %s", diff)
	}
}

func TestProcessWith(t *testing.T) {
	t.Parallel()

	type byteValue uint8
	type byteSlice []byteValue
	type levels []byteLevel

	cases := []struct {
		name           string
		target         any
		lookuper       Lookuper
		defDelimiter   string
		defSeparator   string
		defNoInit      bool
		defOverwrite   bool
		defDecodeUnset bool
		defRequired    bool
		mutators       []Mutator
		exp            any
		err            error
		errMsg         string
	}{
		// nil pointer
		{
			name:     "nil",
			target:   (*Electron)(nil),
			lookuper: MapLookuper(nil),
			err:      ErrNotStruct,
		},

		// Bool
		{
			name: "bool/true",
			target: &struct {
				Field bool `env:"FIELD"`
			}{},
			exp: &struct {
				Field bool `env:"FIELD"`
			}{
				Field: true,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "true",
			}),
		},
		{
			name: "bool/false",
			target: &struct {
				Field bool `env:"FIELD"`
			}{},
			exp: &struct {
				Field bool `env:"FIELD"`
			}{
				Field: false,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "false",
			}),
		},
		{
			name: "bool/error",
			target: &struct {
				Field bool `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid bool",
			}),
			errMsg: "invalid syntax",
		},

		// Float
		{
			name: "float32/6.022",
			target: &struct {
				Field float32 `env:"FIELD"`
			}{},
			exp: &struct {
				Field float32 `env:"FIELD"`
			}{
				Field: 6.022,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "6.022",
			}),
		},
		{
			name: "float32/error",
			target: &struct {
				Field float32 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid float",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "float64/6.022",
			target: &struct {
				Field float64 `env:"FIELD"`
			}{},
			exp: &struct {
				Field float64 `env:"FIELD"`
			}{
				Field: 6.022,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "6.022",
			}),
		},
		{
			name: "float32/error",
			target: &struct {
				Field float64 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid float",
			}),
			errMsg: "invalid syntax",
		},

		// Complex
		{
			name: "complex64/basic",
			target: &struct {
				Field complex64 `env:"FIELD"`
			}{},
			exp: &struct {
				Field complex64 `env:"FIELD"`
			}{
				Field: 1 + 2i,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "1+2i",
			}),
		},
		{
			name: "complex64/error",
			target: &struct {
				Field complex64 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid complex",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "complex64/out_of_range",
			target: &struct {
				Field complex64 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "1e40+0i",
			}),
			errMsg: "value out of range",
		},
		{
			name: "complex128/real_only",
			target: &struct {
				Field complex128 `env:"FIELD"`
			}{},
			exp: &struct {
				Field complex128 `env:"FIELD"`
			}{
				Field: 6.022,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "6.022",
			}),
		},
		{
			name: "complex128/error",
			target: &struct {
				Field complex128 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "1+2j",
			}),
			errMsg: "invalid syntax",
		},

		// Int8-32
		{
			name: "int/8675309",
			target: &struct {
				Field int `env:"FIELD"`
			}{},
			exp: &struct {
				Field int `env:"FIELD"`
			}{
				Field: 8675309,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "8675309",
			}),
		},
		{
			name: "int/error",
			target: &struct {
				Field int `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "int8/12",
			target: &struct {
				Field int8 `env:"FIELD"`
			}{},
			exp: &struct {
				Field int8 `env:"FIELD"`
			}{
				Field: 12,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12",
			}),
		},
		{
			name: "int8/error",
			target: &struct {
				Field int8 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "int16/1245",
			target: &struct {
				Field int16 `env:"FIELD"`
			}{},
			exp: &struct {
				Field int16 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "int16/error",
			target: &struct {
				Field int16 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "int32/1245",
			target: &struct {
				Field int32 `env:"FIELD"`
			}{},
			exp: &struct {
				Field int32 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "int32/error",
			target: &struct {
				Field int32 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},

		// Int64
		{
			name: "int64/1245",
			target: &struct {
				Field int64 `env:"FIELD"`
			}{},
			exp: &struct {
				Field int64 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "int64/error",
			target: &struct {
				Field int64 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "int64/duration",
			target: &struct {
				Field time.Duration `env:"FIELD"`
			}{},
			exp: &struct {
				Field time.Duration `env:"FIELD"`
			}{
				Field: 10 * time.Second,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "10s",
			}),
		},
		{
			name: "int64/duration_pointer",
			target: &struct {
				Field *time.Duration `env:"FIELD"`
			}{},
			exp: &struct {
				Field *time.Duration `env:"FIELD"`
			}{
				Field: ptrTo(10 * time.Second),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "10s",
			}),
		},
		{
			name: "int64/duration_error",
			target: &struct {
				Field time.Duration `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid time",
			}),
			errMsg: "invalid duration",
		},

		// String
		{
			name: "string",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},

		// Uint8-64
		{
			name: "uint/8675309",
			target: &struct {
				Field uint `env:"FIELD"`
			}{},
			exp: &struct {
				Field uint `env:"FIELD"`
			}{
				Field: 8675309,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "8675309",
			}),
		},
		{
			name: "uint/error",
			target: &struct {
				Field uint `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid uint",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "uint8/12",
			target: &struct {
				Field uint8 `env:"FIELD"`
			}{},
			exp: &struct {
				Field uint8 `env:"FIELD"`
			}{
				Field: 12,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12",
			}),
		},
		{
			name: "uint8/error",
			target: &struct {
				Field uint8 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid uint",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "uint16/1245",
			target: &struct {
				Field uint16 `env:"FIELD"`
			}{},
			exp: &struct {
				Field uint16 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "uint16/error",
			target: &struct {
				Field uint16 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid uint",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "uint32/1245",
			target: &struct {
				Field uint32 `env:"FIELD"`
			}{},
			exp: &struct {
				Field uint32 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "uint32/error",
			target: &struct {
				Field uint32 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "uint64/1245",
			target: &struct {
				Field uint64 `env:"FIELD"`
			}{},
			exp: &struct {
				Field uint64 `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "uint64/error",
			target: &struct {
				Field uint64 `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "uintptr/1245",
			target: &struct {
				Field uintptr `env:"FIELD"`
			}{},
			exp: &struct {
				Field uintptr `env:"FIELD"`
			}{
				Field: 12345,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "12345",
			}),
		},
		{
			name: "uintptr/error",
			target: &struct {
				Field uintptr `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "not a valid int",
			}),
			errMsg: "invalid syntax",
		},

		// Map
		{
			name: "map/single",
			target: &struct {
				Field map[string]string `env:"FIELD"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD"`
			}{
				Field: map[string]string{"foo": "bar"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:bar",
			}),
		},
		{
			name: "map/multi",
			target: &struct {
				Field map[string]string `env:"FIELD"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD"`
			}{
				Field: map[string]string{
					"foo":  "bar",
					"zip":  "zap",
					"zing": "zang",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:bar,zip:zap,zing:zang",
			}),
		},
		{
			name: "map/complex",
			target: &struct {
				Field map[string]complex64 `env:"FIELD"`
			}{},
			exp: &struct {
				Field map[string]complex64 `env:"FIELD"`
			}{
				Field: map[string]complex64{"a": 1 + 2i, "b": -3i},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "a:1+2i,b:-3i",
			}),
		},
		{
			name: "map/empty",
			target: &struct {
				Field map[string]string `env:"FIELD"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "map/key_no_value",
			target: &struct {
				Field map[string]string `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "a:b,foo",
			}),
			errMsg: "Field: item 1 (foo): invalid map item",
		},
		{
			name: "map/key_error",
			target: &struct {
				Field map[bool]bool `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "nope:true",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "map/value_error",
			target: &struct {
				Field map[bool]bool `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "true:nope",
			}),
			errMsg: "invalid syntax",
		},
		{
			name: "map/custom_delimiter",
			target: &struct {
				Field map[string]string `env:"FIELD,delimiter=;"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,delimiter=;"`
			}{
				Field: map[string]string{"foo": "1,2", "bar": "3,4", "zip": "zap:zoo,3"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:1,2;bar:3,4; zip:zap:zoo,3",
			}),
		},
		{
			name: "map/custom_separator",
			target: &struct {
				Field map[string]string `env:"FIELD,separator=="`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,separator=="`
			}{
				Field: map[string]string{"foo": "bar", "zip:zap": "zoo:zil"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo=bar, zip:zap=zoo:zil",
			}),
		},
		{
			name: "map/custom_separator_error",
			target: &struct {
				Field map[string]string `env:"FIELD,separator=="`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,separator=="`
			}{
				Field: map[string]string{"foo": "bar"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:bar",
			}),
			errMsg: "invalid map item",
		},

		// Slices
		{
			name: "slice/single",
			target: &struct {
				Field []string `env:"FIELD"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD"`
			}{
				Field: []string{"foo"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "slice/multi",
			target: &struct {
				Field []string `env:"FIELD"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD"`
			}{
				Field: []string{"foo", "bar"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,bar",
			}),
		},
		{
			name: "slice/complex",
			target: &struct {
				Field []complex128 `env:"FIELD"`
			}{},
			exp: &struct {
				Field []complex128 `env:"FIELD"`
			}{
				Field: []complex128{1 + 2i, -3i},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "1+2i, -3i",
			}),
		},
		{
			name: "slice/empty",
			target: &struct {
				Field []string `env:"FIELD"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "slice/bytes",
			target: &struct {
				Field []byte `env:"FIELD"`
			}{},
			exp: &struct {
				Field []byte `env:"FIELD"`
			}{
				Field: []byte("foo"),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "slice/custom_delimiter",
			target: &struct {
				Field []string `env:"FIELD,delimiter=;"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD,delimiter=;"`
			}{
				Field: []string{"foo,bar", "baz"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,bar;baz",
			}),
		},

		// Private fields
		{
			name: "private/noop",
			target: &struct {
				field string
			}{},
			exp: &struct {
				field string
			}{
				field: "",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "private/error",
			target: &struct {
				field string `env:"FIELD"`
			}{},
			exp: &struct {
				field string `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
			err: ErrPrivateField,
		},

		// Overwrite
		{
			name: "overwrite/present",
			target: &struct {
				Field string `env:"FIELD,overwrite"`
			}{
				Field: "hello world",
			},
			exp: &struct {
				Field string `env:"FIELD,overwrite"`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "overwrite/present_space",
			target: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "hello world",
			},
			exp: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "overwrite/present_trailing_space",
			target: &struct {
				Field string `env:"FIELD,overwrite "`
			}{
				Field: "hello world",
			},
			exp: &struct {
				Field string `env:"FIELD,overwrite "`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "overwrite/does_not_overwrite_no_value",
			target: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "inside",
			},
			exp: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "inside",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "overwrite/env_overwrites_existing",
			target: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "inside",
			},
			exp: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "env",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "env",
			}),
		},
		{
			name: "overwrite/env_overwrites_empty",
			target: &struct {
				Field string `env:"FIELD, overwrite"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, overwrite"`
			}{
				Field: "env",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "env",
			}),
		},
		{
			name: "overwrite/applies_empty_value",
			target: &struct {
				Field string `env:"FIELD,overwrite"`
			}{
				Field: "existing",
			},
			exp: &struct {
				Field string `env:"FIELD,overwrite"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "overwrite/applies_empty_value_int",
			target: &struct {
				Field int `env:"FIELD,overwrite"`
			}{
				Field: 5,
			},
			exp: &struct {
				Field int `env:"FIELD,overwrite"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "overwrite/applies_empty_value_slice",
			target: &struct {
				Field []string `env:"FIELD,overwrite"`
			}{
				Field: []string{"existing"},
			},
			exp: &struct {
				Field []string `env:"FIELD,overwrite"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "overwrite/default_does_not_overwrite_no_value",
			target: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "inside",
			},
			exp: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "inside",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "overwrite/default_env_overwrites_existing",
			target: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "inside",
			},
			exp: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "env",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "env",
			}),
		},
		{
			name: "overwrite/default_env_overwrites_empty",
			target: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "env",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "env",
			}),
		},
		{
			name: "overwrite/default_uses_default_when_unspecified",
			target: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, overwrite, default=default"`
			}{
				Field: "default",
			},
			lookuper: MapLookuper(nil),
		},

		// Types with custom decoders (time.Time, url.URL, and so on) keep an
		// existing non-zero value unless overwrite is set.
		// https://github.com/sethvargo/go-envconfig/issues/145
		{
			name: "overwrite/does_not_overwrite_existing_time",
			target: &struct {
				Field time.Time `env:"FIELD"`
			}{
				Field: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			exp: &struct {
				Field time.Time `env:"FIELD"`
			}{
				Field: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "2020-06-15T12:00:00Z",
			}),
		},
		{
			name: "overwrite/does_not_overwrite_existing_time_pointer",
			target: &struct {
				Field *time.Time `env:"FIELD"`
			}{
				Field: ptrTo(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)),
			},
			exp: &struct {
				Field *time.Time `env:"FIELD"`
			}{
				Field: ptrTo(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "2020-06-15T12:00:00Z",
			}),
		},
		{
			name: "overwrite/does_not_overwrite_existing_url",
			target: &struct {
				Field url.URL `env:"FIELD"`
			}{
				Field: url.URL{Scheme: "https", Host: "existing.example"},
			},
			exp: &struct {
				Field url.URL `env:"FIELD"`
			}{
				Field: url.URL{Scheme: "https", Host: "existing.example"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "https://from-env.example",
			}),
		},
		{
			name: "overwrite/does_not_overwrite_existing_url_pointer",
			target: &struct {
				Field *url.URL `env:"FIELD"`
			}{
				Field: &url.URL{Scheme: "https", Host: "existing.example"},
			},
			exp: &struct {
				Field *url.URL `env:"FIELD"`
			}{
				Field: &url.URL{Scheme: "https", Host: "existing.example"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "https://from-env.example",
			}),
		},

		// Decode Unset
		{
			name: "decodeunset/present",
			target: &struct {
				Field Level `env:"FIELD,decodeunset"`
			}{},
			exp: &struct {
				Field Level `env:"FIELD,decodeunset"`
			}{
				Field: LevelInfo,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decodeunset/present_space",
			target: &struct {
				Field Level `env:"FIELD, decodeunset"`
			}{},
			exp: &struct {
				Field Level `env:"FIELD, decodeunset"`
			}{
				Field: LevelInfo,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decodeunset/present_camelcase",
			target: &struct {
				Field Level `env:"FIELD, decodeUnset"`
			}{},
			exp: &struct {
				Field Level `env:"FIELD, decodeUnset"`
			}{
				Field: LevelInfo,
			},
			lookuper: MapLookuper(nil),
		},

		// Decoders skip unset variables
		{
			name: "decoder/nil_pointer_level_1_unset",
			target: &struct {
				Field *Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_level_1_empty",
			target: &struct {
				Field *Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD"`
			}{
				Field: ptrTo(LevelInfo),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "decoder/nil_pointer_level_2_unset",
			target: &struct {
				Field **Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field **Level `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_level_2_empty",
			target: &struct {
				Field **Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field **Level `env:"FIELD"`
			}{
				Field: ptrTo(ptrTo(LevelInfo)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "decoder/nil_pointer_base64_1_unset",
			target: &struct {
				Field *Base64Bytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Base64Bytes `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_base64_1_empty",
			target: &struct {
				Field *Base64Bytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Base64Bytes `env:"FIELD"`
			}{
				Field: ptrTo(Base64Bytes{}),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "decoder/nil_pointer_base64_2_unset",
			target: &struct {
				Field **Base64Bytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field **Base64Bytes `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_base64_2_empty",
			target: &struct {
				Field **Base64Bytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field **Base64Bytes `env:"FIELD"`
			}{
				Field: ptrTo(ptrTo(Base64Bytes{})),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "decoder/nil_pointer_decodeunset",
			target: &struct {
				Field *Level `env:"FIELD,decodeunset"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD,decodeunset"`
			}{
				Field: ptrTo(LevelInfo),
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_global_decodeunset",
			target: &struct {
				Field *Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD"`
			}{
				Field: ptrTo(LevelInfo),
			},
			lookuper:       MapLookuper(nil),
			defDecodeUnset: true,
		},
		{
			name: "decoder/nil_pointer_default",
			target: &struct {
				Field *Level `env:"FIELD,default=info"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD,default=info"`
			}{
				Field: ptrTo(LevelInfo),
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/nil_pointer_noinit",
			target: &struct {
				Field *Level `env:"FIELD,noinit"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD,noinit"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "decoder/nil_pointer_present",
			target: &struct {
				Field *Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field *Level `env:"FIELD"`
			}{
				Field: ptrTo(LevelError),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "error",
			}),
		},
		{
			name: "decoder/unset_does_not_run_decoder",
			target: &struct {
				Field Level `env:"FIELD"`
			}{},
			exp: &struct {
				Field Level `env:"FIELD"`
			}{
				Field: LevelDebug,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/unset_base64_stays_nil",
			target: &struct {
				Field Base64Bytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field Base64Bytes `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/unset_hex_stays_nil",
			target: &struct {
				Field HexBytes `env:"FIELD"`
			}{},
			exp: &struct {
				Field HexBytes `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/unset_url_stays_zero",
			target: &struct {
				Field url.URL `env:"FIELD"`
			}{},
			exp: &struct {
				Field url.URL `env:"FIELD"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			name: "decoder/unset_url_pointer_zero_value",
			target: &struct {
				Field *url.URL `env:"FIELD"`
			}{},
			exp: &struct {
				Field *url.URL `env:"FIELD"`
			}{
				Field: &url.URL{},
			},
			lookuper: MapLookuper(nil),
		},

		// Required
		{
			name: "required/present",
			target: &struct {
				Field string `env:"FIELD,required"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,required"`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "required/present_space",
			target: &struct {
				Field string `env:"FIELD, required"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, required"`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "required/present_trailing_space",
			target: &struct {
				Field string `env:"FIELD,required "`
			}{},
			exp: &struct {
				Field string `env:"FIELD,required "`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "required/present_surrounding_space",
			target: &struct {
				Field string `env:"FIELD, required "`
			}{},
			exp: &struct {
				Field string `env:"FIELD, required "`
			}{
				Field: "foo",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "required/missing",
			target: &struct {
				Field string `env:"FIELD,required"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrMissingRequired,
		},
		{
			name: "required/missing_space",
			target: &struct {
				Field string `env:"FIELD, required"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrMissingRequired,
		},
		{
			name: "required/default",
			target: &struct {
				Field string `env:"FIELD,required,default=foo"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrRequiredAndDefault,
		},
		{
			name: "required/default_space",
			target: &struct {
				Field string `env:"FIELD, required, default=foo"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrRequiredAndDefault,
		},

		// Default
		{
			name: "default/missing_tab_string",
			target: &struct {
				Field string `env:"FIELD,\tdefault=foo"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,\tdefault=foo"`
			}{Field: "foo"},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/missing_tab_integer",
			target: &struct {
				Field int `env:"FIELD,\tdefault=7"`
			}{},
			exp: &struct {
				Field int `env:"FIELD,\tdefault=7"`
			}{Field: 7},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/missing_tab_escaped_comma",
			target: &struct {
				Field string `env:"FIELD,\tdefault=foo\\,bar"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,\tdefault=foo\\,bar"`
			}{Field: "foo,bar"},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/missing_unicode_whitespace_preserves_value",
			target: &struct {
				Field string `env:"FIELD,\u00a0\u2003default= foo \t"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,\u00a0\u2003default= foo \t"`
			}{Field: " foo \t"},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/missing",
			target: &struct {
				Field string `env:"FIELD,default=foo"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=foo"`
			}{
				Field: "foo", // uses default
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/missing_space",
			target: &struct {
				Field string `env:"FIELD, default=foo"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, default=foo"`
			}{
				Field: "foo", // uses default
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/trailing_space_preserved",
			target: &struct {
				Field string `env:"FIELD,default=foo "`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=foo "`
			}{
				Field: "foo ", // value options keep trailing whitespace
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/keyword_value_preserved",
			target: &struct {
				Field string `env:"FIELD,default=required "`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=required "`
			}{
				Field: "required ", // value that looks like a keyword stays a value, keeps space
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/empty",
			target: &struct {
				Field string `env:"FIELD,default=foo"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=foo"`
			}{
				Field: "", // doesn't use default
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "default/empty_space",
			target: &struct {
				Field string `env:"FIELD, default=foo"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, default=foo"`
			}{
				Field: "", // doesn't use default
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "default/spaces",
			target: &struct {
				Field string `env:"FIELD, default=foo bar baz"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, default=foo bar baz"`
			}{
				Field: "", // doesn't use default
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
		},
		{
			name: "default/spaces_expand",
			target: &struct {
				Field1 string `env:"FIELD1, default=foo"`
				Field2 string `env:"FIELD2, default=bar $FIELD1"`
			}{},
			exp: &struct {
				Field1 string `env:"FIELD1, default=foo"`
				Field2 string `env:"FIELD2, default=bar $FIELD1"`
			}{
				Field1: "one",
				Field2: "bar one",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD1": "one",
			}),
		},
		{
			name: "default/expand",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "bar",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "bar",
			}),
		},
		{
			name: "default/expand_space",
			target: &struct {
				Field string `env:"FIELD, default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD, default=$DEFAULT"`
			}{
				Field: "bar",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "bar",
			}),
		},
		{
			name: "default/expand_empty",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "",
			}),
		},
		{
			name: "default/expand_nil",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/expand_nil_typed",
			target: &struct {
				Field bool `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field bool `env:"FIELD,default=$DEFAULT"`
			}{
				Field: false,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/expand_prefix",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "value",
			},
			lookuper: PrefixLookuper("PREFIX_", MapLookuper(map[string]string{
				// Ensure that we use the underlying MapLookuper instead of the prefixed
				// value when resolving a default:
				//
				//     https://github.com/sethvargo/go-envconfig/issues/85
				//
				"DEFAULT": "value",
			})),
		},
		{
			name: "default/expand_prefix_prefix",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "value",
			},
			lookuper: PrefixLookuper("OUTER_", PrefixLookuper("INNER_", MapLookuper(map[string]string{
				// Ensure that we use the underlying MapLookuper instead of the prefixed
				// value when resolving a default:
				//
				//     https://github.com/sethvargo/go-envconfig/issues/85
				//
				"DEFAULT": "value",
			}))),
		},
		{
			name: "default/expand_prefix_unwrappable",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "value",
			},
			lookuper: PrefixLookuper("PREFIX_", &unwrappableTestLookuper{
				// Ensure the prefix lookuper's unwrap walk terminates when its
				// child is itself unwrappable, and the default still resolves
				// against the root MapLookuper:
				//
				//     https://github.com/sethvargo/go-envconfig/issues/135
				//
				l: MapLookuper(map[string]string{
					"DEFAULT": "value",
				}),
			}),
		},
		{
			name: "default/escaped_doesnt_interpolate",
			target: &struct {
				Field string `env:"FIELD,default=\\$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=\\$DEFAULT"`
			}{
				Field: "$DEFAULT",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "should-not-be-replaced",
			}),
		},
		{
			name: "default/escaped_escaped_keeps_escape",
			target: &struct {
				Field string `env:"FIELD,default=C:\\Personal\\\\$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=C:\\Personal\\\\$DEFAULT"`
			}{
				Field: `C:\Personal\value`,
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "value",
			}),
		},
		{
			name: "default/expanded_value_keeps_backspace",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "a\bb",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "a\bb",
			}),
		},
		{
			name: "default/expanded_value_keeps_nul",
			target: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=$DEFAULT"`
			}{
				Field: "a\x00b",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "a\x00b",
			}),
		},
		{
			name: "default/literal_control_bytes_preserved",
			target: &struct {
				Field string `env:"FIELD,default=\x00\b"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=\x00\b"`
			}{
				Field: "\x00\b",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/escape_inside_braces",
			target: &struct {
				Field string `env:"FIELD,default=${\\$}"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=${\\$}"`
			}{
				Field: "$}",
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/escaped_dollar_keeps_expanded_backspace",
			target: &struct {
				Field string `env:"FIELD,default=\\$$DEFAULT"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,default=\\$$DEFAULT"`
			}{
				Field: "$a\bb",
			},
			lookuper: MapLookuper(map[string]string{
				"DEFAULT": "a\bb",
			}),
		},
		{
			name: "default/slice",
			target: &struct {
				Field []string `env:"FIELD,default=foo,bar,baz"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD,default=foo,bar,baz"`
			}{
				Field: []string{"foo", "bar", "baz"},
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/slice_space",
			target: &struct {
				Field []string `env:"FIELD, default=foo,bar,baz"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD, default=foo,bar,baz"`
			}{
				Field: []string{"foo", "bar", "baz"},
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/map",
			target: &struct {
				Field map[string]string `env:"FIELD,default=foo:bar,zip:zap"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,default=foo:bar,zip:zap"`
			}{
				Field: map[string]string{"foo": "bar", "zip": "zap"},
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "default/map_spaces",
			target: &struct {
				Field map[string]string `env:"FIELD, default=foo:bar,zip:zap"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD, default=foo:bar,zip:zap"`
			}{
				Field: map[string]string{"foo": "bar", "zip": "zap"},
			},
			lookuper: MapLookuper(nil),
		},

		// Syntax
		{
			name: "syntax/=key",
			target: &struct {
				Field CustomDecoderType `env:"FIELD=foo"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrInvalidEnvvarName,
		},

		// Custom decoding from standard library interfaces
		{
			name: "custom_decoder/gob_decoder",
			target: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsGobDecoder: true,
				},
			},
			exp: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					value: "GOB-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "custom_decoder/binary_unmarshaler",
			target: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsBinaryUnmarshaler: true,
					implementsGobDecoder:        true,
				},
			},
			exp: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					value: "BINARY-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "custom_decoder/json_unmarshaler",
			target: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsBinaryUnmarshaler: true,
					implementsJSONUnmarshaler:   true,
					implementsGobDecoder:        true,
				},
			},
			exp: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsTextUnmarshaler: true,
					value:                     "JSON-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "custom_decoder/text_unmarshaler",
			target: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsTextUnmarshaler:   true,
					implementsBinaryUnmarshaler: true,
					implementsJSONUnmarshaler:   true,
					implementsGobDecoder:        true,
				},
			},
			exp: &struct {
				Field CustomStdLibDecodingType `env:"FIELD,overwrite"`
			}{
				Field: CustomStdLibDecodingType{
					implementsTextUnmarshaler: true,
					value:                     "TEXT-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},

		// Custom decoder
		{
			name: "custom_decoder/struct",
			target: &struct {
				Field CustomDecoderType `env:"FIELD"`
			}{},
			exp: &struct {
				Field CustomDecoderType `env:"FIELD"`
			}{
				Field: CustomDecoderType{
					value: "CUSTOM-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "custom_decoder/pointer",
			target: &struct {
				Field *CustomDecoderType `env:"FIELD"`
			}{},
			exp: &struct {
				Field *CustomDecoderType `env:"FIELD"`
			}{
				Field: &CustomDecoderType{
					value: "CUSTOM-foo",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "custom_decoder/private",
			target: &struct {
				field *CustomDecoderType `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
			err: ErrPrivateField,
		},
		{
			name: "custom_decoder/error",
			target: &struct {
				Field CustomTypeError `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
			errMsg: "broken",
		},
		{
			name: "custom_decoder/called_for_empty_string",
			target: &struct {
				Field CustomTypeError `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
			errMsg: "broken",
		},
		{
			name: "custom_decoder/called_when_default",
			target: &struct {
				Field *CustomDecoderType `env:"FIELD, default=foo"`
			}{},
			exp: &struct {
				Field *CustomDecoderType `env:"FIELD, default=foo"`
			}{
				Field: &CustomDecoderType{
					value: "CUSTOM-foo",
				},
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "custom_decoder/called_on_decodeunset",
			target: &struct {
				Field *CustomDecoderType `env:"FIELD, decodeunset"`
			}{},
			exp: &struct {
				Field *CustomDecoderType `env:"FIELD, decodeunset"`
			}{
				Field: &CustomDecoderType{
					value: "CUSTOM-",
				},
			},
			lookuper: MapLookuper(nil),
		},

		// Expand
		{
			name: "expand/not_default",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "$VALUE",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "$VALUE",
			}),
		},

		// Pointer pointers
		{
			name: "pointer_string",
			target: &struct {
				Field *string `env:"FIELD"`
			}{},
			exp: &struct {
				Field *string `env:"FIELD"`
			}{
				Field: ptrTo("foo"),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "pointer_pointer_string",
			target: &struct {
				Field **string `env:"FIELD"`
			}{},
			exp: &struct {
				Field **string `env:"FIELD"`
			}{
				Field: ptrTo(ptrTo("foo")),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "pointer_int",
			target: &struct {
				Field *int `env:"FIELD"`
			}{},
			exp: &struct {
				Field *int `env:"FIELD"`
			}{
				Field: ptrTo(int(5)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "5",
			}),
		},
		{
			name: "pointer_map",
			target: &struct {
				Field *map[string]string `env:"FIELD"`
			}{},
			exp: &struct {
				Field *map[string]string `env:"FIELD"`
			}{
				Field: ptrTo(map[string]string{"foo": "bar"}),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:bar",
			}),
		},
		{
			name: "pointer_slice",
			target: &struct {
				Field *[]string `env:"FIELD"`
			}{},
			exp: &struct {
				Field *[]string `env:"FIELD"`
			}{
				Field: ptrTo([]string{"foo"}),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "pointer_bool",
			target: &struct {
				Field *bool `env:"FIELD"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD"`
			}{
				Field: ptrTo(true),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "true",
			}),
		},
		{
			name: "pointer_bool_noinit",
			target: &struct {
				Field *bool `env:"FIELD,noinit"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD,noinit"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "pointer_bool_default_field_set_env_unset",
			target: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(false),
			},
			exp: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(false),
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "pointer_bool_default_field_set_env_set",
			target: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(false),
			},
			exp: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(false),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "true",
			}),
		},
		{
			name: "pointer_bool_default_field_unset_env_set",
			target: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(false),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "false",
			}),
		},
		{
			name: "pointer_bool_default_field_unset_env_unset",
			target: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD,default=true"`
			}{
				Field: ptrTo(true),
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "pointer_bool_default_overwrite_field_set_env_unset",
			target: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(false),
			},
			exp: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(false),
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "pointer_bool_default_overwrite_field_set_env_set",
			target: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(false),
			},
			exp: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(true),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "true",
			}),
		},
		{
			name: "pointer_bool_default_overwrite_field_unset_env_set",
			target: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(false),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "false",
			}),
		},
		{
			name: "pointer_bool_default_overwrite_field_unset_env_unset",
			target: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{},
			exp: &struct {
				Field *bool `env:"FIELD,overwrite,default=true"`
			}{
				Field: ptrTo(true),
			},
			lookuper: MapLookuper(nil),
		},

		// Marshallers
		{
			name: "binarymarshaler",
			target: &struct {
				Field url.URL `env:"FIELD"`
			}{},
			exp: &struct {
				Field url.URL `env:"FIELD"`
			}{
				Field: url.URL{
					Scheme: "http",
					Host:   "simple.test",
					Path:   "/",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "http://simple.test/",
			}),
		},
		{
			name: "binarymarshaler_pointer",
			target: &struct {
				Field *url.URL `env:"FIELD"`
			}{},
			exp: &struct {
				Field *url.URL `env:"FIELD"`
			}{
				Field: &url.URL{
					Scheme: "http",
					Host:   "simple.test",
					Path:   "/",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "http://simple.test/",
			}),
		},
		{
			name: "gob",
			target: &struct {
				Field time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field time.Time `env:"FIELD"`
			}{
				Field: time.Unix(0, 0),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).GobEncode()
					return string(v)
				}(),
			}),
		},
		{
			name: "gob_pointer",
			target: &struct {
				Field *time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field *time.Time `env:"FIELD"`
			}{
				Field: ptrTo(time.Unix(0, 0)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).GobEncode()
					return string(v)
				}(),
			}),
		},
		{
			name: "jsonmarshaler",
			target: &struct {
				Field time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field time.Time `env:"FIELD"`
			}{
				Field: time.Unix(0, 0),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).MarshalJSON()
					return string(v)
				}(),
			}),
		},
		{
			name: "jsonmarshaler_pointer",
			target: &struct {
				Field *time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field *time.Time `env:"FIELD"`
			}{
				Field: ptrTo(time.Unix(0, 0)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).MarshalJSON()
					return string(v)
				}(),
			}),
		},
		{
			name: "textmarshaler",
			target: &struct {
				Field time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field time.Time `env:"FIELD"`
			}{
				Field: time.Unix(0, 0),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).MarshalText()
					return string(v)
				}(),
			}),
		},
		{
			name: "textmarshaler_pointer",
			target: &struct {
				Field *time.Time `env:"FIELD"`
			}{},
			exp: &struct {
				Field *time.Time `env:"FIELD"`
			}{
				Field: ptrTo(time.Unix(0, 0)),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": func() string {
					v, _ := time.Unix(0, 0).MarshalText()
					return string(v)
				}(),
			}),
		},

		// Mutators
		{
			name: "mutate",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "MUTATED_value",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "value",
			}),
			mutators: []Mutator{valueMutatorFunc},
		},
		{
			name: "mutate/custom",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "CUSTOM_MUTATED_value",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "value",
			}),
			mutators: []Mutator{
				&CustomMutator{},
			},
		},
		{
			name: "mutate/stops",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "value-1",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return "value-1", true, nil
				}),
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return "value-2", true, nil
				}),
			},
		},
		{
			name: "mutate/original_and_resolved_keys",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "oKey:FIELD, rKey:KEY_FIELD",
			},
			lookuper: PrefixLookuper("KEY_", MapLookuper(map[string]string{
				"KEY_FIELD": "",
			})),
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return fmt.Sprintf("oKey:%s, rKey:%s", oKey, rKey), false, nil
				}),
			},
		},
		{
			name: "mutate/original_and_current_values",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "oVal:old-value, cVal:new-value",
			},
			lookuper: PrefixLookuper("KEY_", MapLookuper(map[string]string{
				"KEY_FIELD": "old-value",
			})),
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return "new-value", false, nil
				}),
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return fmt.Sprintf("oVal:%s, cVal:%s", oVal, cVal), false, nil
				}),
			},
		},
		{
			name: "mutate/halts_error",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "",
			}),
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return "", false, fmt.Errorf("error 1")
				}),
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return "", false, fmt.Errorf("error 2")
				}),
			},
			errMsg: "error 1",
		},
		{
			name: "mutate/struct_decoder_url",
			target: &struct {
				Field url.URL `env:"FIELD"`
			}{},
			exp: &struct {
				Field url.URL `env:"FIELD"`
			}{
				Field: url.URL{Scheme: "http", Host: "host", Path: "/p"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "http://secret/p",
			}),
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return strings.ReplaceAll(cVal, "secret", "host"), false, nil
				}),
			},
		},
		{
			name: "mutate/struct_decoder_error_names_field",
			target: &struct {
				Field time.Time `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "nope",
			}),
			errMsg: "Field: ",
		},

		// Nesting
		{
			name:   "nested_pointer_structs",
			target: &Electron{},
			exp: &Electron{
				Name: "shocking",
				Lepton: &Lepton{
					Name: "tea?",
					Quark: &Quark{
						Value: 2,
					},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"ELECTRON_NAME": "shocking",
				"LEPTON_NAME":   "tea?",
				"QUARK_VALUE":   "2",
			}),
		},
		{
			name:   "nested_structs",
			target: &Sandwich{},
			exp: &Sandwich{
				Name: "yummy",
				Bread: Bread{
					Name: "rye",
					Meat: Meat{
						Type: "pep",
					},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"SANDWICH_NAME": "yummy",
				"BREAD_NAME":    "rye",
				"MEAT_TYPE":     "pep",
			}),
		},
		{
			name:   "nested_mutation",
			target: &Sandwich{},
			exp: &Sandwich{
				Name: "MUTATED_yummy",
				Bread: Bread{
					Name: "MUTATED_rye",
					Meat: Meat{
						Type: "MUTATED_pep",
					},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"SANDWICH_NAME": "yummy",
				"BREAD_NAME":    "rye",
				"MEAT_TYPE":     "pep",
			}),
			mutators: []Mutator{valueMutatorFunc},
		},

		// Overwriting
		{
			name: "no_overwrite/structs",
			target: &Electron{
				Name: "original",
				Lepton: &Lepton{
					Name: "original",
					Quark: &Quark{
						Value: 1,
					},
				},
			},
			exp: &Electron{
				Name: "original",
				Lepton: &Lepton{
					Name: "original",
					Quark: &Quark{
						Value: 1,
					},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"ELECTRON_NAME": "shocking",
				"LEPTON_NAME":   "tea?",
				"QUARK_VALUE":   "2",
			}),
		},
		{
			name: "no_overwrite/pointers",
			target: &struct {
				Field *string `env:"FIELD"`
			}{
				Field: ptrTo("bar"),
			},
			exp: &struct {
				Field *string `env:"FIELD"`
			}{
				Field: ptrTo("bar"),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},
		{
			name: "no_overwrite/pointers_pointers",
			target: &struct {
				Field **string `env:"FIELD"`
			}{
				Field: ptrTo(ptrTo("bar")),
			},
			exp: &struct {
				Field **string `env:"FIELD"`
			}{
				Field: ptrTo(ptrTo("bar")),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo",
			}),
		},

		// Unknown options
		{
			name: "unknown_options",
			target: &struct {
				Field string `env:"FIELD,cookies"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrUnknownOption,
		},

		// Lookup prefixes
		{
			name: "lookup_prefixes",
			target: &struct {
				Field string `env:"FIELD"`
			}{},
			exp: &struct {
				Field string `env:"FIELD"`
			}{
				Field: "bar",
			},
			lookuper: PrefixLookuper("FOO_", MapLookuper(map[string]string{
				"FOO_FIELD": "bar",
			})),
		},

		// Embedded prefixes
		{
			name:   "embedded_prefixes/pointers",
			target: &TV{},
			exp: &TV{
				Name: "tv",
				Remote: &Remote{
					Button: &Button{
						Name: "button",
					},
					Name: "remote",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"NAME":                  "tv",
				"TV_REMOTE_NAME":        "remote",
				"TV_REMOTE_BUTTON_NAME": "button",
			}),
		},
		{
			name:   "embedded_prefixes/values",
			target: &VCR{},
			exp: &VCR{
				Name: "vcr",
				Remote: Remote{
					Button: &Button{
						Name: "button",
					},
					Name: "remote",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"NAME":                   "vcr",
				"VCR_REMOTE_NAME":        "remote",
				"VCR_REMOTE_BUTTON_NAME": "button",
			}),
		},
		{
			name:   "embedded_prefixes/defaults",
			target: &TV{},
			exp: &TV{
				Name: "tv",
				Remote: &Remote{
					Button: &Button{
						Name: "POWER",
					},
					Name: "remote",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"NAME":           "tv",
				"TV_REMOTE_NAME": "remote",
			}),
		},
		{
			name: "embedded_prefixes/error",
			target: &struct {
				Field string `env:",prefix=FIELD_"`
			}{},
			err:      ErrPrefixNotStruct,
			lookuper: MapLookuper(nil),
		},

		// Init (default behavior)
		{
			name: "init/basic",
			target: &struct {
				Field1 string    `env:"FIELD1"`
				Field2 bool      `env:"FIELD2"`
				Field3 int64     `env:"FIELD3"`
				Field4 float64   `env:"FIELD4"`
				Field5 complex64 `env:"FIELD5"`
			}{},
			exp: &struct {
				Field1 string    `env:"FIELD1"`
				Field2 bool      `env:"FIELD2"`
				Field3 int64     `env:"FIELD3"`
				Field4 float64   `env:"FIELD4"`
				Field5 complex64 `env:"FIELD5"`
			}{
				Field1: "",
				Field2: false,
				Field3: 0,
				Field4: 0,
				Field5: 0,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "init/structs",
			target: &struct {
				Electron *Electron
			}{},
			exp: &struct {
				Electron *Electron
			}{
				Electron: &Electron{
					Name: "",
					Lepton: &Lepton{
						Name: "",
						Quark: &Quark{
							Value: 0,
						},
					},
				},
			},
			lookuper: MapLookuper(nil),
		},

		// No init
		{
			name: "noinit/no_init_when_sub_fields_unset",
			target: &struct {
				Sub *struct {
					Field string `env:"FIELD"`
				} `env:",noinit"`
			}{},
			exp: &struct {
				Sub *struct {
					Field string `env:"FIELD"`
				} `env:",noinit"`
			}{
				// Sub struct ptr shouldn't be initiated because the 'Field' is not set
				// in the lookuper.
				Sub: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/no_init_when_sub_sub_fields_unset",
			target: &struct {
				Lepton *Lepton `env:",noinit"`
			}{},
			exp: &struct {
				Lepton *Lepton `env:",noinit"`
			}{
				// Sub-sub fields should not be initiaized when no value is given.
				Lepton: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/no_init_from_parent",
			target: &struct {
				Electron *Electron `env:"FIELD,noinit"`
			}{},
			exp: &struct {
				Electron *Electron `env:"FIELD,noinit"`
			}{
				Electron: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/no_init_when_decoder",
			target: &struct {
				Parent *struct {
					Field url.URL
				} `env:",noinit"`
			}{},
			exp: &struct {
				Parent *struct {
					Field url.URL
				} `env:",noinit"`
			}{
				// Parent should be nil.
				Parent: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/init_when_sub_fields_set",
			target: &struct {
				Sub *struct {
					Field string `env:"FIELD"`
				} `env:",noinit"`
			}{},
			exp: &struct {
				Sub *struct {
					Field string `env:"FIELD"`
				} `env:",noinit"`
			}{
				// Sub struct ptr should be initiated because the 'Field' is set in the
				// lookuper.
				Sub: &struct {
					Field string `env:"FIELD"`
				}{
					Field: "banana",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "banana",
			}),
		},
		{
			name: "noinit/init_when_sub_sub_fields_set",
			target: &struct {
				Lepton *Lepton `env:",noinit"`
			}{},
			exp: &struct {
				Lepton *Lepton `env:",noinit"`
			}{
				// Sub-sub fields should be initiaized when a value is given.
				Lepton: &Lepton{
					Quark: &Quark{
						Value: 5,
					},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"QUARK_VALUE": "5",
			}),
		},
		{
			name: "noinit/non_struct_ptr",
			target: &struct {
				Field1 *string  `env:"FIELD1, noinit"`
				Field2 *int     `env:"FIELD2, noinit"`
				Field3 *float64 `env:"FIELD3, noinit"`
				Field4 *bool    `env:"FIELD4"`
			}{},
			exp: &struct {
				Field1 *string  `env:"FIELD1, noinit"`
				Field2 *int     `env:"FIELD2, noinit"`
				Field3 *float64 `env:"FIELD3, noinit"`
				Field4 *bool    `env:"FIELD4"`
			}{
				// The pointer fields that had a value should initialize, but the unset
				// values should remain nil, iff they are set to noinit.
				Field1: ptrTo("banana"),
				Field2: ptrTo(int(5)),
				Field3: nil,
				Field4: ptrTo(false),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD1": "banana",
				"FIELD2": "5",
			}),
		},
		{
			name: "noinit/map",
			target: &struct {
				Field map[string]string `env:"FIELD, noinit"`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD, noinit"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/slice",
			target: &struct {
				Field []string `env:"FIELD, noinit"`
			}{},
			exp: &struct {
				Field []string `env:"FIELD, noinit"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/unsafe_pointer",
			target: &struct {
				Field unsafe.Pointer `env:"FIELD, noinit"`
			}{},
			exp: &struct {
				Field unsafe.Pointer `env:"FIELD, noinit"`
			}{
				Field: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "noinit/error_not_ptr",
			target: &struct {
				Field string `env:"FIELD, noinit"`
			}{},
			err:      ErrNoInitNotPtr,
			lookuper: MapLookuper(nil),
		},

		// Inherited configuration
		{
			name: "inherited/delimiter",
			target: &struct {
				Sub *SliceStruct `env:", delimiter=;"`
			}{},
			exp: &struct {
				Sub *SliceStruct `env:", delimiter=;"`
			}{
				Sub: &SliceStruct{
					Field: []string{"foo,", "bar|"},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,;bar|",
			}),
		},
		{
			name: "inherited/separator",
			target: &struct {
				Sub *MapStruct `env:", separator=@"`
			}{},
			exp: &struct {
				Sub *MapStruct `env:", separator=@"`
			}{
				Sub: &MapStruct{
					Field: map[string]string{"foo:": "bar=", "zip": "zap"},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:@bar=,zip@zap",
			}),
		},
		{
			name: "inherited/delimiter_separator",
			target: &struct {
				Sub *MapStruct `env:", delimiter=;, separator=@"`
			}{},
			exp: &struct {
				Sub *MapStruct `env:", delimiter=;, separator=@"`
			}{
				Sub: &MapStruct{
					Field: map[string]string{"foo,": "bar=", "zip": "zap,"},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,@bar=;zip@zap,",
			}),
		},
		{
			name: "inherited/no_init",
			target: &struct {
				Sub *MapStruct `env:", noinit"`
			}{},
			exp: &struct {
				Sub *MapStruct `env:", noinit"`
			}{
				Sub: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "inherited/overwrite",
			target: &struct {
				Sub *SliceStruct `env:", overwrite"`
			}{
				Sub: &SliceStruct{
					Field: []string{"foo", "bar"},
				},
			},
			exp: &struct {
				Sub *SliceStruct `env:", overwrite"`
			}{
				Sub: &SliceStruct{
					Field: []string{"zip", "zap"},
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "zip,zap",
			}),
		},
		{
			name: "inherited/decodeunset",
			target: &struct {
				Sub *struct {
					Level Level `env:"FIELD, decodeunset"`
				}
			}{},
			exp: &struct {
				Sub *struct {
					Level Level `env:"FIELD, decodeunset"`
				}
			}{
				Sub: &struct {
					Level Level `env:"FIELD, decodeunset"`
				}{
					Level: LevelInfo,
				},
			},
			lookuper: MapLookuper(nil),
		},
		{
			name: "inherited/required",
			target: &struct {
				Sub *SliceStruct `env:", required"`
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrMissingRequired,
		},

		// Global configuration
		{
			name: "global/delimiter",
			target: &struct {
				Sub *SliceStruct
			}{},
			exp: &struct {
				Sub *SliceStruct
			}{
				Sub: &SliceStruct{
					Field: []string{"foo,", "bar|"},
				},
			},
			defDelimiter: ";",
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,;bar|",
			}),
		},
		{
			name: "global/separator",
			target: &struct {
				Sub *MapStruct
			}{},
			exp: &struct {
				Sub *MapStruct
			}{
				Sub: &MapStruct{
					Field: map[string]string{"foo:": "bar=", "zip": "zap"},
				},
			},
			defSeparator: "@",
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:@bar=,zip@zap",
			}),
		},
		{
			name: "global/delimiter_separator",
			target: &struct {
				Sub *MapStruct
			}{},
			exp: &struct {
				Sub *MapStruct
			}{
				Sub: &MapStruct{
					Field: map[string]string{"foo,": "bar=", "zip": "zap,"},
				},
			},
			defDelimiter: ";",
			defSeparator: "@",
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo,@bar=;zip@zap,",
			}),
		},
		{
			name: "global/no_init",
			target: &struct {
				Sub *MapStruct
			}{},
			exp: &struct {
				Sub *MapStruct
			}{
				Sub: nil,
			},
			defNoInit: true,
			lookuper:  MapLookuper(nil),
		},
		{
			name: "global/overwrite",
			target: &struct {
				Sub *SliceStruct
			}{
				Sub: &SliceStruct{
					Field: []string{"foo", "bar"},
				},
			},
			exp: &struct {
				Sub *SliceStruct
			}{
				Sub: &SliceStruct{
					Field: []string{"zip", "zap"},
				},
			},
			defOverwrite: true,
			lookuper: MapLookuper(map[string]string{
				"FIELD": "zip,zap",
			}),
		},
		{
			name: "global/decodeunset",
			target: &struct {
				Sub *struct {
					Level Level `env:"LEVEL"`
				}
			}{},
			exp: &struct {
				Sub *struct {
					Level Level `env:"LEVEL"`
				}
			}{
				Sub: &struct {
					Level Level `env:"LEVEL"`
				}{
					Level: LevelInfo,
				},
			},
			defDecodeUnset: true,
			lookuper:       MapLookuper(nil),
		},
		{
			name: "global/decodeunset_nested_prefix",
			target: &struct {
				Sub struct {
					Level Level `env:"LEVEL"`
				} `env:",prefix=SUB_"`
			}{},
			exp: &struct {
				Sub struct {
					Level Level `env:"LEVEL"`
				} `env:",prefix=SUB_"`
			}{
				Sub: struct {
					Level Level `env:"LEVEL"`
				}{
					Level: LevelInfo,
				},
			},
			defDecodeUnset: true,
			lookuper:       MapLookuper(nil),
		},
		{
			name: "global/required",
			target: &struct {
				Sub *SliceStruct
			}{},
			defRequired: true,
			lookuper:    MapLookuper(nil),
			err:         ErrMissingRequired,
		},

		// Slices of named byte types
		// https://github.com/sethvargo/go-envconfig/pull/155
		{
			name: "named_byte_slices/element",
			target: &struct {
				Field []byteValue `env:"FIELD"`
			}{},
			exp: &struct {
				Field []byteValue `env:"FIELD"`
			}{
				Field: []byteValue{104, 195, 169, 0},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "hé\x00",
			}),
		},
		{
			name: "named_byte_slices/slice",
			target: &struct {
				Field byteSlice `env:"FIELD"`
			}{},
			exp: &struct {
				Field byteSlice `env:"FIELD"`
			}{
				Field: byteSlice{104, 195, 169, 0},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "hé\x00",
			}),
		},
		{
			name: "named_byte_slices/pointer",
			target: &struct {
				Field *byteSlice `env:"FIELD"`
			}{},
			exp: &struct {
				Field *byteSlice `env:"FIELD"`
			}{
				Field: ptrTo(byteSlice{104, 195, 169, 0}),
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "hé\x00",
			}),
		},
		{
			name: "named_byte_slices/map",
			target: &struct {
				Field map[string]byteSlice `env:"FIELD"`
			}{},
			exp: &struct {
				Field map[string]byteSlice `env:"FIELD"`
			}{
				Field: map[string]byteSlice{"key": {104, 195, 169, 0}},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "key:hé\x00",
			}),
		},
		{
			name: "named_byte_slices/nested_slice",
			target: &struct {
				Field []byteSlice `env:"FIELD"`
			}{},
			exp: &struct {
				Field []byteSlice `env:"FIELD"`
			}{
				Field: []byteSlice{{104, 195, 169, 0}},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "hé\x00",
			}),
		},
		{
			name: "named_byte_slices/default",
			target: &struct {
				Field byteSlice `env:"FIELD,default=hé"`
			}{},
			exp: &struct {
				Field byteSlice `env:"FIELD,default=hé"`
			}{
				Field: byteSlice{104, 195, 169},
			},
			lookuper: MapLookuper(nil),
		},

		{
			name: "named_byte_slices/decoder",
			target: &struct {
				Raw    []byte      `env:"RAW"`
				Named  []byteValue `env:"RAW"`
				Levels levels      `env:"LEVELS"`
			}{},
			exp: &struct {
				Raw    []byte      `env:"RAW"`
				Named  []byteValue `env:"RAW"`
				Levels levels      `env:"LEVELS"`
			}{
				Raw:    []byte("a,b"),
				Named:  []byteValue{'a', ',', 'b'},
				Levels: levels{1, 2},
			},
			lookuper: MapLookuper(map[string]string{
				"RAW":    "a,b",
				"LEVELS": "low,high",
			}),
		},
		{
			name: "named_byte_slices/decoder_error",
			target: &struct {
				Levels []byteLevel `env:"LEVELS"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"LEVELS": "low,unknown",
			}),
			err: errUnknownByteLevel,
		},

		// Issues - this section is specific to reproducing issues
		{
			// github.com/sethvargo/go-envconfig/issues/13
			name: "process_fields_after_decoder",
			target: &struct {
				Field1 time.Time `env:"FIELD1"`
				Field2 string    `env:"FIELD2"`
			}{},
			exp: &struct {
				Field1 time.Time `env:"FIELD1"`
				Field2 string    `env:"FIELD2"`
			}{
				Field1: time.Unix(0, 0),
				Field2: "bar",
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD1": "1970-01-01T00:00:00Z",
				"FIELD2": "bar",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/16
			name: "custom_decoder_nested",
			target: &struct {
				Field Base64ByteSlice `env:"FIELD"`
			}{},
			exp: &struct {
				Field Base64ByteSlice `env:"FIELD"`
			}{
				Field: Base64ByteSlice{
					Base64Bytes("foo"),
					Base64Bytes("bar"),
				},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": fmt.Sprintf("%s,%s",
					base64.StdEncoding.EncodeToString([]byte("foo")),
					base64.StdEncoding.EncodeToString([]byte("bar")),
				),
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/28
			name:   "embedded_prefixes/error-keys",
			target: &VCR{},
			errMsg: "VCR_REMOTE_NAME",
			lookuper: MapLookuper(map[string]string{
				"NAME":                   "vcr",
				"VCR_REMOTE_BUTTON_NAME": "button",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/61
			name: "custom_decoder_overwrite_uses_default",
			target: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{},
			exp: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelError,
			},
			lookuper: MapLookuper(nil),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/61
			name: "custom_decoder_overwrite_unset",
			target: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{},
			exp: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelDebug,
			},
			lookuper: MapLookuper(map[string]string{
				"LEVEL": "debug",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/61
			name: "custom_decoder_overwrite_existing_value",
			target: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelInfo,
			},
			exp: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelInfo,
			},
			lookuper: MapLookuper(nil),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/61
			name: "custom_decoder_overwrite_existing_value_envvar",
			target: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelInfo,
			},
			exp: &struct {
				Level Level `env:"LEVEL,overwrite,default=error"`
			}{
				Level: LevelDebug,
			},
			lookuper: MapLookuper(map[string]string{
				"LEVEL": "debug",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/64
			name: "custom_decoder_uses_decoder_no_env",
			target: &struct {
				URL *url.URL `env:",noinit"`
			}{},
			exp: &struct {
				URL *url.URL `env:",noinit"`
			}{
				URL: nil,
			},
			lookuper: MapLookuper(nil),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/64
			name: "custom_decoder_uses_decoder_env_with_value",
			target: &struct {
				URL *url.URL `env:"URL"`
			}{},
			exp: &struct {
				URL *url.URL `env:"URL"`
			}{
				URL: &url.URL{
					Scheme: "https",
					Host:   "foo.bar",
				},
			},
			lookuper: MapLookuper(map[string]string{
				"URL": "https://foo.bar",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/79
			name: "space_delimiter",
			target: &struct {
				Field map[string]string `env:"FIELD,delimiter= "`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,delimiter= "`
			}{
				Field: map[string]string{"foo": "1,2", "bar": "3,4", "zip": "zap:zoo,3"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo:1,2 bar:3,4 zip:zap:zoo,3",
			}),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/79
			name: "space_separator",
			target: &struct {
				Field map[string]string `env:"FIELD,separator= "`
			}{},
			exp: &struct {
				Field map[string]string `env:"FIELD,separator= "`
			}{
				Field: map[string]string{"foo": "bar", "zip:zap": "zoo:zil"},
			},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "foo bar,zip:zap zoo:zil",
			}),
		},
		// LookuperFunc
		{
			name: "lookuperfunc/static",
			target: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
			}{},
			lookuper: LookuperFunc(func(key string) (string, bool) {
				return "foo", true
			}),
			exp: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
			}{
				Field1: "foo",
				Field2: "foo",
			},
		},
		{
			name: "lookuperfunc/branching",
			target: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
			}{},
			lookuper: LookuperFunc(func(key string) (string, bool) {
				if key == "FIELD1" {
					return "foo", true
				}
				return "", false
			}),
			exp: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
			}{
				Field1: "foo",
				Field2: "",
			},
		},
		{
			name: "lookuperfunc/switching",
			target: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
				Field3 string `env:"FIELD3"`
			}{},
			lookuper: LookuperFunc(func(key string) (string, bool) {
				switch key {
				case "FIELD1":
					return "foo", true
				case "FIELD2":
					return "bar", true
				}
				return "", false
			}),
			exp: &struct {
				Field1 string `env:"FIELD1"`
				Field2 string `env:"FIELD2"`
				Field3 string `env:"FIELD3"`
			}{
				Field1: "foo",
				Field2: "bar",
				Field3: "",
			},
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/137
			name: "required/missing_nested_prefix_keyed_lookuper",
			target: &struct {
				DB struct {
					Password string `env:"PASSWORD, required"`
				} `env:", prefix=DB_"`
			}{},
			lookuper: &keyedTestLookuper{
				l: PrefixLookuper("APP_", MapLookuper(nil)),
			},
			err:    ErrMissingRequired,
			errMsg: "missing required value: APP_DB_PASSWORD",
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/137
			//
			// The issue's second symptom: the mutator resolvedKey must be the
			// fully-resolved name in the same composition, while originalKey
			// stays the key as defined on the struct.
			name: "mutate/resolved_key_nested_prefix_keyed_lookuper",
			target: &struct {
				DB struct {
					Password string `env:"PASSWORD"`
				} `env:", prefix=DB_"`
			}{},
			exp: &struct {
				DB struct {
					Password string `env:"PASSWORD"`
				} `env:", prefix=DB_"`
			}{
				DB: struct {
					Password string `env:"PASSWORD"`
				}{
					Password: "oKey:PASSWORD, rKey:APP_DB_PASSWORD",
				},
			},
			lookuper: &keyedTestLookuper{
				l: PrefixLookuper("APP_", MapLookuper(map[string]string{
					"APP_DB_PASSWORD": "",
				})),
			},
			mutators: []Mutator{
				MutatorFunc(func(_ context.Context, oKey, rKey, oVal, cVal string) (string, bool, error) {
					return fmt.Sprintf("oKey:%s, rKey:%s", oKey, rKey), false, nil
				}),
			},
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/141
			name:     "recursive/self_referential",
			target:   &recursiveNode{},
			lookuper: MapLookuper(nil),
			err:      ErrRecursiveStruct,
			errMsg:   "Next: envconfig.recursiveNode: struct type is recursive",
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/141
			name:     "recursive/mutually_recursive",
			target:   &recursiveA{},
			lookuper: MapLookuper(nil),
			err:      ErrRecursiveStruct,
			errMsg:   "B: A: envconfig.recursiveA: struct type is recursive",
		},
		{
			// Collections decode as leaves, so a slice-carried self-reference
			// is not recursive for the descent and must keep decoding.
			name:   "recursive/slice_carried_self_reference_ok",
			target: &recursiveTree{},
			exp: &recursiveTree{
				Name: "root",
			},
			lookuper: MapLookuper(map[string]string{
				"NAME": "root",
			}),
		},
		{
			// Materialization reaches the struct at the end of a pointer chain
			// of any depth, so a recursive type behind a nil pointer-to-pointer
			// re-enters the descent path exactly like the populated chain
			// below: the rejection is type-level, not data-dependent.
			name:   "recursive/pointer_to_pointer_nil",
			target: &doublePointerNode{},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
			err:    ErrRecursiveStruct,
			errMsg: "Next: envconfig.doublePointerNode: struct type is recursive",
		},
		{
			// A populated pointer-to-pointer chain re-enters the type, so it
			// is rejected even though its nil tail would have been skipped.
			// Deliberate: every node in the chain reads the same keys, so a
			// recursive chain has no distinct meaning per level, and a
			// deterministic type-level rejection beats a data-dependent one.
			name: "recursive/pointer_to_pointer_populated",
			target: func() *doublePointerNode {
				inner := &doublePointerNode{}
				return &doublePointerNode{Next: &inner}
			}(),
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
			err:    ErrRecursiveStruct,
			errMsg: "Next: envconfig.doublePointerNode: struct type is recursive",
		},
		{
			// Repeated sibling use of one struct type does not cycle and must
			// keep decoding: the detection is per descent path, not global.
			name: "recursive/sibling_reuse_ok",
			target: &struct {
				A reusedLeaf `env:", prefix=A_"`
				B reusedLeaf `env:", prefix=B_"`
			}{},
			exp: &struct {
				A reusedLeaf `env:", prefix=A_"`
				B reusedLeaf `env:", prefix=B_"`
			}{
				A: reusedLeaf{Value: "a"},
				B: reusedLeaf{Value: "b"},
			},
			lookuper: MapLookuper(map[string]string{
				"A_VALUE": "a",
				"B_VALUE": "b",
			}),
		},

		// Multi-level pointers
		{
			// https://github.com/sethvargo/go-envconfig/issues/143
			// A nil pointer chain of any depth ending at a struct is
			// materialized and written back, wired through every level.
			name: "multi_pointer/materializes_nil_chain",
			target: &struct {
				P **pointerChainLeaf
			}{},
			exp: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo(ptrTo(pointerChainLeaf{Value: "v"})),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			name: "multi_pointer/materializes_nil_chain_deep",
			target: &struct {
				P ***pointerChainLeaf
			}{},
			exp: &struct {
				P ***pointerChainLeaf
			}{
				P: ptrTo(ptrTo(ptrTo(pointerChainLeaf{Value: "v"}))),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			// Without noinit, a nil chain is initialized even when nothing was
			// set, matching the single-level behavior.
			name: "multi_pointer/initializes_empty_chain",
			target: &struct {
				P **pointerChainLeaf
			}{},
			exp: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo(ptrTo(pointerChainLeaf{})),
			},
			lookuper: MapLookuper(nil),
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/143
			// A nil pointer partway down a populated chain: the write-back
			// goes to that pointer, not to the field, which used to panic in
			// reflect.Set.
			name: "multi_pointer/inner_nil_write_back",
			target: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo((*pointerChainLeaf)(nil)),
			},
			exp: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo(ptrTo(pointerChainLeaf{Value: "v"})),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			// noinit holds across the whole chain: nothing was set, so the
			// field stays nil at every level.
			name: "multi_pointer/noinit_keeps_chain_nil",
			target: &struct {
				P **pointerChainLeaf `env:",noinit"`
			}{},
			exp: &struct {
				P **pointerChainLeaf `env:",noinit"`
			}{},
			lookuper: MapLookuper(nil),
		},
		{
			// noinit with a populated outer pointer and nothing set: the nil
			// inner pointer is left alone.
			name: "multi_pointer/noinit_keeps_inner_nil",
			target: &struct {
				P **pointerChainLeaf `env:",noinit"`
			}{
				P: ptrTo((*pointerChainLeaf)(nil)),
			},
			exp: &struct {
				P **pointerChainLeaf `env:",noinit"`
			}{
				P: ptrTo((*pointerChainLeaf)(nil)),
			},
			lookuper: MapLookuper(nil),
		},
		{
			// A fully populated chain decodes in place, no write-back needed.
			name: "multi_pointer/populated_chain_in_place",
			target: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo(ptrTo(pointerChainLeaf{})),
			},
			exp: &struct {
				P **pointerChainLeaf
			}{
				P: ptrTo(ptrTo(pointerChainLeaf{Value: "v"})),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			// A prefix descends through any pointer depth; it used to be
			// rejected with ErrPrefixNotStruct beyond one level.
			name: "multi_pointer/prefix_descends_chain",
			target: &struct {
				Sub **pointerChainLeaf `env:", prefix=SUB_"`
			}{},
			exp: &struct {
				Sub **pointerChainLeaf `env:", prefix=SUB_"`
			}{
				Sub: ptrTo(ptrTo(pointerChainLeaf{Value: "v"})),
			},
			lookuper: MapLookuper(map[string]string{
				"SUB_VALUE": "v",
			}),
		},
		{
			// A named pointer type as the field type: the attached value must
			// carry the declared type, which only assignability permits (an
			// identity-based rebuild of the chain never terminates).
			name: "multi_pointer/named_pointer",
			target: &struct {
				P namedLeafPointer
			}{},
			exp: &struct {
				P namedLeafPointer
			}{
				P: namedLeafPointer(ptrTo(pointerChainLeaf{Value: "v"})),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			// A named pointer type in the middle of the chain.
			name: "multi_pointer/pointer_to_named_pointer",
			target: &struct {
				P *namedLeafPointer
			}{},
			exp: &struct {
				P *namedLeafPointer
			}{
				P: ptrTo(namedLeafPointer(ptrTo(pointerChainLeaf{Value: "v"}))),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},
		{
			// A named pointer-to-pointer type as the field type.
			name: "multi_pointer/named_double_pointer",
			target: &struct {
				P namedDoubleLeafPointer
			}{},
			exp: &struct {
				P namedDoubleLeafPointer
			}{
				P: namedDoubleLeafPointer(ptrTo(ptrTo(pointerChainLeaf{Value: "v"}))),
			},
			lookuper: MapLookuper(map[string]string{
				"VALUE": "v",
			}),
		},

		// Recursive pointer types
		{
			// A self-referential pointer type never reaches a value to decode
			// into, so it is rejected up front, nil or not. A non-nil chain
			// used to spin the dereference loop forever.
			name: "recursive_pointer/nil",
			target: &struct {
				Link selfPointer
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrRecursivePointer,
			errMsg:   "Link: envconfig.selfPointer: pointer type is recursive",
		},
		{
			// https://github.com/sethvargo/go-envconfig/issues/143
			name: "recursive_pointer/self_pointing_value",
			target: func() any {
				var p selfPointer
				p = &p
				return &struct {
					Link selfPointer
				}{
					Link: p,
				}
			}(),
			lookuper: MapLookuper(nil),
			err:      ErrRecursivePointer,
			errMsg:   "Link: envconfig.selfPointer: pointer type is recursive",
		},
		{
			// Mutually recursive pointer types are the same cycle one step
			// apart.
			name: "recursive_pointer/mutual",
			target: &struct {
				Link mutualPointerA
			}{},
			lookuper: MapLookuper(nil),
			err:      ErrRecursivePointer,
			errMsg:   "Link: envconfig.mutualPointerA: pointer type is recursive",
		},
		{
			// A tagged nil field of a recursive pointer type used to reach the
			// pointer materialization in processField and allocate without
			// bound.
			name: "recursive_pointer/tagged_nil",
			target: &struct {
				Link selfPointer `env:"LINK"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"LINK": "x",
			}),
			err:    ErrRecursivePointer,
			errMsg: "Link: envconfig.selfPointer: pointer type is recursive",
		},
		{
			// Collection elements decode through processField and its pointer
			// materialization directly, without passing the field-level check,
			// so the element type is rejected there.
			name: "recursive_pointer/slice_element",
			target: &struct {
				Links []selfPointer `env:"LINKS"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"LINKS": "a",
			}),
			err:    ErrRecursivePointer,
			errMsg: "envconfig.selfPointer: pointer type is recursive",
		},

		{
			name: "unsupported/struct_slice_element",
			target: &struct {
				Field []struct {
					X int `env:"X"`
				} `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "a,b",
			}),
			err: ErrUnsupportedType,
		},
		{
			name: "unsupported/func_field",
			target: &struct {
				Field func() `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "x",
			}),
			err: ErrUnsupportedType,
		},
		{
			name: "unsupported/chan_field",
			target: &struct {
				Field chan int `env:"FIELD"`
			}{},
			lookuper: MapLookuper(map[string]string{
				"FIELD": "x",
			}),
			err: ErrUnsupportedType,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			if err := ProcessWith(ctx, &Config{
				Target:             tc.target,
				Lookuper:           tc.lookuper,
				DefaultDelimiter:   tc.defDelimiter,
				DefaultSeparator:   tc.defSeparator,
				DefaultNoInit:      tc.defNoInit,
				DefaultOverwrite:   tc.defOverwrite,
				DefaultDecodeUnset: tc.defDecodeUnset,
				DefaultRequired:    tc.defRequired,
				Mutators:           tc.mutators,
			}); err != nil {
				if tc.err == nil && tc.errMsg == "" {
					t.Fatal(err)
				}

				if tc.err != nil && !errors.Is(err, tc.err) {
					t.Fatalf("expected \n%+v\n to be \n%+v\n", err, tc.err)
				}

				if got, want := err.Error(), tc.errMsg; want != "" && !strings.Contains(got, want) {
					t.Fatalf("expected \n%+v\n to match \n%+v\n", got, want)
				}

				// There's an error, but it passed all our tests, so return now.
				return
			}

			opts := cmp.AllowUnexported(
				// Custom decoder type
				CustomDecoderType{},

				// Custom standard library interfaces decoder type
				CustomStdLibDecodingType{},

				// Custom decoder type that returns an error
				CustomTypeError{},

				// Anonymous struct with private fields
				struct{ field string }{},
			)
			if diff := cmp.Diff(tc.exp, tc.target, opts); diff != "" {
				t.Fatalf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestMustProcess(t *testing.T) {
	cases := []struct {
		name     string
		target   any
		exp      any
		env      map[string]string
		expPanic bool
	}{
		{
			name: "panics_on_error",
			target: &struct {
				Field string `env:"FIELD,required"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,required"`
			}{},
			env:      nil,
			expPanic: true,
		},
		{
			name: "returns_value",
			target: &struct {
				Field string `env:"FIELD,required"`
			}{},
			exp: &struct {
				Field string `env:"FIELD,required"`
			}{
				Field: "value",
			},
			env: map[string]string{
				"FIELD": "value",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			defer func() {
				if r := recover(); r != nil {
					if !tc.expPanic {
						t.Fatal(r)
					}
				} else if tc.expPanic {
					t.Errorf("expected a panic")
				}
			}()

			ctx := context.Background()
			got := MustProcess(ctx, tc.target)

			if got != tc.target {
				t.Errorf("expected result to be the same object as target (%#v, %#v)", got, tc.target)
			}

			if diff := cmp.Diff(tc.exp, tc.target); diff != "" {
				t.Fatalf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestValidateEnvName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		exp  bool
	}{
		{
			name: "empty",
			in:   "",
			exp:  false,
		},
		{
			name: "space",
			in:   " ",
			exp:  false,
		},
		{
			name: "digit_start",
			in:   "1FOO",
			exp:  false,
		},
		{
			name: "emoji_start",
			in:   "🚀",
			exp:  false,
		},
		{
			name: "lowercase_start",
			in:   "f",
			exp:  true,
		},
		{
			name: "lowercase",
			in:   "foo",
			exp:  true,
		},
		{
			name: "uppercase_start",
			in:   "F",
			exp:  true,
		},
		{
			name: "uppercase",
			in:   "FOO",
			exp:  true,
		},
		{
			name: "underscore_start",
			in:   "_foo",
			exp:  true,
		},
		{
			name: "emoji_middle",
			in:   "FOO🚀",
			exp:  false,
		},
		{
			name: "space_middle",
			in:   "FOO BAR",
			exp:  false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got, want := validateEnvName(tc.in), tc.exp; got != want {
				t.Errorf("expected %q to be %t (got %t)", tc.in, want, got)
			}
		})
	}
}

func TestNoInitZeroStructDecoder(t *testing.T) {
	t.Run("explicit", func(t *testing.T) {
		var target struct {
			Time *time.Time `env:"TIME,noinit"`
			URL  **url.URL  `env:"URL,noinit"`
		}
		cfg := &Config{
			Target: &target,
			Lookuper: MapLookuper(map[string]string{
				"TIME": "0001-01-01T00:00:00Z",
				"URL":  "",
			}),
		}
		if err := ProcessWith(t.Context(), cfg); err != nil {
			t.Fatal(err)
		}
		if target.Time == nil || !target.Time.IsZero() {
			t.Errorf("Time = %v, want initialized zero time", target.Time)
		}
		if target.URL == nil || *target.URL == nil || **target.URL != (url.URL{}) {
			t.Errorf("URL = %v, want a pointer chain to an empty URL", target.URL)
		}
	})

	t.Run("default", func(t *testing.T) {
		var target struct {
			Time *time.Time `env:"TIME,noinit,default=0001-01-01T00:00:00Z"`
		}
		if err := ProcessWith(t.Context(), &Config{Target: &target, Lookuper: MapLookuper(nil)}); err != nil {
			t.Fatal(err)
		}
		if target.Time == nil || !target.Time.IsZero() {
			t.Errorf("Time = %v, want initialized zero time from default", target.Time)
		}
	})

	t.Run("unset", func(t *testing.T) {
		var target struct {
			Time *time.Time `env:"TIME,noinit"`
			URL  *url.URL   `env:"URL,decodeunset,noinit"`
		}
		if err := ProcessWith(t.Context(), &Config{Target: &target, Lookuper: MapLookuper(nil)}); err != nil {
			t.Fatal(err)
		}
		if target.Time != nil {
			t.Errorf("Time = %v, want nil when no value was supplied", target.Time)
		}
		if target.URL != nil {
			t.Errorf("URL = %v, want nil if forced decoding of absent input produces zero", target.URL)
		}
	})

	t.Run("decode error", func(t *testing.T) {
		var target struct {
			Time *time.Time `env:"TIME,noinit"`
		}
		cfg := &Config{Target: &target, Lookuper: MapLookuper(map[string]string{"TIME": "invalid"})}
		if err := ProcessWith(t.Context(), cfg); err == nil {
			t.Fatal("ProcessWith accepted an invalid timestamp")
		}
		if target.Time != nil {
			t.Errorf("Time = %v, want nil after a failed decode", target.Time)
		}
	})
}

func TestPrefixLookuperUnwrap(t *testing.T) {
	t.Parallel()

	base := MapLookuper(map[string]string{"KEY": "value"})

	cases := []struct {
		name     string
		lookuper Lookuper
	}{
		{
			name:     "plain",
			lookuper: PrefixLookuper("PREFIX_", base),
		},
		{
			name:     "unwrappable",
			lookuper: PrefixLookuper("PREFIX_", &unwrappableTestLookuper{l: base}),
		},
		{
			name: "unwrappable_nested",
			lookuper: PrefixLookuper("PREFIX_", &unwrappableTestLookuper{
				l: &unwrappableTestLookuper{l: base},
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Unwrap used to spin forever when the child lookuper was itself
			// unwrappable, so run it under a watchdog to fail fast instead of
			// hanging the suite on a regression:
			//
			//     https://github.com/sethvargo/go-envconfig/issues/135
			//
			unwrapped := make(chan Lookuper, 1)
			go func() {
				unwrapped <- tc.lookuper.(*prefixLookuper).Unwrap()
			}()

			select {
			case got := <-unwrapped:
				if _, ok := got.(unwrappableLookuper); ok {
					t.Errorf("expected Unwrap to return the root lookuper, got the still-unwrappable %T", got)
				}
				if v, ok := got.Lookup("KEY"); !ok || v != "value" {
					t.Errorf("expected the root lookuper to resolve KEY (got %q, %t)", v, ok)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("Unwrap did not terminate")
			}
		})
	}
}

func TestPrefixLookuperKey(t *testing.T) {
	t.Parallel()

	base := MapLookuper(map[string]string{"A_B_KEY": "value"})

	cases := []struct {
		name     string
		lookuper Lookuper
		expKey   string
		expFound bool
	}{
		{
			name:     "plain",
			lookuper: PrefixLookuper("PREFIX_", base),
			expKey:   "PREFIX_KEY",
			expFound: false,
		},
		{
			name:     "stacked_prefixes_flatten",
			lookuper: PrefixLookuper("B_", PrefixLookuper("A_", base)),
			expKey:   "A_B_KEY",
			expFound: true,
		},
		{
			name: "keyed_wrapped_lookuper",
			lookuper: PrefixLookuper("B_", &keyedTestLookuper{
				l: PrefixLookuper("A_", base),
			}),
			expKey:   "A_B_KEY",
			expFound: true,
		},
		{
			// A lookuper that does not implement the keyed extension hides its
			// name mapping: Key stops at the local prefix, but Lookup still
			// resolves through the chain.
			name: "unkeyed_wrapped_lookuper",
			lookuper: PrefixLookuper("B_", &unwrappableTestLookuper{
				l: PrefixLookuper("A_", base),
			}),
			expKey:   "B_KEY",
			expFound: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got, want := tc.lookuper.(keyedLookuper).Key("KEY"), tc.expKey; got != want {
				t.Errorf("expected Key(%q) to be %q (got %q)", "KEY", want, got)
			}

			v, ok := tc.lookuper.Lookup("KEY")
			if got, want := ok, tc.expFound; got != want {
				t.Errorf("expected Lookup(%q) found to be %t (got %t)", "KEY", want, got)
			}
			if tc.expFound && v != "value" {
				t.Errorf("expected Lookup(%q) to resolve %q (got %q)", "KEY", "value", v)
			}
		})
	}
}

func ptrTo[T any](i T) *T {
	return &i
}

func TestKeyAndOpts(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		tag     string
		key     string
		opts    options
		wantErr error
	}{
		{
			name: "empty",
			tag:  "",
			key:  "",
			opts: options{},
		},
		{
			name: "key_only",
			tag:  "FIELD",
			key:  "FIELD",
			opts: options{},
		},
		{
			name: "key_trims_space",
			tag:  " FIELD ",
			key:  "FIELD",
			opts: options{},
		},
		{
			name: "required",
			tag:  "FIELD,required",
			key:  "FIELD",
			opts: options{
				Required: true,
			},
		},
		{
			name: "required_leading_space",
			tag:  "FIELD, required",
			key:  "FIELD",
			opts: options{
				Required: true,
			},
		},
		{
			name: "required_trailing_space",
			tag:  "FIELD,required ",
			key:  "FIELD",
			opts: options{
				Required: true,
			},
		},
		{
			name: "required_mixed_case",
			tag:  "FIELD,ReQuIrEd",
			key:  "FIELD",
			opts: options{
				Required: true,
			},
		},
		{
			name: "noinit",
			tag:  "FIELD,noinit",
			key:  "FIELD",
			opts: options{
				NoInit: true,
			},
		},
		{
			name: "overwrite",
			tag:  "FIELD,overwrite",
			key:  "FIELD",
			opts: options{
				Overwrite: true,
			},
		},
		{
			name: "decodeunset",
			tag:  "FIELD,decodeunset",
			key:  "FIELD",
			opts: options{
				DecodeUnset: true,
			},
		},
		{
			name: "prefix",
			tag:  "FIELD,prefix=PX_",
			key:  "FIELD",
			opts: options{
				Prefix: "PX_",
			},
		},
		{
			name: "delimiter",
			tag:  "FIELD,delimiter=;",
			key:  "FIELD",
			opts: options{
				Delimiter: ";",
			},
		},
		{
			name: "separator",
			tag:  "FIELD,separator==",
			key:  "FIELD",
			opts: options{
				Separator: "=",
			},
		},
		{
			name: "delimiter_escaped_comma",
			tag:  "FIELD,delimiter=\\,",
			key:  "FIELD",
			opts: options{
				Delimiter: ",",
			},
		},
		{
			name: "value_preserves_trailing_space",
			tag:  "FIELD,delimiter= ",
			key:  "FIELD",
			opts: options{
				Delimiter: " ",
			},
		},
		{
			name: "default_simple",
			tag:  "FIELD,default=foo",
			key:  "FIELD",
			opts: options{
				Default: "foo",
			},
		},
		{
			name: "default_with_commas",
			tag:  "FIELD,default=foo,bar,baz",
			key:  "FIELD",
			opts: options{
				Default: "foo,bar,baz",
			},
		},
		{
			name: "default_leading_space",
			tag:  "FIELD, default=foo,bar",
			key:  "FIELD",
			opts: options{
				Default: "foo,bar",
			},
		},
		{
			name: "default_leading_tab",
			tag:  "FIELD,\tdefault=foo",
			key:  "FIELD",
			opts: options{Default: "foo"},
		},
		{
			name: "default_leading_newline",
			tag:  "FIELD,\ndefault=foo",
			key:  "FIELD",
			opts: options{Default: "foo"},
		},
		{
			name: "default_unicode_whitespace_preserves_value",
			tag:  "FIELD,\u00a0\u2003default= foo \t",
			key:  "FIELD",
			opts: options{Default: " foo \t"},
		},
		{
			name: "default_escaped_leading_tab",
			tag:  "FIELD,\tdefault=a\\,b",
			key:  "FIELD",
			opts: options{Default: "a,b"},
		},
		{
			name: "default_escaped_unicode_whitespace_preserves_value",
			tag:  "FIELD,\u00a0\u2003default= a\\,b \t",
			key:  "FIELD",
			opts: options{Default: " a,b \t"},
		},
		{
			name: "default_after_keyword_with_whitespace",
			tag:  "FIELD,overwrite,\tdefault=foo",
			key:  "FIELD",
			opts: options{Overwrite: true, Default: "foo"},
		},
		{
			name: "default_escaped_comma",
			tag:  "FIELD,default=a\\,b",
			key:  "FIELD",
			opts: options{
				Default: "a,b",
			},
		},
		{
			name: "default_escaped_dollar",
			tag:  "FIELD,default=\\$X",
			key:  "FIELD",
			opts: options{
				Default: "\\$X",
			},
		},
		{
			name: "default_has_equals",
			tag:  "FIELD,default=has=equals",
			key:  "FIELD",
			opts: options{
				Default: "has=equals",
			},
		},
		{
			name: "multiple_opts",
			tag:  "FIELD,prefix=PX_,required",
			key:  "FIELD",
			opts: options{
				Prefix:   "PX_",
				Required: true,
			},
		},
		{
			// Preserves existing behavior: a mixed-case value-option name is
			// matched but not stripped, so the option name leaks into the value.
			name: "mixed_case_prefix_not_stripped",
			tag:  "FIELD,PREFIX=PX_",
			key:  "FIELD",
			opts: options{
				Prefix: "PREFIX=PX_",
			},
		},
		{
			name:    "unknown_option",
			tag:     "FIELD,bogus",
			wantErr: ErrUnknownOption,
		},
		{
			name:    "invalid_name",
			tag:     "bad-name",
			wantErr: ErrInvalidEnvvarName,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			key, opts, err := keyAndOpts(tc.tag)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if key != tc.key {
				t.Errorf("key: got %q, want %q", key, tc.key)
			}
			if diff := cmp.Diff(tc.opts, opts); diff != "" {
				t.Errorf("opts mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
