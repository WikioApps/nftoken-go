package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Presence of both variables opts this bot into automatic webhook registration.
func configureWebhook(secret string) error {
	token := os.Getenv("BOT_TOKEN")
	origin := strings.TrimRight(os.Getenv("PUBLIC_URL"), "/")
	if token == "" && origin == "" {
		return nil
	}
	u, err := url.Parse(origin)
	if token == "" || err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("set BOT_TOKEN and PUBLIC_URL to register this webhook; PUBLIC_URL must be an HTTPS origin")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	form := url.Values{"url": {origin + "/telegram"}, "secret_token": {secret}, "allowed_updates": {`["message"]`}}
	resp, err := client.PostForm("https://api.telegram.org/bot"+token+"/setWebhook", form)
	if err != nil {
		return errors.New("could not reach Telegram during webhook registration")
	}
	defer resp.Body.Close()
	var result struct{ OK bool }
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || !result.OK || resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram rejected webhook registration (HTTP %d); check bot token, public URL and secret", resp.StatusCode)
	}
	return nil
}
