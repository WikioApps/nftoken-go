package main

import (
	"fmt"
	"strings"
	"time"
)

type message struct {
	Text string
	Chat struct {
		ID   int64
		Type string
	}
	From     struct{ ID int64 }
	Document *struct {
		FileName string `json:"file_name"`
	}
	MediaGroupID string `json:"media_group_id"`
}

type button struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

var tv = button{"📺 Connect my TV", "https://www.netflix.com/tv8"}
var phone = button{"📱 Sign in to Netflix", "https://www.netflix.com/login"}
var help = button{"Sign-in help", "https://help.netflix.com/"}

func (b *bot) reply(m message) (string, []button) {
	b.mu.Lock()
	defer b.mu.Unlock()
	args := strings.Fields(m.Text)
	var cmd string
	if len(args) > 0 {
		cmd = strings.ToLower(strings.SplitN(args[0], "@", 2)[0])
	}
	uid := m.From.ID
	admin := uid == b.admin
	now := time.Now().Unix()
	member := b.state.Approved[uid] > now
	allowed := admin || member || !b.state.Locked
	switch cmd {
	case "/status", "/approve", "/revoke", "/lock", "/unlock":
		return b.adminReply(cmd, args, admin, now)
	}
	if !allowed {
		return fmt.Sprintf("*Members only*\nSend your Telegram ID `%d` to the bot administrator to request access.", uid), nil
	}
	if m.Document != nil {
		switch {
		case m.MediaGroupID != "":
			return b.checkerReply("Choose one file at a time in the checker.")
		case !strings.HasSuffix(strings.ToLower(m.Document.FileName), ".txt"):
			return b.checkerReply("Choose a single uncompressed `.txt` export in the checker.")
		default:
			return b.checkerReply("Telegram received your attachment. To check it on your device, select the file again in the checker.")
		}
	}
	switch cmd {
	case "/upload":
		return b.checkerReply("Choose one `.txt` cookie export in the checker. It checks the file layout on your device and shows which lines need attention.")
	case "/tv":
		return "*Connect your TV*\nOpen Netflix on your TV and choose Sign In. Scan the QR code, or open the button below and enter the code shown on your TV.", []button{tv, help}
	case "/phone", "/link":
		return "*Sign in on your device*\nContinue to Netflix and sign in with your own account.", []button{phone, help}
	case "/start", "/help":
		text := "*Device tools*\nUse /upload to check one text export on your device, or choose where to sign in."
		buttons := []button{tv, phone, help}
		if b.publicURL != "" {
			buttons = append([]button{b.checkerButton()}, buttons...)
		}
		if admin {
			text += "\n\n*Administration*\n/status · /approve · /revoke · /lock · /unlock"
		}
		return text, buttons
	default:
		return "Open /start for device sign-in or /upload to check one file.", nil
	}
}
