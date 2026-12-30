package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

type sender func(text, subject string) error

var senders = map[string]sender{
	"telegram": sendTelegram,
	"email":    sendEmail,
	"whatsapp": sendWhatsApp,
}

// channelOrder is the display order in the UI.
var channelOrder = []string{"telegram", "email", "whatsapp"}

// requiredEnv is the variable whose presence enables each channel.
var requiredEnv = map[string]string{
	"telegram": "REMI_TELEGRAM_BOT_TOKEN",
	"email":    "REMI_SMTP_HOST",
	"whatsapp": "REMI_CALLMEBOT_APIKEY",
}

// ConfiguredChannels returns the channels that have credentials in the environment.
func ConfiguredChannels() []string {
	var out []string
	for _, ch := range channelOrder {
		if os.Getenv(requiredEnv[ch]) != "" {
			out = append(out, ch)
		}
	}
	return out
}

// redact drops the URL from transport errors: Telegram carries the bot token in
// the path and CallMeBot the API key in the query, and these errors end up in
// logs, the database and the UI.
func redact(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s: %w", ue.Op, ue.Err)
	}
	return err
}

func checkResponse(resp *http.Response, err error) error {
	if err != nil {
		return redact(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func sendTelegram(text, _ string) error {
	endpoint := "https://api.telegram.org/bot" + os.Getenv("REMI_TELEGRAM_BOT_TOKEN") + "/sendMessage"
	form := url.Values{"chat_id": {os.Getenv("REMI_TELEGRAM_CHAT_ID")}, "text": {text}}
	// In a group with topics, post into Remi's topic instead of "General".
	if thread := os.Getenv("REMI_TELEGRAM_THREAD_ID"); thread != "" {
		form.Set("message_thread_id", thread)
	}
	return checkResponse(httpClient.PostForm(endpoint, form))
}

func sendWhatsApp(text, _ string) error {
	q := url.Values{"phone": {os.Getenv("REMI_CALLMEBOT_PHONE")}, "apikey": {os.Getenv("REMI_CALLMEBOT_APIKEY")}, "text": {text}}
	return checkResponse(httpClient.Get("https://api.callmebot.com/whatsapp.php?" + q.Encode()))
}

// fromAddress splits REMI_SMTP_FROM into the From header, which carries a display
// name ("Remi" unless one is given, as in "Name <addr>"), and the bare address
// the SMTP envelope needs.
func fromAddress(raw string) (header, address string, err error) {
	a, err := mail.ParseAddress(raw)
	if err != nil {
		return "", "", errors.New("REMI_SMTP_FROM inválido")
	}
	if a.Name == "" {
		a.Name = "Remi"
	}
	return a.String(), a.Address, nil
}

func sendEmail(text, subject string) error {
	host, port := os.Getenv("REMI_SMTP_HOST"), env("REMI_SMTP_PORT", "587")
	user, to := os.Getenv("REMI_SMTP_USER"), os.Getenv("REMI_EMAIL_TO")
	header, from, err := fromAddress(env("REMI_SMTP_FROM", user))
	if err != nil {
		return err
	}
	msg := "From: " + header + "\r\nTo: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", subject) +
		"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + text
	auth := smtp.PlainAuth("", user, os.Getenv("REMI_SMTP_PASS"), host)
	addr := net.JoinHostPort(host, port)

	if port != "465" { // 587/25: SendMail upgrades with STARTTLS on its own
		return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	}
	// 465 is implicit TLS, which net/smtp doesn't dial by itself.
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Auth(auth); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// Dispatch sends the text through each channel and returns each one's result.
func Dispatch(channels []string, text string) map[string]string {
	results := map[string]string{}
	for _, ch := range channels {
		if err := senders[ch](text, "Remi"); err != nil {
			results[ch] = "error: " + err.Error()
			slog.Warn("send failed", "channel", ch, "err", err)
		} else {
			results[ch] = "ok"
		}
	}
	return results
}

// Send delivers a reminder's text through its configured channels, or through
// every configured channel when it didn't pick any.
func Send(r Reminder, text string) map[string]string {
	available := ConfiguredChannels()
	if len(r.Channels) == 0 {
		return Dispatch(available, text)
	}
	picked := slices.DeleteFunc(slices.Clone(r.Channels), func(c string) bool { return !slices.Contains(available, c) })
	return Dispatch(picked, text)
}

func SendTest() map[string]string {
	return Dispatch(ConfiguredChannels(), "🔔 Remi: si lees esto, el canal funciona.")
}

// Summary condenses results for storage: "ok" or the channels that failed.
func Summary(results map[string]string) string {
	if len(results) == 0 {
		return "sin canales"
	}
	var failed []string
	for ch, res := range results {
		if res != "ok" {
			failed = append(failed, ch)
		}
	}
	if len(failed) == 0 {
		return "ok"
	}
	slices.Sort(failed)
	return "falló: " + strings.Join(failed, ", ")
}
