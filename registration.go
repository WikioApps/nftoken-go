package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func publicOrigin(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	origin := strings.TrimRight(raw, "/")
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.New("PUBLIC_URL must be the public HTTPS origin of this service")
	}
	return u.Scheme + "://" + u.Host, nil
}

func configureWebhook(token, origin, secret string) error {
	if token == "" {
		return nil // External registration can still use PUBLIC_URL for checker links.
	}
	if origin == "" {
		return errors.New("set PUBLIC_URL to register the bot webhook")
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
