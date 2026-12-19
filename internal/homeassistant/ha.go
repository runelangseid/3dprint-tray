package homeassistant

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func TurnOn(ctx context.Context, client *http.Client, baseURL, token, entity string) error {
	return call(ctx, client, baseURL, token, entity, "turn_on")
}

func TurnOff(ctx context.Context, client *http.Client, baseURL, token, entity string) error {
	return call(ctx, client, baseURL, token, entity, "turn_off")
}

func call(ctx context.Context, client *http.Client, baseURL, token, entity, service string) error {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	body, err := json.Marshal(map[string]string{"entity_id": entity})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(baseURL, "/")+"/api/services/homeassistant/"+service, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("får ikke kontakt med Home Assistant")
	}
	defer resp.Body.Close()
	payload, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("Home Assistant avviste nøkkelen")
	default:
		extra := strings.Join(strings.Fields(string(payload)), " ")
		if extra == "" {
			return fmt.Errorf("Home Assistant svarte HTTP %d", resp.StatusCode)
		}
		if len([]rune(extra)) > 80 {
			extra = string([]rune(extra)[:79]) + "…"
		}
		return fmt.Errorf("Home Assistant svarte HTTP %d. %s", resp.StatusCode, extra)
	}
}
