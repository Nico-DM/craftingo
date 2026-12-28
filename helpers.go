package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/Nico-DM/craftingo/internal/auth"
)

// markdownRenderer is safe for concurrent use. Goldmark does not emit raw HTML
// unless explicitly allowed, so catalog descriptions cannot inject markup.
var markdownRenderer = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
)

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// formatTime turns stored RFC3339 timestamps into a compact, readable UTC
// <time> element. The browser script localizes it to the viewer's timezone;
// clients without JavaScript still get the readable UTC fallback. Unparseable
// values are escaped and returned unchanged.
func formatTime(raw string) template.HTML {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return template.HTML(template.HTMLEscapeString(raw)) // #nosec G203 -- escaped above
	}
	iso := t.UTC().Format(time.RFC3339)
	label := t.UTC().Format("Jan 2, 2006 15:04 UTC")
	return template.HTML(`<time datetime="` + iso + `" title="` + iso + `">` + label + `</time>`) // #nosec G203 -- parsed timestamp
}

func expiresAt() string {
	return time.Now().UTC().Add(30 * 24 * time.Hour).Format(time.RFC3339)
}

func expiresTime() time.Time {
	return time.Now().Add(30 * 24 * time.Hour)
}

func newSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashPassword(p string) (string, error) { return auth.HashPassword(p) }
func checkPassword(h, p string) bool        { return auth.CheckPassword(h, p) }

func (cfg *apiConfig) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	if u, ok := currentUser(r); ok {
		data["User"] = u
		data["IsDM"] = u.Role == "dm"
		if n, err := cfg.pendingRequestCount(r.Context(), u); err == nil && n > 0 {
			data["PendingRequests"] = n
		}
	}
	if _, ok := data["Title"]; !ok {
		data["Title"] = "Craftingo"
	}
	if _, ok := data["Path"]; !ok {
		data["Path"] = r.URL.Path
	}
	var buf bytes.Buffer
	if err := cfg.templates.ExecuteTemplate(&buf, page, data); err != nil {
		log.Printf("render %s: %v", page, err)
		cfg.renderErrorPage(w, r, http.StatusInternalServerError, "Something went wrong while rendering this page.")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

// renderErrorPage writes a themed HTML error response with the normal site
// navigation, falling back to plain text only if the error template itself
// cannot be rendered.
func (cfg *apiConfig) renderErrorPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	if message == "" {
		message = http.StatusText(status)
	}
	title := http.StatusText(status)
	if title == "" {
		title = "Error"
	}
	data := map[string]any{
		"Title":       title,
		"Path":        r.URL.Path,
		"StatusCode":  status,
		"StatusTitle": title,
		"Message":     message,
	}
	if u, ok := currentUser(r); ok {
		data["User"] = u
		data["IsDM"] = u.Role == "dm"
		if n, err := cfg.pendingRequestCount(r.Context(), u); err == nil && n > 0 {
			data["PendingRequests"] = n
		}
	}
	var buf bytes.Buffer
	if err := cfg.templates.ExecuteTemplate(&buf, "error.html", data); err != nil {
		log.Printf("render error page: %v", err)
		http.Error(w, message, status)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func rarityClass(rarity string) string {
	switch strings.ToLower(rarity) {
	case "common":
		return "r-common"
	case "uncommon":
		return "r-uncommon"
	case "rare":
		return "r-rare"
	case "very rare":
		return "r-veryrare"
	case "legendary":
		return "r-legendary"
	case "varies":
		return "r-varies"
	default:
		return "r-none"
	}
}

func joinNonEmpty(parts ...any) string {
	var out []string
	for _, raw := range parts {
		var p string
		switch v := raw.(type) {
		case string:
			p = v
		case *string:
			if v != nil {
				p = *v
			}
		}
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

func hasPrefix(s, prefix string) bool { return strings.HasPrefix(s, prefix) }

// markdownText renders a catalog description as HTML. Goldmark leaves raw HTML
// out unless explicitly allowed, which is exactly what we want for dataset text.
func markdownText(s string) template.HTML {
	var buf bytes.Buffer
	if err := markdownRenderer.Convert([]byte(s), &buf); err != nil {
		return template.HTML(template.HTMLEscapeString(s)) // #nosec G203 -- escaped above
	}
	return template.HTML(buf.String()) // #nosec G203 -- goldmark escapes raw HTML
}

func urlMsg(s string) string {
	return url.QueryEscape(s)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
