package prusalink

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"3dprint-tray/internal/config"
)

func doDigest(ctx context.Context, client *http.Client, method, rawURL, username, password string, body []byte, headers map[string]string) (string, int, error) {
	resp, err := send(ctx, client, method, rawURL, body, headers, "")
	if err != nil {
		return "", 0, err
	}
	if resp.StatusCode != http.StatusUnauthorized {
		defer resp.Body.Close()
		payload, err := readLimited(resp.Body)
		return payload, resp.StatusCode, err
	}
	challenge, ok := parseDigestChallenge(digestChallengeHeaders(resp))
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if !ok {
		return "", http.StatusUnauthorized, nil
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", 0, err
	}
	auth, err := authorizationHeader(username, password, method, u.RequestURI(), challenge)
	if err != nil {
		return "", 0, err
	}
	resp, err = send(ctx, client, method, rawURL, body, headers, auth)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	payload, err := readLimited(resp.Body)
	return payload, resp.StatusCode, err
}

func send(ctx context.Context, client *http.Client, method, rawURL string, body []byte, headers map[string]string, auth string) (*http.Response, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, rawURL, r)
	if err != nil {
		return nil, err
	}
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	return client.Do(req)
}

func readLimited(r io.Reader) (string, error) {
	buf, err := io.ReadAll(io.LimitReader(r, 4096))
	return string(buf), err
}

func putFile(ctx context.Context, client *http.Client, fileURL string, cfg config.Config, gcode []byte) (string, int, error) {
	headers := map[string]string{
		"Accept":             "application/json",
		"Content-Type":       "text/x.gcode",
		"Overwrite":          "?1",
		"Print-After-Upload": "?1",
	}
	return doDigest(ctx, client, http.MethodPut, fileURL, cfg.Username, cfg.Password, gcode, headers)
}

func storageHint(client *http.Client, base string, cfg config.Config) string {
	body, code, err := doDigest(context.Background(), client, http.MethodGet, base+"/api/v1/storage", cfg.Username, cfg.Password, nil, nil)
	if err != nil || code != http.StatusOK {
		return ""
	}
	var parsed struct {
		StorageList []struct {
			Path string `json:"path"`
		} `json:"storage_list"`
	}
	if json.Unmarshal([]byte(body), &parsed) != nil || len(parsed.StorageList) == 0 {
		return ""
	}
	var names []string
	for _, s := range parsed.StorageList {
		p := strings.Trim(s.Path, "/")
		if p == "" {
			continue
		}
		names = append(names, p)
	}
	if len(names) == 0 {
		return ""
	}
	return " Tilgjengelig lagring: " + strings.Join(names, ", ") + ". Sett storage i settings.ini til en av disse."
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
