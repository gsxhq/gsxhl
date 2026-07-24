package gsxhl_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	treesittergsx "github.com/gsxhq/tree-sitter-gsx"

	"github.com/gsxhq/gsxhl"
)

// captureRe finds capture names in a query. Quoted literals are stripped
// first because CSS at-rules ("@media", "@import") look exactly like
// captures once the quotes are gone.
var (
	quotedRe  = regexp.MustCompile(`"[^"]*"`)
	captureRe = regexp.MustCompile(`@([a-z][a-z._]*)`)
)

func queryCaptures(query []byte) []string {
	var out []string
	for _, m := range captureRe.FindAllStringSubmatch(quotedRe.ReplaceAllString(string(query), ""), -1) {
		out = append(out, m[1])
	}
	return out
}

// TestCaptureNamesCoverQueries fails when a query emits a capture that
// captureNames does not list, which would silently render those tokens
// unstyled. Captures beginning with "_" are query-internal helpers, and
// "none" means deliberately unstyled — both are expected to be absent.
func TestCaptureNamesCoverQueries(t *testing.T) {
	recognized := gsxhl.CaptureNames()

	// A capture is covered if it is listed, or if a prefix of it is: the
	// highlighter falls back along dots, so "function.method" is styled by
	// "function" when only that is listed.
	covered := func(capture string) bool {
		for {
			if slices.Contains(recognized, capture) {
				return true
			}
			i := strings.LastIndex(capture, ".")
			if i < 0 {
				return false
			}
			capture = capture[:i]
		}
	}

	for _, q := range []struct {
		name  string
		query []byte
	}{
		{"gsx", treesittergsx.Highlights},
		{"css", gsxhl.CSSHighlights},
		{"javascript", gsxhl.JSHighlights},
	} {
		seen := map[string]bool{}
		for _, capture := range queryCaptures(q.query) {
			if capture == "none" || strings.HasPrefix(capture, "_") || seen[capture] {
				continue
			}
			seen[capture] = true
			if !covered(capture) {
				t.Errorf("%s query emits @%s, which no entry in captureNames covers", q.name, capture)
			}
		}
	}
}

// TestCaptureNamesAreUnique guards the slice's other invariant: index is the
// highlight value, so a duplicate would make one entry unreachable.
func TestCaptureNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, n := range gsxhl.CaptureNames() {
		if seen[n] {
			t.Errorf("duplicate capture name %q", n)
		}
		seen[n] = true
	}
}

// TestClassName pins the CSS class mapping, which stylesheets depend on.
func TestClassName(t *testing.T) {
	for capture, want := range map[string]string{
		"keyword":             "ts-keyword",
		"punctuation.bracket": "ts-punctuation-bracket",
		"function.method":     "ts-function-method",
	} {
		if got := gsxhl.ClassName(capture); got != want {
			t.Errorf("ClassName(%q) = %q, want %q", capture, got, want)
		}
	}
}
