package routertest_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	router "github.com/faustbrian/go-router/v2"
	"github.com/faustbrian/go-router/v2/routertest"
)

func userRouter(t *testing.T) *router.Router {
	t.Helper()
	builder := router.New()
	if err := builder.RegisterAll(
		router.Get("/users/{id}", http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("Content-Type", "application/json")
			http.SetCookie(writer, &http.Cookie{Name: "seen", Value: "1"})
			http.SetCookie(writer, &http.Cookie{Name: "seen", Value: "2"})
			fmt.Fprintf(writer, `{"data":{"id":%s,"name":"Ada","tags":["admin","ops"],"score":1.50,"deleted":null}}`,
				request.PathValue("id"))
		})),
		router.Post("/echo", http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			body, _ := io.ReadAll(request.Body)
			cookie, _ := request.Cookie("session")
			writer.Header().Set("X-Content-Type", request.Header.Get("Content-Type"))
			writer.Header().Set("X-Trace", strings.Join(request.Header.Values("X-Trace"), ","))
			if cookie != nil {
				writer.Header().Set("X-Session", cookie.Value)
			}
			writer.WriteHeader(http.StatusCreated)
			_, _ = writer.Write(body)
		})),
		router.Delete("/users/{id}", http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusNoContent)
		})),
	); err != nil {
		t.Fatalf("register: %v", err)
	}
	return routertest.MustCompile(t, builder)
}

func TestClientChainsStatusJSONAndHeaderAssertions(t *testing.T) {
	t.Parallel()

	client := routertest.NewClient(t, userRouter(t))
	client.Get("/users/7").
		AssertStatus(http.StatusOK).
		AssertJSON("data.id", 7).
		AssertJSON("data.score", 1.5).
		AssertJSON("data.tags.1", "ops").
		AssertJSON("data.tags", []string{"admin", "ops"}).
		AssertJSON("data.deleted", nil).
		AssertJSONMissing("data.email").
		AssertJSONMissing("data.tags.2").
		AssertHeader("Content-Type", "application/json").
		AssertHeaderMissing("X-Trace").
		AssertCookie("seen", "2").
		AssertCookieMissing("session").
		AssertBodyContains(`"name":"Ada"`)
	client.Delete("/users/7").AssertStatus(http.StatusNoContent)
	client.Request(http.MethodPost, "/echo").
		WithHeader("X-Trace", "a").
		WithHeader("X-Trace", "b").
		WithCookie(&http.Cookie{Name: "session", Value: "s1"}).
		WithJSON(map[string]int{"n": 3}).
		Send().
		AssertStatus(http.StatusCreated).
		AssertHeader("X-Content-Type", "application/json").
		AssertHeader("X-Trace", "a,b").
		AssertHeader("X-Session", "s1").
		AssertJSON("n", 3)
	client.PostJSON("/echo", []int{1, 2}).AssertJSON("", []int{1, 2})
	client.Request(http.MethodPost, "/echo").WithBody("text/plain", []byte("plain")).Send().
		AssertHeader("X-Content-Type", "text/plain").AssertBodyContains("plain")
}

// failureRecorder lets Fatalf return so each assertion's report is observable.
type failureRecorder struct{ failures []string }

func (*failureRecorder) Helper() {}

func (recorder *failureRecorder) Fatalf(format string, arguments ...any) {
	recorder.failures = append(recorder.failures, fmt.Sprintf(format, arguments...))
}

func TestClientAssertionsReportMismatches(t *testing.T) {
	t.Parallel()

	compiled := userRouter(t)
	recorder := &failureRecorder{}
	routertest.NewClient(recorder, compiled).Get("/users/7").
		AssertStatus(http.StatusTeapot).
		AssertJSON("data.id", "7").
		AssertJSON("data.score", 1.25).
		AssertJSON("data.tags", []string{"admin"}).
		AssertJSON("data.name.first", "Ada").
		AssertJSON("data.tags.x", "admin").
		AssertJSONMissing("data.deleted").
		AssertHeader("Content-Type", "text/html").
		AssertHeader("X-Missing", "x").
		AssertHeaderMissing("Content-Type").
		AssertCookie("seen", "1").
		AssertCookie("absent", "1").
		AssertCookieMissing("seen").
		AssertBodyContains("Grace").
		AssertJSON("data.id", func() {})
	want := []string{
		"response status: got 200, want 418",
		`response JSON "data.id": got 7, want "7"`,
		`response JSON "data.score": got 1.50, want 1.25`,
		`response JSON "data.tags": got ["admin","ops"], want ["admin"]`,
		`response JSON "data.name.first": no value at "first": parent is not an object or array`,
		`response JSON "data.tags.x": no value at index "x" of 2 elements`,
		`response JSON "data.deleted": present, want it missing`,
		`response header "Content-Type": got "application/json", want "text/html"`,
		`response header "X-Missing": missing, want "x"`,
		`response header "Content-Type": got ["application/json"], want it missing`,
		`response cookie "seen": got "2", want "1"`,
		`response cookie "absent": missing, want "1"`,
		`response cookie "seen": got "2", want it missing`,
	}
	if len(recorder.failures) != len(want)+2 || !slices.Equal(recorder.failures[:len(want)], want) {
		t.Fatalf("failures =\n%s", strings.Join(recorder.failures, "\n"))
	}
	if !strings.HasPrefix(recorder.failures[len(want)], "response body ") ||
		!strings.HasPrefix(recorder.failures[len(want)+1], `response JSON "data.id": encode expected value:`) {
		t.Fatalf("tail failures = %q", recorder.failures[len(want):])
	}
}

func TestClientReportsUnsendableRequestsAndMalformedJSON(t *testing.T) {
	t.Parallel()

	text := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"a":1} trailing`))
	})
	recorder := &failureRecorder{}
	client := routertest.NewClient(recorder, text)
	client.Get("/").AssertJSON("a", 1).AssertJSONMissing("b")
	client.Request("bad method", "/").Send().AssertStatus(http.StatusOK).AssertHeader("A", "b")
	client.Request(http.MethodPost, "/").WithJSON(make(chan int)).Send()
	client.Request(http.MethodGet, "/").WithCookie(nil).Send()
	var typedNil http.HandlerFunc
	routertest.NewClient(recorder, typedNil).Get("/")
	routertest.NewClient(recorder, nil).Get("/").AssertCookie("a", "b").AssertJSON("a", 1)
	want := []string{
		`response JSON "a": decode body: trailing data after JSON value`,
		`response JSON "b": decode body: trailing data after JSON value`,
		`create request: net/http: invalid method "bad method"`,
		"no recorded response: the request was not sent",
		"no recorded response: the request was not sent",
		"send POST /: encode JSON body: json: unsupported type: chan int",
		"send GET /: nil cookie",
		"send GET /: nil handler",
		"send GET /: nil handler",
		"no recorded response: the request was not sent",
		"no recorded response: the request was not sent",
	}
	if !slices.Equal(recorder.failures, want) {
		t.Fatalf("failures =\n%s", strings.Join(recorder.failures, "\n"))
	}
}

func TestClientComparesNumbersExactly(t *testing.T) {
	t.Parallel()

	numbers := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"big":9007199254740993,"exp":1e3,"huge":1e999999999,"neg":-0.0}`))
	})
	recorder := &failureRecorder{}
	response := routertest.NewClient(recorder, numbers).Get("/")
	response.AssertJSON("exp", 1000).AssertJSON("neg", 0).AssertJSON("huge", json.Number("1e999999999"))
	response.AssertJSON("big", json.Number("9007199254740993"))
	if len(recorder.failures) != 0 {
		t.Fatalf("unexpected failures: %q", recorder.failures)
	}
	response.AssertJSON("big", 9007199254740992).AssertJSON("huge", json.Number("10e999999998"))
	if len(recorder.failures) != 2 {
		t.Fatalf("failures = %q, want both mismatches reported", recorder.failures)
	}
}

func TestClientHeaderAssertionsReadTheRecordedResponse(t *testing.T) {
	t.Parallel()

	late := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("X-Early", "sent")
		_, _ = writer.Write([]byte("body"))
		writer.Header().Set("X-Late", "never sent") // After Write: not on the wire.
	})
	routertest.NewClient(t, late).Get("/").
		AssertHeader("X-Early", "sent").
		AssertHeaderMissing("X-Late")
	recorder := &failureRecorder{}
	routertest.NewClient(recorder, late).Get("/").AssertHeader("X-Late", "never sent")
	want := []string{`response header "X-Late": missing, want "never sent"`}
	if !slices.Equal(recorder.failures, want) {
		t.Fatalf("failures = %q, want %q", recorder.failures, want)
	}
}

func TestClientRequestsAreBuiltLikeClientRequests(t *testing.T) {
	t.Parallel()

	echo := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Host", request.Host)
		writer.Header().Set("X-Request-URI", request.RequestURI)
	})
	client := routertest.NewClient(t, echo)
	client.Get("/a?b=1").AssertHeader("X-Host", "").AssertHeader("X-Request-URI", "")
	client.Get("http://example.test/a").AssertHeader("X-Host", "example.test")
}
