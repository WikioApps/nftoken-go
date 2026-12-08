package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
)

func (b *bot) webhook(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Telegram-Bot-Api-Secret-Token")), []byte(b.secret)) != 1 {
		http.Error(w, "forbidden", 403)
		return
	}
	var u struct{ Message *message }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&u); err != nil {
		http.Error(w, "invalid update", 400)
		return
	}
	if u.Message == nil || u.Message.Chat.Type != "private" {
		w.WriteHeader(204)
		return
	}
	text, buttons := b.reply(*u.Message)
	resp := map[string]any{"method": "sendMessage", "chat_id": u.Message.Chat.ID, "text": text, "parse_mode": "Markdown"}
	if len(buttons) > 0 {
		rows := make([][]button, 0, len(buttons))
		for _, v := range buttons {
			rows = append(rows, []button{v})
		}
		resp["reply_markup"] = map[string]any{"inline_keyboard": rows}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
