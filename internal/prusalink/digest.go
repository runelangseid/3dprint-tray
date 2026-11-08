package prusalink

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// digestResponse is HTTP Digest (RFC 2617), qop=auth, algorithm=MD5.
func digestResponse(username, password, realm, method, uri, nonce, nc, cnonce, qop string) string {
	ha1 := md5hex(username, realm, password)
	ha2 := md5hex(method, uri)
	if strings.Contains(qop, "auth") {
		return md5hex(ha1, nonce, nc, cnonce, "auth", ha2)
	}
	return md5hex(ha1, nonce, ha2)
}

func md5hex(parts ...string) string {
	h := md5.New()
	for i, p := range parts {
		if i > 0 {
			io.WriteString(h, ":")
		}
		io.WriteString(h, p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func parseDigestChallenge(headers []string) (map[string]string, bool) {
	for _, header := range headers {
		lower := strings.ToLower(header)
		idx := strings.Index(lower, "digest")
		if idx < 0 {
			continue
		}
		params := parseAuthParams(header[idx+len("digest"):])
		if params["realm"] != "" && params["nonce"] != "" {
			return params, true
		}
	}
	return nil, false
}

func parseAuthParams(s string) map[string]string {
	params := map[string]string{}
	rest := strings.TrimSpace(s)
	for rest != "" {
		rest = strings.TrimLeft(rest, " ,\t")
		if rest == "" {
			break
		}
		eq := strings.IndexByte(rest, '=')
		if eq < 0 {
			break
		}
		key := strings.ToLower(strings.TrimSpace(rest[:eq]))
		rest = strings.TrimSpace(rest[eq+1:])
		var val string
		if strings.HasPrefix(rest, "\"") {
			rest = rest[1:]
			end := 0
			for end < len(rest) {
				if rest[end] == '\\' && end+1 < len(rest) {
					end += 2
					continue
				}
				if rest[end] == '"' {
					break
				}
				end++
			}
			val = rest[:end]
			if end < len(rest) {
				rest = rest[end+1:]
			} else {
				rest = ""
			}
		} else {
			end := strings.IndexAny(rest, ", \t")
			if end < 0 {
				val = rest
				rest = ""
			} else {
				val = rest[:end]
				rest = rest[end:]
			}
		}
		params[key] = val
	}
	return params
}

func authorizationHeader(username, password, method, uri string, challenge map[string]string) (string, error) {
	cnonce, err := randomHex(8)
	if err != nil {
		return "", err
	}
	nc := "00000001"
	qop := challenge["qop"]
	response := digestResponse(username, password, challenge["realm"], method, uri, challenge["nonce"], nc, cnonce, qop)

	var b strings.Builder
	fmt.Fprintf(&b, `Digest username="%s", realm="%s", nonce="%s", uri="%s", algorithm=MD5, response="%s"`,
		escapeQuotes(username), escapeQuotes(challenge["realm"]), escapeQuotes(challenge["nonce"]), escapeQuotes(uri), response)
	if strings.Contains(qop, "auth") {
		fmt.Fprintf(&b, `, qop=auth, nc=%s, cnonce="%s"`, nc, cnonce)
	}
	if opaque := challenge["opaque"]; opaque != "" {
		fmt.Fprintf(&b, `, opaque="%s"`, escapeQuotes(opaque))
	}
	return b.String(), nil
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func escapeQuotes(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

func digestChallengeHeaders(resp *http.Response) []string {
	if resp == nil {
		return nil
	}
	return resp.Header.Values("WWW-Authenticate")
}
