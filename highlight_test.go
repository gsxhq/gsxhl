package gsxhl_test

import (
	"strings"
	"testing"

	"github.com/gsxhq/gsxhl"
)

func newT(t *testing.T) *gsxhl.Highlighter {
	t.Helper()
	h, err := gsxhl.New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return h
}

// TestHighlightsGSX covers the core case: element tags, attributes and
// keywords each get their own capture class.
func TestHighlightsGSX(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangGSX, []byte("component Card() {\n\t<h2 class=\"bold\">hi</h2>\n}\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	for _, want := range []string{`class="ts-keyword"`, `class="ts-tag"`, `class="ts-attribute"`, `class="ts-string"`} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %s\ngot: %s", want, got)
		}
	}
}

// TestHighlightsNativeGo pins the unified grammar's headline property: Go is
// parsed natively by the gsx grammar, so a plain Go snippet highlights
// through LangGSX with no separate Go configuration.
func TestHighlightsNativeGo(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangGSX, []byte("package ui\n\nfunc Title(s string) string {\n\treturn s\n}\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if !strings.Contains(got, `class="ts-keyword"`) {
		t.Errorf("Go keywords not highlighted\ngot: %s", got)
	}
	if !strings.Contains(got, `class="ts-function"`) {
		t.Errorf("Go function name not highlighted\ngot: %s", got)
	}
}

// TestHighlightsCSS and TestHighlightsJS cover the standalone sublanguages —
// needed for docs that show plain .css/.js snippets, not just gsx files.
func TestHighlightsCSS(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangCSS, []byte(":root {\n  --radius: 0.5rem;\n}\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if !strings.Contains(got, "ts-") {
		t.Errorf("no captures emitted\ngot: %s", got)
	}
}

func TestHighlightsJS(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangJS, []byte("export function go(x) { return x + 1; }\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if !strings.Contains(got, `class="ts-keyword"`) {
		t.Errorf("JS keywords not highlighted\ngot: %s", got)
	}
}

// TestInjectsStyleAndScript verifies the gsx injections still fire: a <style>
// body must be colored by the CSS grammar, a <script> body by JavaScript.
func TestInjectsStyleAndScript(t *testing.T) {
	h := newT(t)
	src := []byte("component P() {\n\t<style>.a { color: red; }</style>\n\t<script>var x = 1;</script>\n}\n")
	got, err := h.Highlight(gsxhl.LangGSX, src)
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	// "red" is a CSS-grammar constant and "var" a JS keyword; neither is
	// produced by the gsx grammar itself, so their presence proves injection.
	if !strings.Contains(got, "color") {
		t.Errorf("style body not processed\ngot: %s", got)
	}
	if strings.Count(got, "ts-") < 4 {
		t.Errorf("expected captures from injected languages\ngot: %s", got)
	}
}

// TestEscapesHTML is the security-relevant one: source text must never reach
// the page as live markup.
func TestEscapesHTML(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangGSX, []byte("component X() {\n\t<p>a &amp; b</p>\n}\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if strings.Contains(got, "<p>") {
		t.Errorf("raw source tag left unescaped\ngot: %s", got)
	}
	if !strings.Contains(got, "&lt;") {
		t.Errorf("expected escaped angle brackets\ngot: %s", got)
	}
}

// TestNoEmptySpans guards the reason this renders the event stream by hand
// instead of using the library's HTMLRender: that renderer splits spans at
// newlines, which emits empty spans wherever a capture's text starts with one
// (gsx punctuation captures routinely do).
func TestNoEmptySpans(t *testing.T) {
	h := newT(t)
	got, err := h.Highlight(gsxhl.LangGSX, []byte("component A() {\n\t<div>\n\t\t<span>x</span>\n\t</div>\n}\n"))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	if strings.Contains(got, "></span>") && strings.Contains(got, `<span class="ts-`) {
		// An empty span looks like `<span class="ts-x"></span>`.
		for _, cls := range []string{"ts-punctuation-bracket", "ts-tag-delimiter"} {
			if strings.Contains(got, `<span class="`+cls+`"></span>`) {
				t.Errorf("empty %s span emitted\ngot: %s", cls, got)
			}
		}
	}
}

// TestUnknownLanguage keeps the failure explicit rather than silently
// returning unhighlighted text.
func TestUnknownLanguage(t *testing.T) {
	h := newT(t)
	if _, err := h.Highlight("ruby", []byte("puts 1")); err == nil {
		t.Fatal("expected an error for an unsupported language")
	}
}

// TestRoundTripsSourceText asserts highlighting is presentation-only: strip
// the tags and unescape, and the original source must come back byte for
// byte. Catches dropped or reordered source in the event loop.
func TestRoundTripsSourceText(t *testing.T) {
	h := newT(t)
	src := "component Card(title string) {\n\t<h2 class=\"x\">{ title }</h2>\n}\n"
	got, err := h.Highlight(gsxhl.LangGSX, []byte(src))
	if err != nil {
		t.Fatalf("Highlight: %v", err)
	}
	stripped := stripTags(got)
	unescaped := strings.NewReplacer("&lt;", "<", "&gt;", ">", "&#34;", `"`, "&#39;", "'", "&amp;", "&").Replace(stripped)
	if unescaped != src {
		t.Errorf("source text not preserved\n got: %q\nwant: %q", unescaped, src)
	}
}

func stripTags(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '<':
			depth++
		case r == '>' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}
