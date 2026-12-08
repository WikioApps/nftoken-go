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
	From struct{ ID int64 }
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
	if len(args) == 0 {
		return "Choose /start to open the device menu.", nil
	}
	cmd := strings.ToLower(strings.SplitN(args[0], "@", 2)[0])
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
	switch cmd {
	case "/tv":
		return "*Connect your TV*\nOpen Netflix on your TV and choose Sign In. Scan the QR code, or open the button below and enter the code shown on your TV.", []button{tv, help}
	case "/phone", "/link":
		return "*Sign in on your device*\nContinue to Netflix and sign in with your own account.", []button{phone, help}
	case "/start", "/help":
		text := "*Device sign-in*\nChoose where you want to watch. Enter your sign-in details directly on Netflix."
		if admin {
			text += "\n\n*Administration*\n/status · /approve · /revoke · /lock · /unlock"
		}
		return text, []button{tv, phone, help}
	default:
		return "Open /start to choose a device or /help for the command menu.", nil
	}
}
