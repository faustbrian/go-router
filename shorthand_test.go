package router_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	router "github.com/faustbrian/go-router/v2"
)

func TestShorthandsDeclareOneLineRoutes(t *testing.T) {
	t.Parallel()

	echo := func(label string) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			writer.Header().Set("X-Route", label+" "+request.PathValue("id"))
		})
	}
	tagged := func(name string) router.NamedMiddleware {
		return router.NamedMiddleware{Name: name, Middleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				writer.Header().Add("X-Layer", name)
				next.ServeHTTP(writer, request)
			})
		}}
	}
	builder := router.New()
	if err := builder.RegisterAll(
		router.Get("/users/{id}", echo("get")).Named("users.show").With(tagged("auth"), tagged("audit")),
		router.Post("/users/{id}", echo("post")),
		router.Put("/users/{id}", echo("put")),
		router.Patch("/users/{id}", echo("patch")),
		router.Delete("/users/{id}", echo("delete")),
	); err != nil {
		t.Fatalf("RegisterAll() error = %v", err)
	}
	compiled, err := builder.Compile()
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		response := httptest.NewRecorder()
		compiled.ServeHTTP(response, httptest.NewRequest(method, "/users/7", nil))
		want := map[string]string{http.MethodHead: "get"}[method]
		if want == "" {
			want = map[string]string{
				http.MethodGet: "get", http.MethodPost: "post", http.MethodPut: "put",
				http.MethodPatch: "patch", http.MethodDelete: "delete",
			}[method]
		}
		if got := response.Header().Get("X-Route"); got != want+" 7" {
			t.Errorf("%s /users/7 served %q, want %q", method, got, want+" 7")
		}
	}
	routes := compiled.Routes()
	index := slices.IndexFunc(routes, func(info router.RouteInfo) bool { return info.Name == "users.show" })
	if index < 0 || !slices.Equal(routes[index].Methods, []string{http.MethodGet}) ||
		!slices.Equal(routes[index].Middleware, []string{"auth", "audit"}) {
		t.Fatalf("route table = %#v", routes)
	}
	if generated, err := compiled.Path("users.show", router.Param("id", "9")); err != nil || generated != "/users/9" {
		t.Fatalf("Path() = %q, %v", generated, err)
	}
}

func TestShorthandModifiersReturnIndependentCopies(t *testing.T) {
	t.Parallel()

	first := router.NamedMiddleware{Name: "first", Middleware: func(next http.Handler) http.Handler { return next }}
	second := router.NamedMiddleware{Name: "second", Middleware: func(next http.Handler) http.Handler { return next }}
	base := router.Get("/a", http.NotFoundHandler()).With(first)
	base.Middleware = slices.Grow(base.Middleware, 4)
	left := base.With(second).Named("left")
	right := base.With(first).Named("right")
	if base.Name != "" || len(base.Middleware) != 1 {
		t.Fatalf("receiver changed: %#v", base)
	}
	if left.Middleware[1].Name != "second" || right.Middleware[1].Name != "first" {
		t.Fatalf("copies share middleware storage: left %v, right %v", left.Middleware, right.Middleware)
	}
	if !slices.Equal(left.Methods, []string{http.MethodGet}) || left.Path != "/a" || left.Name != "left" {
		t.Fatalf("left = %#v", left)
	}
	left.Methods[0] = http.MethodPost
	if base.Methods[0] != http.MethodGet {
		t.Fatal("Named shares the Methods slice with its receiver")
	}
}

func TestShorthandRoutesKeepRegistrationAndCompileValidation(t *testing.T) {
	t.Parallel()

	handler := http.NotFoundHandler()
	builder := router.New()
	if err := builder.Register(router.Get("users", handler)); !errors.Is(err, router.ErrInvalidRoute) {
		t.Fatalf("relative path error = %v, want ErrInvalidRoute", err)
	}
	if err := builder.Register(router.Post("/users", nil)); !errors.Is(err, router.ErrInvalidRoute) {
		t.Fatalf("nil handler error = %v, want ErrInvalidRoute", err)
	}
	if err := builder.RegisterAll(router.Get("/users", handler), router.Get("/users", handler)); err != nil {
		t.Fatalf("RegisterAll() error = %v; conflicts belong to Compile", err)
	}
	if _, err := builder.Compile(); !errors.Is(err, router.ErrConflict) {
		t.Fatalf("Compile() error = %v, want ErrConflict", err)
	}
}

func TestRegisterAllIsTransactional(t *testing.T) {
	t.Parallel()

	handler := http.NotFoundHandler()
	builder := router.New()
	if err := builder.Register(router.Get("/kept", handler)); err != nil {
		t.Fatal(err)
	}
	err := builder.RegisterAll(router.Get("/one", handler), router.Get("/two", handler), router.Get("bad", handler))
	if !errors.Is(err, router.ErrInvalidRoute) {
		t.Fatalf("RegisterAll() error = %v, want ErrInvalidRoute", err)
	}
	if pending := builder.PendingRoutes(); len(pending) != 1 || pending[0].Path != "/kept" {
		t.Fatalf("pending after rollback = %#v", pending)
	}
	if err = builder.RegisterAll(router.Get("/one", handler)); err != nil {
		t.Fatalf("RegisterAll() after rollback error = %v", err)
	}
	if err = builder.RegisterAll(); err != nil {
		t.Fatalf("empty RegisterAll() error = %v", err)
	}
	compiled, err := builder.Compile()
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}
	if routes := compiled.Routes(); len(routes) != 2 {
		t.Fatalf("routes = %#v", routes)
	}
	if err := builder.RegisterAll(router.Get("/late", handler)); !errors.Is(err, router.ErrCompileState) {
		t.Fatalf("RegisterAll() on compiled builder error = %v", err)
	}
	var nilBuilder *router.Builder
	if err := nilBuilder.RegisterAll(); !errors.Is(err, router.ErrCompileState) {
		t.Fatalf("nil builder error = %v", err)
	}
}
