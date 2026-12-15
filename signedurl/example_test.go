package signedurl_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"time"

	"github.com/faustbrian/go-router/v2/signedurl"
)

func ExampleSign() {
	current := bytes.Repeat([]byte("k"), signedurl.MinimumKeyBytes) // load from a secret store
	previous := bytes.Repeat([]byte("p"), signedurl.MinimumKeyBytes)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	link, err := signedurl.Sign(http.MethodGet, &url.URL{Path: "/unsubscribe/42"}, current, now.Add(24*time.Hour))
	if err != nil {
		panic(err)
	}
	request := httptest.NewRequest(http.MethodGet, link.String(), nil)
	fmt.Println(signedurl.Verify(request, [][]byte{current, previous}, now))
	fmt.Println(signedurl.Verify(request, [][]byte{current, previous}, now.Add(25*time.Hour)))
	// Output:
	// <nil>
	// signedurl: expired
}
