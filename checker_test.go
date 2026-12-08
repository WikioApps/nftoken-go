package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFileCheckCommands(t *testing.T) {
	const origin = "https://bot.example.invalid"
	const privateName = "private-example"
	tests := []struct {
		name     string
		fields   string
		locked   bool
		origin   string
		wantText string
		wantLink bool
	}{
		{"upload command", `"text":"/upload"`, false, origin, "on your device", true},
		{"start menu", `"text":"/start"`, false, origin, "/upload", true},
		{"member gate", `"text":"/upload"`, true, origin, "Members only", false},
		{"unconfigured origin", `"text":"/upload"`, false, "", "PUBLIC_URL", false},
		{"one attachment", `"document":{"file_name":"private-example.TXT","file_id":"opaque-id"}`, false, origin, "select the file again", true},
		{"archive", `"document":{"file_name":"private-example.zip"}`, false, origin, "uncompressed", true},
		{"album", `"document":{"file_name":"private-example.txt"},"media_group_id":"17"`, false, origin, "one file at a time", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b := bot{admin: 1, secret: "test", publicURL: tc.origin, state: state{Locked: tc.locked}}
			update := `{"message":{"chat":{"id":2,"type":"private"},"from":{"id":2},` + tc.fields + `}}`
			r := httptest.NewRequest("POST", "/telegram", strings.NewReader(update))
			r.Header.Set("X-Telegram-Bot-Api-Secret-Token", b.secret)
			w := httptest.NewRecorder()
			b.webhook(w, r)
			var reply struct {
				Text   string
				Markup struct {
					Rows [][]button `json:"inline_keyboard"`
				} `json:"reply_markup"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusOK || !strings.Contains(reply.Text, tc.wantText) {
				t.Fatalf("unexpected response: %s", w.Body.String())
			}
			if strings.Contains(w.Body.String(), privateName) || strings.Contains(w.Body.String(), "opaque-id") {
				t.Fatal("echoed attachment metadata")
			}
			hasLink := false
			for _, row := range reply.Markup.Rows {
				for _, btn := range row {
					if btn.URL == origin+"/check/" {
						hasLink = true
					}
				}
			}
			if hasLink != tc.wantLink {
				t.Fatalf("checker link present: %t", hasLink)
			}
		})
	}
}

func TestCheckerServesOnlyStaticContent(t *testing.T) {
	mux := http.NewServeMux()
	mountChecker(mux)
	for _, path := range []string{"/check/", "/check/checker.mjs", "/check/format.mjs", "/check/checker.css"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Fatalf("GET %s returned %d", path, w.Code)
		}
		if !strings.Contains(w.Header().Get("Content-Security-Policy"), "connect-src 'none'") {
			t.Fatal("missing network restriction")
		}
		if strings.HasSuffix(path, ".mjs") && !strings.Contains(w.Header().Get("Content-Type"), "javascript") {
			t.Fatal("incorrect module content type")
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/check/", strings.NewReader("sample")))
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("file POST returned %d", w.Code)
	}
}

func TestCheckerOriginInExternalRegistrationMode(t *testing.T) {
	origin, err := publicOrigin("https://bot.example.invalid/")
	if err != nil || origin != "https://bot.example.invalid" {
		t.Fatal("unexpected origin", origin, err)
	}
	if err := configureWebhook("", origin, ""); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"http://bot.example.invalid", "https://user@bot.example.invalid", "https://bot.example.invalid/path", "https://bot.example.invalid?query"} {
		if _, err := publicOrigin(bad); err == nil {
			t.Fatalf("accepted invalid origin %q", bad)
		}
	}
}
