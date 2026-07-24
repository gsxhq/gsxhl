package gsxhl

import _ "embed"

// The CSS and JavaScript highlight queries are copied verbatim from their
// upstream grammars (tree-sitter-css, tree-sitter-javascript) at the versions
// pinned in go.mod — //go:embed cannot read across module boundaries, so a
// copy is unavoidable. Refresh with `make sync-queries`; TestQueriesCompile
// fails if a copy stops matching the grammar it is paired with.
//
// The gsx query is NOT copied: it arrives with the parser from the
// tree-sitter-gsx module, so the two can never disagree.

//go:embed queries/css/highlights.scm
var CSSHighlights []byte

//go:embed queries/javascript/highlights.scm
var JSHighlights []byte
