package gsxhl_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_css "github.com/tree-sitter/tree-sitter-css/bindings/go"
	tree_sitter_javascript "github.com/tree-sitter/tree-sitter-javascript/bindings/go"
	"unsafe"

	"github.com/gsxhq/gsxhl"
)

// TestQueriesCompile pairs each copied query with the grammar it was copied
// from, at the version go.mod pins. If `make sync-queries` is skipped after a
// grammar bump and the new grammar renames a node, this fails here instead of
// silently dropping that language's colors.
//
// The gsx query needs no such test: it ships with its parser from the
// tree-sitter-gsx module, which tests them together.
func TestQueriesCompile(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lang  unsafe.Pointer
		query []byte
	}{
		{"css", tree_sitter_css.Language(), gsxhl.CSSHighlights},
		{"javascript", tree_sitter_javascript.Language(), gsxhl.JSHighlights},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.query) == 0 {
				t.Fatal("embedded query is empty")
			}
			q, err := tree_sitter.NewQuery(tree_sitter.NewLanguage(tc.lang), string(tc.query))
			if err != nil {
				t.Fatalf("query no longer compiles against the pinned grammar (re-run `make sync-queries`): %v", err)
			}
			defer q.Close()
			if q.PatternCount() == 0 {
				t.Error("query compiled but contains no patterns")
			}
		})
	}
}
