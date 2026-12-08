package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeviceAccess(t *testing.T) {
	b := bot{admin: 1, path: filepath.Join(t.TempDir(), "state.json"), state: state{Locked: true}}
	var m message
	m.From.ID = 2
	m.Text = "/tv"
	if _, buttons := b.reply(m); len(buttons) != 0 {
		t.Fatal("locked menu exposed")
	}
	m.From.ID = 1
	m.Text = "/approve 2 7"
	b.reply(m)
	m.From.ID = 2
	m.Text = "/tv 12345678"
	text, buttons := b.reply(m)
	if len(buttons) == 0 || buttons[0] != tv || strings.Contains(text, "12345678") {
		t.Fatal("unexpected TV reply")
	}
}

func TestWebhook(t *testing.T) {
	b := bot{secret: "test-secret"}
	for _, auth := range []bool{false, true} {
		r := httptest.NewRequest("POST", "/telegram", strings.NewReader(`{"message":{"chat":{"id":19,"type":"private"},"from":{"id":19},"text":"/start"}}`))
		if auth {
			r.Header.Set("X-Telegram-Bot-Api-Secret-Token", b.secret)
		}
		w := httptest.NewRecorder()
		b.webhook(w, r)
		if auth && (w.Code != 200 || !strings.Contains(w.Body.String(), "inline_keyboard")) {
			t.Fatal("missing menu")
		}
		if !auth && w.Code != 403 {
			t.Fatal("missing authentication")
		}
	}
}
