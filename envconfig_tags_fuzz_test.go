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
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func FuzzKeyAndOpts(f *testing.F) {
	cases := []string{
		"",
		"FIELD",
		" FIELD ",
		"bad-name",
		"bad-name,required",
		`bad-name,default=a\,b`,
		"\xff",
		",required",
		"FIELD,",
		"FIELD,required,",
		"FIELD,unknown",
		`FIELD,unknown\`,
		"FIELD,required",
		"FIELD, overwrite ,decodeunset",
		"FIELD,NoInit",
		"FIELD,prefix=PREFIX_",
		"FIELD,PREFIX=PREFIX_",
		"FIELD,delimiter=;,separator= ",
		`FIELD,delimiter=\,,separator=|`,
		"FIELD,default=",
		"FIELD,default=a,b",
		"FIELD, default= a ",
		"FIELD,DEFAULT=a",
		"FIELD,default=a,required",
		`FIELD,default=a\,b`,
		`FIELD,required,default=\$KEY`,
	}

	for _, tc := range cases {
		f.Add(tc)
	}

	f.Fuzz(func(t *testing.T, tag string) {
		t.Parallel()

		key, opts, err := keyAndOpts(tag)

		// The fast paths must return the same result as splitting the tag.
		wantKey, wantOpts, wantErr := keyAndOptsEscaped(tag)
		if got, want := fmt.Sprint(err), fmt.Sprint(wantErr); got != want {
			t.Fatalf("expected error for %q to be %q (got %q)", tag, want, got)
		}
		if got, want := errors.Unwrap(err), errors.Unwrap(wantErr); got != want {
			t.Fatalf("expected error for %q to wrap %v (got %v)", tag, want, got)
		}
		if err != nil {
			return
		}
		if got, want := key, wantKey; got != want {
			t.Errorf("expected key for %q to be %q (got %q)", tag, want, got)
		}
		if diff := cmp.Diff(wantOpts, opts); diff != "" {
			t.Errorf("opts for %q mismatch (-want, +got):\n%s", tag, diff)
		}

		// A trailing backslash escapes the comma after it, so these values can't be
		// rebuilt.
		if strings.HasSuffix(opts.Delimiter, `\`) ||
			strings.HasSuffix(opts.Prefix, `\`) ||
			strings.HasSuffix(opts.Separator, `\`) {
			return
		}

		// Parsing a tag that was built from the options must not change them.
		tag = testBuildTag(key, opts)
		gotKey, gotOpts, err := keyAndOpts(tag)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tag, err)
		}
		if got, want := gotKey, key; got != want {
			t.Errorf("expected key for %q to be %q (got %q)", tag, want, got)
		}
		if diff := cmp.Diff(opts, gotOpts); diff != "" {
			t.Errorf("opts for %q mismatch (-want, +got):\n%s", tag, diff)
		}
	})
}

// testBuildTag is the inverse of keyAndOpts.
func testBuildTag(key string, opts options) string {
	escape := func(s string) string {
		return strings.ReplaceAll(s, ",", "\\,")
	}

	parts := []string{key}
	if opts.DecodeUnset {
		parts = append(parts, optDecodeUnset)
	}
	if opts.NoInit {
		parts = append(parts, optNoInit)
	}
	if opts.Overwrite {
		parts = append(parts, optOverwrite)
	}
	if opts.Required {
		parts = append(parts, optRequired)
	}
	if v := opts.Delimiter; v != "" {
		parts = append(parts, optDelimiter+escape(v))
	}
	if v := opts.Prefix; v != "" {
		parts = append(parts, optPrefix+escape(v))
	}
	if v := opts.Separator; v != "" {
		parts = append(parts, optSeparator+escape(v))
	}

	// The default must be last, because it includes the rest of the tag.
	if v := opts.Default; v != "" {
		parts = append(parts, optDefault+escape(v))
	}
	return strings.Join(parts, ",")
}
