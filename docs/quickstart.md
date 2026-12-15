# Five-minute Quickstarts

[Documentation index](README.md)

## Route

Create a `Builder`, call `Register` with explicit methods, path, and an
`http.Handler`, then call `Compile`. Hand the returned `*Router` to
`http.Server` or `service`. Read wildcards with `request.PathValue`.

One-line routes use the method shorthands, which only fill `Methods`, `Path`
and `Handler`. `Named` and `With` return modified copies, and `RegisterAll`
registers several routes as one transaction. Invalid paths and nil handlers
are still rejected by registration, and conflicts by `Compile`.

```go
err := builder.RegisterAll(
    router.Get("/users/{id}", show).Named("users.show").With(audit),
    router.Delete("/users/{id}", remove).Named("users.delete"),
)
```

## Group

Call `Group` with `GroupOptions` and register routes in its callback. Host,
path, name, metadata, and middleware composition is transactional and flattened
into the compiled table. Nested callbacks execute outer middleware first.

```go
err := builder.Group(router.GroupOptions{
    PathPrefix: "/api/v1",
    NamePrefix: "api.v1.",
}, func(api *router.Builder) error {
    return api.Register(usersRoute)
})
```

## Middleware

Use `WithMiddleware` for router-wide layers and `Route.Middleware` for route
layers. A `NamedMiddleware` exposes a stable identifier in `Router.Routes`.
Request order is router, outer group, inner group, route; responses unwind in
reverse. `Route.ExcludeMiddleware` can explicitly remove named inherited
layers only when the layer owner sets
`ExclusionPolicy: router.MiddlewareExclusionAllowed`. Keep authentication and
authorization middleware at the default non-excludable policy.

## Mount

Call `Mount` with any `http.Handler`. `StripPrefix` clones the request and URL
before stripping, while retaining the original `RequestURI`. A nested compiled
router, JSON-RPC endpoint, webhook, health probe, metrics endpoint, or debug
endpoint remains an ordinary handler with caller-owned lifecycle.
Default mounts omit TRACE; include it in `MountOptions.Methods` only when the
mounted handler deliberately supports it.

## Named path and URL

Name a route and call `Path` with `Param` values. Use `Remainder` for a
`{path...}` wildcard. Absolute generation additionally uses a `BaseURL`
created by `NewBaseURL`; it never reads a request or forwarding header. Query
values use `url.Values`.

## Handler tests

`routertest.NewClient(t, handler)` sends in-memory requests and returns a
`Response` whose assertions chain. Each request uses `context.Background`;
the client keeps no cookies or context between requests.

```go
client := routertest.NewClient(t, compiled)
client.Get("/users/7").
    AssertStatus(http.StatusOK).
    AssertJSON("user.id", 7).
    AssertHeader("Content-Type", "application/json")
```

## Signed URLs

`signedurl.Sign` adds `expires` and an HMAC-SHA256 `signature` to a URL for
one HTTP method; `signedurl.Verify` checks a request against a list of keys
at an explicit time, and `signedurl.Middleware` answers 403 to anything it
rejects. Sign with the new key and keep the previous key in the list, in any
order, until its links expire. Attach the middleware outside any
`StripPrefix` mount, for example through `MountOptions.Middleware`.

```go
link, err := signedurl.Sign(http.MethodGet, &url.URL{Path: "/unsubscribe/42"}, current, now.Add(24*time.Hour))
verified, err := signedurl.Middleware([][]byte{current, previous}, time.Now)
```

All quickstarts are compiled and executed in `example_test.go` files.

Continue with [API Reference](api.md).
