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
	"errors"
	"slices"
	"testing"
)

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

func TestProcessByteSliceElementDecoder(t *testing.T) {
	type rawByte uint8
	type levels []byteLevel

	t.Run("decoder and raw bytes", func(t *testing.T) {
		var target struct {
			Raw    []byte    `env:"RAW"`
			Named  []rawByte `env:"RAW"`
			Levels levels    `env:"LEVELS"`
		}
		err := ProcessWith(context.Background(), &Config{
			Target: &target,
			Lookuper: MapLookuper(map[string]string{
				"RAW":    "a,b",
				"LEVELS": "low,high",
			}),
		})
		if err != nil {
			t.Fatal(err)
		}
		if string(target.Raw) != "a,b" || !slices.Equal(target.Named, []rawByte{'a', ',', 'b'}) {
			t.Fatalf("raw byte slices = %q and %v, want raw bytes for a,b", target.Raw, target.Named)
		}
		if !slices.Equal(target.Levels, levels{1, 2}) {
			t.Fatalf("decoded levels = %v, want [1 2]", target.Levels)
		}
	})

	t.Run("decoder error", func(t *testing.T) {
		var target struct {
			Levels []byteLevel `env:"LEVELS"`
		}
		err := ProcessWith(context.Background(), &Config{
			Target:   &target,
			Lookuper: MapLookuper(map[string]string{"LEVELS": "low,unknown"}),
		})
		if !errors.Is(err, errUnknownByteLevel) {
			t.Fatalf("ProcessWith returned %v, want %v", err, errUnknownByteLevel)
		}
	})
}
