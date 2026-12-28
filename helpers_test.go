package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestMarkdownTextEmphasis(t *testing.T) {
	got := string(markdownText("**bold** and *italic*"))
	if !strings.Contains(got, "<strong>bold</strong>") {
		t.Fatalf("missing strong: %q", got)
	}
	if !strings.Contains(got, "<em>italic</em>") {
		t.Fatalf("missing emphasis: %q", got)
	}
}

func TestMarkdownTextTable(t *testing.T) {
	got := string(markdownText("| A | B |\n| --- | --- |\n| 1 | 2 |\n"))
	if !strings.Contains(got, "<table>") {
		t.Fatalf("missing table: %q", got)
	}
	if !strings.Contains(got, "<td>1</td>") {
		t.Fatalf("missing cell: %q", got)
	}
}

func TestMarkdownTextDropsRawHTML(t *testing.T) {
	got := string(markdownText("<script>alert(1)</script>"))
	if strings.Contains(got, "<script>") {
		t.Fatalf("raw HTML was not escaped: %q", got)
	}
}

func TestMarkdownTextEmpty(t *testing.T) {
	if got := string(markdownText("")); got != "" {
		t.Fatalf("expected empty output, got %q", got)
	}
}

func TestFormatTime(t *testing.T) {
	if got := formatTime("2026-01-01T00:00:00Z"); got != `<time datetime="2026-01-01T00:00:00Z" title="2026-01-01T00:00:00Z">Jan 1, 2026 00:00 UTC</time>` {
		t.Fatalf("formatTime() = %q", got)
	}
	if got := formatTime("not a time"); got != "not a time" {
		t.Fatalf("formatTime(unparseable) = %q, want unchanged", got)
	}
	if got := formatTime("<b>"); got != "&lt;b&gt;" {
		t.Fatalf("formatTime(unsafe) = %q, want escaped", got)
	}
	if got := formatTime(""); got != "" {
		t.Fatalf("formatTime(empty) = %q, want empty", got)
	}
}

func TestURLMsgEscapesQueryValues(t *testing.T) {
	raw := "Couldn't add A+B & C #1?"
	escaped := urlMsg(raw)
	if strings.ContainsAny(escaped, " #&?") || strings.Contains(escaped, "++") {
		t.Fatalf("urlMsg(%q) = %q, still contains unsafe query characters", raw, escaped)
	}
	got, err := url.QueryUnescape(escaped)
	if err != nil {
		t.Fatalf("url.QueryUnescape(%q): %v", escaped, err)
	}
	if got != raw {
		t.Fatalf("round trip = %q, want %q", got, raw)
	}
}
