package signedurl_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/faustbrian/go-router/v2/signedurl"
)

var (
	oldKey = bytes.Repeat([]byte{1}, signedurl.MinimumKeyBytes)
	newKey = bytes.Repeat([]byte{2}, signedurl.MinimumKeyBytes)
	now    = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
)

func mustSign(t *testing.T, raw string, key []byte, expires time.Time) string {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signedurl.Sign(parsed, key, expires)
	if err != nil {
		t.Fatalf("Sign(%q) error = %v", raw, err)
	}
	if parsed.String() != raw {
		t.Fatalf("Sign modified its input: %q", parsed.String())
	}
	return signed.String()
}

func verify(target string, keys [][]byte, at time.Time) error {
	return signedurl.Verify(httptest.NewRequest(http.MethodGet, target, nil), keys, at)
}

func TestSignedURLVerifiesUntilExpiry(t *testing.T) {
	t.Parallel()

	signed := mustSign(t, "https://example.test/unsubscribe/42?list=news&b=2&b=1#top", newKey, now.Add(time.Hour))
	parsed, _ := url.Parse(signed)
	wantExpiry := strconv.FormatInt(now.Add(time.Hour).Unix(), 10)
	if parsed.Host != "example.test" || parsed.Fragment != "top" || parsed.Query().Get("expires") != wantExpiry {
		t.Fatalf("signed URL = %q", signed)
	}
	// Clients never send the fragment, so the server-side request lacks it.
	signed, _, _ = strings.Cut(signed, "#")
	keys := [][]byte{newKey}
	if err := verify(signed, keys, now); err != nil {
		t.Fatalf("Verify(fresh) error = %v", err)
	}
	if err := verify(signed, keys, now.Add(time.Hour-time.Second)); err != nil {
		t.Fatalf("Verify(last second) error = %v", err)
	}
	if err := verify(signed, keys, now.Add(time.Hour)); !errors.Is(err, signedurl.ErrExpired) {
		t.Fatalf("Verify(at expiry) error = %v, want ErrExpired", err)
	}
	query := parsed.Query()
	reordered := "/unsubscribe/42?signature=" + query.Get("signature") + "&list=news&expires=" +
		wantExpiry + "&b=2&b=1"
	if err := verify(reordered, keys, now); err != nil {
		t.Fatalf("Verify(reordered parameters) error = %v", err)
	}
	swapped := strings.Replace(reordered, "b=2&b=1", "b=1&b=2", 1)
	if err := verify(swapped, keys, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("Verify(reordered repeated values) error = %v, want ErrInvalidSignature", err)
	}
}

func TestTamperedSignedURLIsRejected(t *testing.T) {
	t.Parallel()

	signed := mustSign(t, "/verify/42?email=a%40example.test", newKey, now.Add(time.Hour))
	keys := [][]byte{newKey}
	query, _ := url.Parse(signed)
	signature := query.Query().Get("signature")
	expires := query.Query().Get("expires")
	flipped := []byte(signature)
	flipped[0] ^= 1
	cases := map[string]string{
		"path":              strings.Replace(signed, "/verify/42", "/verify/43", 1),
		"query value":       strings.Replace(signed, "a%40example", "b%40example", 1),
		"added parameter":   signed + "&admin=1",
		"removed parameter": strings.Replace(signed, "email=a%40example.test&", "", 1),
		"later expiry":      strings.Replace(signed, "expires="+expires, "expires=9999999999", 1),
		"no signature":      strings.Replace(signed, "&signature="+signature, "", 1),
		"no expiry":         strings.Replace(signed, "expires="+expires+"&", "", 1),
		"short signature":   strings.Replace(signed, signature, signature[1:], 1),
		"bad base64":        strings.Replace(signed, signature, strings.Repeat("*", len(signature)), 1),
		"flipped signature": strings.Replace(signed, signature, string(flipped), 1),
		"two signatures":    signed + "&signature=" + signature,
		"two expiries":      signed + "&expires=" + expires,
		"bad query":         signed + "&%zz",
		"path into query":   strings.Replace(signed, "/verify/42?", "/verify/?42&", 1),
	}
	for name, target := range cases {
		if err := verify(target, keys, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
			t.Errorf("%s: Verify(%q) error = %v, want ErrInvalidSignature", name, target, err)
		}
	}
	if err := verify(cases["later expiry"], keys, now.Add(2*time.Hour)); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("extended expired link error = %v, want ErrInvalidSignature", err)
	}
}

func TestKeyRotationKeepsOldLinksUntilTheKeyIsRemoved(t *testing.T) {
	t.Parallel()

	oldLink := mustSign(t, "/unsubscribe/7", oldKey, now.Add(time.Hour))
	newLink := mustSign(t, "/unsubscribe/7", newKey, now.Add(time.Hour))
	if oldLink == newLink {
		t.Fatal("different keys produced the same signature")
	}
	rotating := [][]byte{newKey, oldKey}
	for _, link := range []string{oldLink, newLink} {
		if err := verify(link, rotating, now); err != nil {
			t.Fatalf("Verify(%q) during rotation error = %v", link, err)
		}
	}
	if err := verify(oldLink, [][]byte{newKey}, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("old link after rotation error = %v, want ErrInvalidSignature", err)
	}
	if err := verify(newLink, [][]byte{oldKey}, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("new link with only the old key error = %v, want ErrInvalidSignature", err)
	}
}

func TestSignAndVerifyRejectInvalidInputs(t *testing.T) {
	t.Parallel()

	valid, _ := url.Parse("/a?x=1")
	short := make([]byte, signedurl.MinimumKeyBytes-1)
	if _, err := signedurl.Sign(valid, short, now); !errors.Is(err, signedurl.ErrInvalidKey) {
		t.Fatalf("short key error = %v", err)
	}
	for name, raw := range map[string]string{"expires": "/a?expires=1", "signature": "/a?signature=x", "bad query": "/a?%zz"} {
		parsed, _ := url.Parse(raw)
		if _, err := signedurl.Sign(parsed, newKey, now); !errors.Is(err, signedurl.ErrInvalidURL) {
			t.Errorf("%s: Sign error = %v, want ErrInvalidURL", name, err)
		}
	}
	if _, err := signedurl.Sign(&url.URL{Scheme: "mailto", Opaque: "a@example.test"}, newKey, now); !errors.Is(err, signedurl.ErrInvalidURL) {
		t.Fatalf("opaque URL error = %v", err)
	}
	for _, relative := range []string{"*", "users/7"} {
		if _, err := signedurl.Sign(&url.URL{Path: relative}, newKey, now); !errors.Is(err, signedurl.ErrInvalidURL) {
			t.Fatalf("relative path %q error = %v", relative, err)
		}
	}
	if _, err := signedurl.Sign(nil, newKey, now); !errors.Is(err, signedurl.ErrInvalidURL) {
		t.Fatalf("nil URL error = %v", err)
	}
	if _, err := signedurl.Sign(valid, newKey, time.Time{}); !errors.Is(err, signedurl.ErrInvalidURL) {
		t.Fatalf("zero expiry error = %v", err)
	}
	withUser, _ := url.Parse("https://user:pass@example.test/a")
	signed, err := signedurl.Sign(withUser, newKey, now)
	if err != nil || signed.User == withUser.User || signed.User.String() != "user:pass" {
		t.Fatalf("Sign shares userinfo: %v, %v", signed, err)
	}
	link := mustSign(t, "/a", newKey, now.Add(time.Minute))
	for name, keys := range map[string][][]byte{"none": nil, "short": {newKey, short}} {
		if err := verify(link, keys, now); !errors.Is(err, signedurl.ErrInvalidKey) {
			t.Errorf("%s keys error = %v, want ErrInvalidKey", name, err)
		}
	}
	if err := signedurl.Verify(nil, [][]byte{newKey}, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("nil request error = %v", err)
	}
	if err := signedurl.Verify(&http.Request{}, [][]byte{newKey}, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
		t.Fatalf("nil request URL error = %v", err)
	}
}

func TestMiddlewareServesOnlyVerifiedRequests(t *testing.T) {
	t.Parallel()

	keys := [][]byte{bytes.Clone(newKey)}
	clock := now
	middleware, err := signedurl.Middleware(keys, func() time.Time { return clock })
	if err != nil {
		t.Fatal(err)
	}
	keys[0][0] ^= 1 // Middleware owns a copy, so later caller changes do not matter.
	served := 0
	handler := middleware(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		served++
		writer.WriteHeader(http.StatusNoContent)
	}))
	link := mustSign(t, "/verify/1", newKey, now.Add(time.Minute))
	for _, step := range []struct {
		target string
		at     time.Time
		want   int
	}{
		{link, now, http.StatusNoContent},
		{link + "&x=1", now, http.StatusForbidden},
		{"/verify/1", now, http.StatusForbidden},
		{link, now.Add(time.Minute), http.StatusForbidden},
	} {
		clock = step.at
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, step.target, nil))
		if response.Code != step.want {
			t.Errorf("%s at %s: status %d, want %d", step.target, step.at, response.Code, step.want)
		}
	}
	if served != 1 {
		t.Fatalf("handler served %d requests, want 1", served)
	}
	if _, err := signedurl.Middleware(keys, nil); !errors.Is(err, signedurl.ErrNilClock) {
		t.Fatalf("nil clock error = %v", err)
	}
	if _, err := signedurl.Middleware(nil, time.Now); !errors.Is(err, signedurl.ErrInvalidKey) {
		t.Fatalf("no keys error = %v", err)
	}
}
