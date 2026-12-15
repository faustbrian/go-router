# Security

[Documentation index](README.md)

## Threat model

The router treats route definitions, request targets, authorities, wildcard
values, URL-generation inputs, and metadata as hostile until validated. It
defends against path confusion, encoded-slash structural injection, traversal,
open redirects, authority injection, wildcard ambiguity, method confusion,
route shadowing, metadata disclosure, and resource exhaustion.

Independently owned or plugin-provided routes cannot remove inherited
middleware by naming it. Router and group middleware is non-excludable by
default; the middleware owner must explicitly set
`ExclusionPolicy: MiddlewareExclusionAllowed` for a layer that routes may
remove. Authentication, authorization, tenancy, audit, and other security
boundaries should keep the zero-value `MiddlewareExclusionDenied` policy.

It does not authenticate callers, authorize actions, terminate TLS, interpret
forwarding headers, recover application panics, limit bodies, or apply security
headers. Those concerns belong to explicit middleware and server policy.

`Mount` defaults to the common DELETE, GET, HEAD, OPTIONS, PATCH, POST, and PUT
methods. TRACE is accepted only when a caller explicitly includes it in
`MountOptions.Methods`, so mounting an independently owned handler does not
silently expand it onto TRACE.

## Paths and escaping

Patterns use the Go 1.26 `ServeMux` grammar. Prefix composition rejects dot
segments, encoded separators, and wildcard syntax. URL generation escapes each
segment independently. Remainders use explicit segment lists, so neither `/`
nor `..` can become an unintended structural path component.

Redirect rejection examines `URL.EscapedPath`, matching `ServeMux`'s structural
view. A percent-encoded slash or dot sequence captured by one wildcard is not
reinterpreted as a separator or traversal instruction.

## Hosts and proxies

Route authorities are validated at compile time. Request matching uses Go's
authority parsing, including bounded ASCII input, numeric port validation, and
port removal for host patterns. Malformed brackets, user information, control
characters, path separators, and non-ASCII authorities are rejected before
matching. Absolute URLs require a caller-provided trusted base; forwarding
headers are never consulted. Applications behind proxies must validate their
proxy boundary before choosing that base.

Unicode host names are not normalized implicitly. Supply an ASCII IDNA form
chosen by application policy. This avoids silent normalization and look-alike
policy changes in the routing core.

## Disclosure and bounds

Default errors expose no patterns, names, metadata, handlers, or parameter
values. Error diagnostics contain bounded source labels and pattern summaries
only. Diagnostics normalize invalid UTF-8, replace control characters, remain
single-line, and cannot split a UTF-8 encoding at a byte limit. Input is
truncated before normalization and sanitization, so diagnostic work is bounded
by output size. The router never logs. Introspection excludes handler pointers
and function names, but route names, patterns, middleware identifiers,
metadata, documentation, operation names, and source labels are intentionally
visible through `Routes` and `MatchedRoute`. Do not store credentials, tokens,
personal data, or other secrets in those fields. All caller-controlled
collections and output sizes are bounded.

Dispatch rejects oversized method tokens before token scanning and oversized
raw or escaped request targets before route matching. Middleware identifiers,
exclusions, group names, mount prefixes, schemes, and generation route names
are length-checked before parsing, normalization, or map lookup.

`WithLimits` is trusted startup configuration, not a request-derived input.
Every custom value must be positive, but the package does not impose a second
hard ceiling on caller-selected budgets. Raise defaults only from measured
route-table and request requirements; unbounded or attacker-controlled custom
limits can weaken the router's denial-of-service protections.

The production package starts no goroutines and never registers handlers on
the process-global `http.DefaultServeMux`. The blocking safety gate rejects
both mechanisms, along with unsafe, cgo, linkname, initialization hooks, and
reflection-driven discovery.

Report vulnerabilities according to [SECURITY.md](../SECURITY.md).

## Signed URLs

`signedurl` signatures cover the HTTP method (HEAD counts as GET), the
escaped path and every query parameter, including `expires`. They do not
cover the scheme, host, fragment, headers or body: a link valid on one host
verifies on another that shares the key, so use distinct keys per host or
deployment when that matters. Handlers behind a signed URL must read signed
values from `r.URL.Query()`, not `r.FormValue`, which also reads the
unsigned request body.

`Middleware` verifies the path it sees. Run it before any path rewriting:
attach it to a route, a group or `MountOptions.Middleware`, not inside a
`StripPrefix` mount, where every mount strips to the same path and a link for
one mount would verify on another. Otherwise give each mount its own key. Keys must hold at least 32 bytes and
come from the application's secret store; the package reads no environment
or configuration. Verification tries every configured key with constant-time
comparison and checks expiry only after the signature, so an altered expiry
is reported as an invalid signature. Expiry has one-second resolution, and
the caller-supplied clock is trusted. A signed link is a bearer capability:
anyone holding it can use it until it expires, and nothing records use, so
single-use links need their own server-side state. Key that state on the
decoded signature bytes, or on the path plus the canonical query, never on
the URL string, which has several valid spellings.
