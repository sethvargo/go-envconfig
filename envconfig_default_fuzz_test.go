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
	"os"
	"strings"
	"testing"
)

func FuzzLookupDefault(f *testing.F) {
	cases := []struct {
		def string
		val string
	}{
		{def: "", val: "value"},
		{def: "$KEY", val: "value"},
		{def: "${KEY}baz", val: "$"},
		{def: `\$KEY`, val: "value"},
		{def: `\\$KEY`, val: "value"},
		{def: `C:\Personal\\$KEY`, val: "value"},
		{def: `${\$}`, val: "value"},

		// Control bytes used to be rewritten:
		//
		//     https://github.com/sethvargo/go-envconfig/pull/173
		//
		{def: "\x00\b", val: ""},
		{def: "$KEY", val: "a\x00b"},
		{def: "$KEY", val: "a\bb"},
		{def: `\$$KEY`, val: "a\bb"},
	}

	for _, tc := range cases {
		f.Add(tc.def, tc.val)
	}

	f.Fuzz(func(t *testing.T, def, val string) {
		t.Parallel()

		l := MapLookuper(map[string]string{"KEY": val})

		got, found, usedDefault, err := lookup("MISSING", false, def, l)
		if err != nil {
			t.Fatal(err)
		}
		if found {
			t.Errorf("expected MISSING to not be found")
		}
		if got, want := usedDefault, def != ""; got != want {
			t.Errorf("expected usedDefault to be %t (got %t)", want, got)
		}
		if want := testExpandDefault(def, val); got != want {
			t.Errorf("expected %q with KEY=%q to be %q (got %q)", def, val, want, got)
		}
	})
}

// testExpandDefault is a simpler, slower version of expandDefault. It splits on
// the escape sequences and expands everything in between, where $KEY is val.
func testExpandDefault(def, val string) string {
	expand := func(s string) string {
		return os.Expand(s, func(k string) string {
			if k == "KEY" {
				return val
			}
			return ""
		})
	}

	// Escaped backslashes are resolved first, so that the second backslash can
	// not also escape a dollar sign.
	parts := strings.Split(def, `\\`)
	for i, part := range parts {
		subparts := strings.Split(part, `\$`)
		for j, subpart := range subparts {
			subparts[j] = expand(subpart)
		}
		parts[i] = strings.Join(subparts, "$")
	}
	return strings.Join(parts, `\`)
}
