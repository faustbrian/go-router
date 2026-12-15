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

// FuzzVerify feeds arbitrary request targets to Verify and checks that only
// the three documented outcomes occur, and that signing any parseable target
// yields a URL that verifies.
func FuzzVerify(f *testing.F) {
	key := bytes.Repeat([]byte{7}, signedurl.MinimumKeyBytes)
	now := time.Unix(1_800_000_000, 0)
	for _, seed := range []string{
		"/a", "/a?b=1", "/a?expires=1&signature=x", "/%2F?x=%zz", "/a?b=1&b=2&expires=1800000001",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, target string) {
		parsed, err := url.ParseRequestURI(target)
		if err != nil {
			return
		}
		request := &http.Request{Method: http.MethodGet, URL: parsed}
		err = signedurl.Verify(request, [][]byte{key}, now)
		if err != nil && !errors.Is(err, signedurl.ErrInvalidSignature) && !errors.Is(err, signedurl.ErrExpired) {
			t.Fatalf("Verify(%q) returned undocumented error %v", target, err)
		}
		signed, err := signedurl.Sign(parsed, key, now.Add(time.Minute))
		if err != nil {
			return
		}
		reparsed, err := url.ParseRequestURI(signed.String())
		if err != nil {
			t.Fatalf("signed URL %q does not parse: %v", signed, err)
		}
		if err := signedurl.Verify(&http.Request{URL: reparsed}, [][]byte{key}, now); err != nil {
			t.Fatalf("Verify(Sign(%q) = %q) error = %v", target, signed, err)
		}
	})
}
