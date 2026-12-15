package signedurl_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/faustbrian/go-router/v2/signedurl"
)

// FuzzVerify feeds arbitrary methods and request targets to Verify and checks
// that only the three documented outcomes occur, and that signing any
// parseable target yields a URL that verifies for that method only.
func FuzzVerify(f *testing.F) {
	key := bytes.Repeat([]byte{7}, signedurl.MinimumKeyBytes)
	now := time.Unix(1_800_000_000, 0)
	for _, seed := range []string{
		"/a", "/a?b=1", "/a?expires=1&signature=x", "/%2F?x=%zz", "/a?b=1&b=2&expires=1800000001",
	} {
		f.Add(http.MethodGet, seed)
	}
	f.Add(http.MethodDelete, "/a?b=1")
	f.Fuzz(func(t *testing.T, method, target string) {
		parsed, err := url.ParseRequestURI(target)
		if err != nil {
			return
		}
		request := &http.Request{Method: method, URL: parsed}
		err = signedurl.Verify(request, [][]byte{key}, now)
		if err != nil && !errors.Is(err, signedurl.ErrInvalidSignature) && !errors.Is(err, signedurl.ErrExpired) {
			t.Fatalf("Verify(%q) returned undocumented error %v", target, err)
		}
		signed, err := signedurl.Sign(method, parsed, key, now.Add(time.Minute))
		if err != nil {
			return
		}
		reparsed, err := url.ParseRequestURI(signed.String())
		if err != nil {
			t.Fatalf("signed URL %q does not parse: %v", signed, err)
		}
		if err := signedurl.Verify(&http.Request{Method: method, URL: reparsed}, [][]byte{key}, now); err != nil {
			t.Fatalf("Verify(Sign(%q, %q) = %q) error = %v", method, target, signed, err)
		}
		other := http.MethodPost
		if method == http.MethodPost {
			other = http.MethodPut
		}
		if err := signedurl.Verify(&http.Request{Method: other, URL: reparsed}, [][]byte{key}, now); !errors.Is(err, signedurl.ErrInvalidSignature) {
			t.Fatalf("%s link verified for %s: %v", method, other, err)
		}
	})
}
