package pushover

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const PriorityHigh = 1

var endpoint = "https://api.pushover.net/1/messages.json"

type Message struct {
	Title    string
	Message  string
	Priority int
	URL      string
	URLTitle string
}

type Error struct {
	Msg       string
	Permanent bool
}

func (e *Error) Error() string {
	return e.Msg
}

func Rejected(err error) bool {
	var pe *Error
	return errors.As(err, &pe) && pe.Permanent
}

func Send(ctx context.Context, client *http.Client, user, token string, msg Message) error {
	if client == nil {
		client = http.DefaultClient
	}
	form := url.Values{}
	form.Set("token", token)
	form.Set("user", user)
	form.Set("message", clip(msg.Message, 1024))
	if msg.Title != "" {
		form.Set("title", clip(msg.Title, 250))
	}
	if msg.URL != "" {
		form.Set("url", clip(msg.URL, 512))
	}
	if msg.URLTitle != "" {
		form.Set("url_title", clip(msg.URLTitle, 100))
	}
	if msg.Priority != 0 {
		form.Set("priority", strconv.Itoa(msg.Priority))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("får ikke kontakt med Pushover")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return fmt.Errorf("får ikke kontakt med Pushover")
	}
	var parsed struct {
		Status int      `json:"status"`
		Errors []string `json:"errors"`
	}
	_ = json.Unmarshal(body, &parsed)
	if resp.StatusCode == http.StatusOK && parsed.Status == 1 {
		return nil
	}
	text := strings.Join(parsed.Errors, "; ")
	if text == "" {
		text = fmt.Sprintf("Pushover svarte HTTP %d", resp.StatusCode)
	}
	permanent := resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized || parsed.Status == 0
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		permanent = false
	}
	return &Error{Msg: text, Permanent: permanent}
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 1 {
		return ""
	}
	return string(r[:n])
}
