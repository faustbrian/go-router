// Package signedurl signs and verifies expiring URLs with HMAC-SHA256, for
// links such as email verification or unsubscribe that must work without a
// session. Keys, expiry and the verification clock are explicit arguments:
// the package reads no configuration, keeps no global key or clock, and
// starts no goroutines.
//
// A signature covers the escaped path and every query parameter, including
// the expiry; it does not cover the scheme, host or fragment. Verify accepts
// any of several keys so a new signing key can be introduced while links
// signed with the previous key stay valid until that key is removed.
package signedurl

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// ExpiresParameter is the query parameter holding the Unix expiry second.
	ExpiresParameter = "expires"
	// SignatureParameter is the query parameter holding the unpadded
	// base64url HMAC-SHA256 signature.
	SignatureParameter = "signature"
	// MinimumKeyBytes is the shortest accepted key, the HMAC-SHA256 output size.
	MinimumKeyBytes = sha256.Size
)

var (
	// ErrInvalidKey reports a missing or shorter than MinimumKeyBytes key.
	ErrInvalidKey = errors.New("signedurl: invalid key")
	// ErrInvalidURL reports a URL that cannot be signed: nil, opaque (such as
	// mailto:), with a relative path (such as "*" or "users"), with a zero
	// expiry, an unparsable query, or a query already using a reserved parameter.
	ErrInvalidURL = errors.New("signedurl: invalid URL")
	// ErrInvalidSignature reports a missing, malformed or non-matching
	// signature or expiry, which includes any tampering with the signed URL.
	ErrInvalidSignature = errors.New("signedurl: invalid signature")
	// ErrExpired reports a correctly signed URL whose expiry is not after now.
	ErrExpired = errors.New("signedurl: expired")
	// ErrNilClock reports a Middleware constructed without a clock.
	ErrNilClock = errors.New("signedurl: nil clock")
)

// encodedSignatureBytes is the base64url length of one HMAC-SHA256 output;
// other lengths are rejected before decoding.
var encodedSignatureBytes = base64.RawURLEncoding.EncodedLen(sha256.Size)

// Sign returns a copy of u with the expires and signature query parameters
// added; u is not modified. The query is re-encoded in url.Values order
// (sorted keys), expiry is truncated to whole Unix seconds, and the fragment
// is kept but unsigned. key must hold at least MinimumKeyBytes bytes.
func Sign(u *url.URL, key []byte, expires time.Time) (*url.URL, error) {
	if len(key) < MinimumKeyBytes {
		return nil, ErrInvalidKey
	}
	if u == nil || u.Opaque != "" || expires.IsZero() || (u.Path != "" && u.Path[0] != '/') {
		return nil, ErrInvalidURL
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || query.Has(ExpiresParameter) || query.Has(SignatureParameter) {
		return nil, ErrInvalidURL
	}
	query.Set(ExpiresParameter, strconv.FormatInt(expires.Unix(), 10))
	signed := *u
	if u.User != nil {
		user := *u.User
		signed.User = &user
	}
	signed.RawQuery = query.Encode()
	signed.ForceQuery = false
	query.Set(SignatureParameter, base64.RawURLEncoding.EncodeToString(
		mac(key, signed.EscapedPath(), signed.RawQuery),
	))
	signed.RawQuery = query.Encode()
	return &signed, nil
}

// Verify checks the signature and expiry of request's URL against keys at
// now. It returns nil when the signature matches any key and now is before
// the expiry, ErrExpired for a valid but expired link, ErrInvalidSignature for
// a missing, malformed or tampered one, and ErrInvalidKey when keys is empty
// or holds a short key. Every key is tried, so verification time does not
// reveal which key matched. Expiry is checked only after the signature, so an
// attacker cannot learn anything from an altered expiry.
func Verify(request *http.Request, keys [][]byte, now time.Time) error {
	if err := validateKeys(keys); err != nil {
		return err
	}
	if request == nil || request.URL == nil {
		return ErrInvalidSignature
	}
	query, err := url.ParseQuery(request.URL.RawQuery)
	if err != nil {
		return ErrInvalidSignature
	}
	signatures := query[SignatureParameter]
	expiries := query[ExpiresParameter]
	if len(signatures) != 1 || len(expiries) != 1 || len(signatures[0]) != encodedSignatureBytes {
		return ErrInvalidSignature
	}
	signature, err := base64.RawURLEncoding.DecodeString(signatures[0])
	if err != nil {
		return ErrInvalidSignature
	}
	query.Del(SignatureParameter)
	escapedPath, rawQuery := request.URL.EscapedPath(), query.Encode()
	matched := false
	for _, key := range keys {
		matched = hmac.Equal(signature, mac(key, escapedPath, rawQuery)) || matched
	}
	if !matched {
		return ErrInvalidSignature
	}
	expiry, err := strconv.ParseInt(expiries[0], 10, 64)
	if err != nil {
		return ErrInvalidSignature
	}
	if now.Unix() >= expiry {
		return ErrExpired
	}
	return nil
}

// Middleware returns router-compatible middleware that serves next only for
// requests that Verify accepts with keys at clock(). Rejected requests get
// 403 Forbidden with no body detail and never reach next. keys are copied at
// construction; a nil clock returns ErrNilClock, and clock is called once per
// request.
func Middleware(keys [][]byte, clock func() time.Time) (func(http.Handler) http.Handler, error) {
	if err := validateKeys(keys); err != nil {
		return nil, err
	}
	if clock == nil {
		return nil, ErrNilClock
	}
	owned := make([][]byte, len(keys))
	for index, key := range keys {
		owned[index] = append([]byte(nil), key...)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if Verify(request, owned, clock()) != nil {
				http.Error(writer, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			}
			next.ServeHTTP(writer, request)
		})
	}, nil
}

func validateKeys(keys [][]byte) error {
	if len(keys) == 0 {
		return ErrInvalidKey
	}
	for _, key := range keys {
		if len(key) < MinimumKeyBytes {
			return ErrInvalidKey
		}
	}
	return nil
}

// mac separates path and query with a byte that cannot appear in either
// escaped form, so moving characters between them changes the signature.
func mac(key []byte, escapedPath, rawQuery string) []byte {
	hash := hmac.New(sha256.New, key)
	hash.Write([]byte(escapedPath))
	hash.Write([]byte{0})
	hash.Write([]byte(rawQuery))
	return hash.Sum(nil)
}
