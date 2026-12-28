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
	"strings"
	"testing"
	"unicode"

	"github.com/google/go-cmp/cmp"
)

func FuzzKeyAndOpts(f *testing.F) {
	cases := []string{
		"",
		"FIELD",
		" FIELD ",
		"bad-name",
		"\xff",
		",required",
		"FIELD,",
		"FIELD,required,",
		"FIELD,unknown",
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
		key, opts, err := keyAndOpts(tag)

		// The fast paths must return the same result as splitting the tag.
		wantKey, wantOpts, wantErr := testKeyAndOpts(tag)
		if wantErr != nil {
			if !errors.Is(err, wantErr) {
				t.Fatalf("expected error for %q to be %v (got %v)", tag, wantErr, err)
			}
			return
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tag, err)
		}
		if got, want := key, wantKey; got != want {
			t.Errorf("expected key for %q to be %q (got %q)", tag, want, got)
		}
		if diff := cmp.Diff(wantOpts, opts); diff != "" {
			t.Errorf("opts for %q mismatch (-want, +got):\n%s", tag, diff)
		}

		// There is no way to escape a backslash, so these tags cannot be rebuilt.
		if strings.Contains(opts.Prefix+opts.Delimiter+opts.Separator+opts.Default, `\`) {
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

// testKeyAndOpts is a version of keyAndOpts without the fast paths. It returns
// the sentinel error, if any.
func testKeyAndOpts(tag string) (string, options, error) {
	var opts options

	parts := splitString(tag, ",", "\\")
	key, tagOpts := strings.TrimSpace(parts[0]), parts[1:]
	if key != "" && !validateEnvName(key) {
		return "", opts, ErrInvalidEnvvarName
	}

	for i, o := range tagOpts {
		isDefault, err := applyTagOption(o, &opts)
		if err != nil {
			return "", opts, ErrUnknownOption
		}
		if isDefault {
			o = strings.TrimLeftFunc(strings.Join(tagOpts[i:], ","), unicode.IsSpace)
			opts.Default = strings.TrimPrefix(o, optDefault)
			break
		}
	}
	return key, opts, nil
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
