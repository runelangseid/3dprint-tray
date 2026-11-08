package prusalink

import "testing"

func TestDigestRFC2617(t *testing.T) {
	got := digestResponse(
		"Mufasa",
		"Circle Of Life",
		"testrealm@host.com",
		"GET",
		"/dir/index.html",
		"dcd98b7102dd2f0e8b11d0f600bfb0c093",
		"00000001",
		"0a4f113b",
		"auth",
	)
	const want = "6629fae49393a05397450978507c4ef1"
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestParseDigestChallenge(t *testing.T) {
	params, ok := parseDigestChallenge([]string{
		`Digest realm="Printer API", nonce="abc", algorithm=MD5, qop="auth"`,
	})
	if !ok {
		t.Fatal("expected digest challenge")
	}
	if params["realm"] != "Printer API" || params["nonce"] != "abc" || params["qop"] != "auth" {
		t.Fatalf("params = %#v", params)
	}
}
