// Package gsxhl renders gsx source to highlighted HTML using tree-sitter.
//
// Output is semantic: each token is wrapped in a <span> carrying a "ts-"
// prefixed class derived from its tree-sitter capture (ts-keyword, ts-tag,
// ts-attribute, …), leaving all color choices to CSS. One stylesheet can
// therefore theme light and dark without re-highlighting.
//
// The gsx grammar parses Go natively, so Go snippets highlight through
// LangGSX with no separate Go configuration; CSS and JavaScript are injected
// into <style>/<script> bodies and css`…`/js`…` literals, and are also
// available standalone for plain .css/.js snippets.
package gsxhl

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
	"unsafe"

	highlight "github.com/jackielii/go-tree-sitter-highlight"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_css "github.com/tree-sitter/tree-sitter-css/bindings/go"
	tree_sitter_javascript "github.com/tree-sitter/tree-sitter-javascript/bindings/go"

	treesittergsx "github.com/gsxhq/tree-sitter-gsx"
	tree_sitter_gsx "github.com/gsxhq/tree-sitter-gsx/bindings/go"
)

// Supported languages.
const (
	LangGSX = "gsx"        // gsx markup + native Go
	LangCSS = "css"        // standalone CSS
	LangJS  = "javascript" // standalone JavaScript
)

// captureNames is the recognized capture set: the union of the capture names
// the gsx, CSS and JavaScript highlight queries actually emit. Index into
// this slice is the Highlight value the highlighter returns, which is why it
// is a slice and not a set.
//
// Names not listed here fall back to their longest listed prefix
// (function.method → function when only "function" is present), and a capture
// with no listed prefix renders unwrapped. Keep this in sync with the
// queries; TestCaptureNamesCoverQueries fails when a query gains a capture
// that is missing here.
//
// "none" is deliberately absent: @none means "deliberately unstyled", which
// is exactly what an unrecognized capture already produces.
var captureNames = []string{
	"attribute",
	"comment",
	"constant",
	"constant.builtin",
	"constructor",
	"embedded",
	"function",
	"function.builtin",
	"function.method",
	"keyword",
	"keyword.conditional",
	"keyword.directive",
	"number",
	"operator",
	"property",
	"punctuation.bracket",
	"punctuation.delimiter",
	"punctuation.special",
	"string",
	"string.escape",
	"string.special",
	"tag",
	"tag.delimiter",
	"type",
	"variable",
	"variable.builtin",
}

// CaptureNames returns the recognized captures, in Highlight-value order.
// Useful for generating a stylesheet that covers every class this package
// can emit.
func CaptureNames() []string { return append([]string(nil), captureNames...) }

// ClassName maps a capture name to the CSS class emitted for it:
// "punctuation.bracket" → "ts-punctuation-bracket".
func ClassName(capture string) string {
	return "ts-" + strings.ReplaceAll(capture, ".", "-")
}

// Highlighter holds the configured grammars. Build one with New and reuse it
// across many calls; it is not safe for concurrent use.
type Highlighter struct {
	inner   *highlight.Highlighter
	configs map[string]*highlight.Configuration
}

// newConfig builds a Configuration for one language.
func newConfig(langPtr unsafe.Pointer, name string, highlights, injections []byte) (*highlight.Configuration, error) {
	cfg, err := highlight.NewConfiguration(tree_sitter.NewLanguage(langPtr), name, highlights, injections, nil)
	if err != nil {
		return nil, fmt.Errorf("%s configuration: %w", name, err)
	}
	cfg.Configure(captureNames)
	return cfg, nil
}

// New builds a Highlighter for gsx, CSS and JavaScript. The gsx configuration
// carries the grammar's injection query, so CSS and JavaScript are also
// applied inside gsx <style>/<script> bodies and css`…`/js`…` literals.
func New() (*Highlighter, error) {
	gsxCfg, err := newConfig(tree_sitter_gsx.Language(), LangGSX, treesittergsx.Highlights, treesittergsx.Injections)
	if err != nil {
		return nil, err
	}
	cssCfg, err := newConfig(tree_sitter_css.Language(), LangCSS, CSSHighlights, nil)
	if err != nil {
		return nil, err
	}
	jsCfg, err := newConfig(tree_sitter_javascript.Language(), LangJS, JSHighlights, nil)
	if err != nil {
		return nil, err
	}
	return &Highlighter{
		inner:   highlight.New(),
		configs: map[string]*highlight.Configuration{LangGSX: gsxCfg, LangCSS: cssCfg, LangJS: jsCfg},
	}, nil
}

// Highlight renders source as HTML: <span class="ts-…"> around each captured
// token, with the source text HTML-escaped. It returns inner HTML only — the
// caller supplies its own <pre>/<code> wrapper.
//
// Errors report an unsupported language; a parse that produces ERROR nodes is
// not an error, since highlighting a partial snippet is a normal thing to do.
func (h *Highlighter) Highlight(lang string, source []byte) (string, error) {
	cfg, ok := h.configs[lang]
	if !ok {
		return "", fmt.Errorf("gsxhl: unsupported language %q (want one of %s, %s, %s)", lang, LangGSX, LangCSS, LangJS)
	}
	inject := func(name string) *highlight.Configuration { return h.configs[name] }

	// The event stream is rendered by hand rather than through the library's
	// HTMLRender: that renderer closes and reopens every open span at each
	// newline (for line-numbered output), which emits an empty span whenever
	// a capture's text starts with a newline — and gsx's bracket/delimiter
	// captures routinely do (the "\n\t<" before an element). Highlighting
	// here is inline and never wraps individual lines, so spans are allowed
	// to cross line breaks and the artifact disappears.
	var buf bytes.Buffer
	for event, err := range h.inner.Highlight(context.Background(), *cfg, source, inject) {
		if err != nil {
			return "", fmt.Errorf("gsxhl: highlight %s: %w", lang, err)
		}
		switch e := event.(type) {
		case highlight.EventCaptureStart:
			buf.WriteString("<span")
			if i := int(e.Highlight); e.Highlight != highlight.DefaultHighlight && i >= 0 && i < len(captureNames) {
				buf.WriteString(` class="`)
				buf.WriteString(ClassName(captureNames[i]))
				buf.WriteByte('"')
			}
			buf.WriteByte('>')
		case highlight.EventCaptureEnd:
			buf.WriteString("</span>")
		case highlight.EventSource:
			writeEscaped(&buf, source[e.StartByte:e.EndByte])
		}
	}
	return buf.String(), nil
}

// writeEscaped writes src HTML-escaped for element content, dropping carriage
// returns and invalid UTF-8. Newlines pass through verbatim so <pre> keeps
// the source's own line structure.
func writeEscaped(buf *bytes.Buffer, src []byte) {
	for len(src) > 0 {
		c, size := utf8.DecodeRune(src)
		src = src[size:]
		if (c == utf8.RuneError && size == 1) || c == '\r' {
			continue
		}
		switch c {
		case '&':
			buf.WriteString("&amp;")
		case '\'':
			buf.WriteString("&#39;")
		case '<':
			buf.WriteString("&lt;")
		case '>':
			buf.WriteString("&gt;")
		case '"':
			buf.WriteString("&#34;")
		default:
			buf.WriteRune(c)
		}
	}
}
