package routertest_test

import (
	"fmt"
	"net/http"
	"testing"

	router "github.com/faustbrian/go-router/v2"
	"github.com/faustbrian/go-router/v2/routertest"
)

// TestExampleClient shows a handler test that checks status, a JSON field and
// a header in one chain.
func TestExampleClient(t *testing.T) {
	builder := router.New()
	if err := builder.Register(router.Get("/users/{id}", http.HandlerFunc(
		func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(writer, `{"user":{"id":%s}}`, request.PathValue("id"))
		},
	))); err != nil {
		t.Fatal(err)
	}
	client := routertest.NewClient(t, routertest.MustCompile(t, builder))
	client.Get("/users/7").
		AssertStatus(http.StatusOK).
		AssertJSON("user.id", 7).
		AssertHeader("Content-Type", "application/json")
}
