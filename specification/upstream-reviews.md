# Upstream authority review history

This append-only record preserves reviewed changes to the authorities monitored
by [`monitoring.json`](monitoring.json). A monitoring digest changes only after
the corresponding upstream delta has been classified against the applicable
specification decisions.

## 2026-12-15: RFC 9112 errata

- **Authority:** `rfc9112-errata`
- **URL:** https://errata.rfc-editor.org/search/?rfc_number=9112&presentation=records
- **Previous SHA-256:**
  `a5ae806691a53451d26294166e69b73b87af747db0a1949416e52b0d22e9906e`
- **Reviewed SHA-256:**
  `9e665a9451aa01a6bded7b47c918d0e4952bc0988895b7e2c09671e651eec4d6`
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `ROUTER-DEC-004`
- **Disposition:** Behavior-neutral; no router decision changes.

[Errata ID 9284](https://errata.rfc-editor.org/eid9284/) was reported on
2026-11-05 against RFC 9112 Section 3.3 and rejected on 2026-11-13. It asked
that an invalid `Host` value never fall back to a configured default
authority. The router neither reconstructs target URIs nor applies a default
authority: `net/http` rejects an invalid `Host` before dispatch, and host
patterns match the request authority as received. The rejected report changes
no selected source, decision or executable evidence. Three consecutive
current responses were byte-identical.

## 2026-12-15: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/search/?rfc_number=9110&presentation=records
- **Previous SHA-256:**
  `cec32fd170146656d933f627b512f2e027ae5c3592f5ec7760c3627493b30505`
- **Reviewed SHA-256:**
  `bdd312bd1c1dc5b04ac86286bf6f1eca35fb70371c3900d8638fe98ba16c963f`
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `ROUTER-DEC-003` (Errata ID 9162); no router decision for
  Errata ID 9164
- **Disposition:** Behavior-neutral; no router decision changes.

The record set lists the same errata as the previous reviews. On 2026-11-13
[Errata ID 9162](https://errata.rfc-editor.org/eid9162/) and
[Errata ID 9164](https://errata.rfc-editor.org/eid9164/) moved from Reported
to Rejected. Both earlier reviews asked for reconsideration only if they
became Verified, so the `Allow` construction in `ROUTER-DEC-003` and the
treatment of the Appendix A ABNF stay as they are. Three consecutive current
responses were byte-identical.

## 2026-12-15: Go releases feed

- **Authority:** `go-releases`
- **URL:** https://go.dev/dl/?mode=json&include=all
- **Previous SHA-256:**
  `1ed915f72633d0a72eaa2f462740153db4fe347cb56f7d1e25ec44868568f13e`
- **Reviewed SHA-256:**
  `bdf57b5d37a9261f68956a8c2ff0cc9bef6473ac86a5c1bf37904b3dd342c941`
- **Retrieved and reviewed:** 2026-12-15
- **Applicability:** `ROUTER-DEC-001` and `ROUTER-DEC-005`
- **Disposition:** Behavior-neutral for the selected Go 1.26.6 contracts.

The feed added Go 1.26.9 through 1.26.12 and Go 1.27.2 through 1.27.5 after
the previous review. Three consecutive current responses were byte-identical.
The Go 1.26.6 entry still identifies `go1.26.6.src.tar.gz` with SHA-256
`a0721c54c688901448d77ad9b3ec7ea7c474730755ff891382e92ecb93ff2cb1`, matching
`manifest.tsv`, and the monitored `server.go`, `request.go` and `url.go` bytes
re-fetched from the immutable `go1.26.6` tag still match their recorded hashes.

`pattern.go`, `routing_tree.go` and `routing_index.go` are byte-identical from
Go 1.26.6 through 1.26.12 and 1.27.5, and `url.go` is unchanged within each
release line. The `server.go` changes from Go 1.26.8 to 1.26.12 and from Go
1.27.1 to 1.27.5 touch request-body limits, expect-continue handling and
CONNECT responses; Go 1.27.1 to 1.27.5 also applies the header limits to
`Trailer` header values ("[release-branch.go1.27] net/http: apply header
limits to Trailer headers too", commit `cbb0fb8`, 2026-10-08). None of them
touch `ServeMux` matching or redirects, and the `request.go` changes move
multipart media-type parsing to an internal parser. The router owns none of
those server, header-limit or body paths, so the selected source, decisions
and executable evidence remain unchanged.

## 2026-09-24: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/search/?rfc_number=9110&presentation=records
- **Previous SHA-256:**
  `1f6790054c0cdb2f2a70a94fa2b9c73b09a4ee0578a32b4a3006ed0ecfaac86d`
- **Reviewed SHA-256:**
  `cec32fd170146656d933f627b512f2e027ae5c3592f5ec7760c3627493b30505`
- **Retrieved and reviewed:** 2026-09-24
- **Applicability:** No router decision changes.
- **Disposition:** Behavior-neutral for the selected HTTP method, authority,
  routing, and response contracts.

[Errata ID 9164](https://errata.rfc-editor.org/eid9164/) was reported on
2026-09-07 against RFC 9110 Appendix A. It clarifies that the collected ABNF
normalizes equivalent notation beyond list-rule expansion. The report itself
says the transformations define the same language; its status is Reported,
not Verified. The router does not extract Appendix A into a parser or derive
its method, authority, routing, or response decisions from that rendering.
The pinned RFC 9110 source, selected decisions, and executable behavior remain
unchanged. Reconsider if the erratum becomes Verified or the router begins
using the collected ABNF as a machine-readable authority.

## 2026-09-06: Go releases feed

- **Authority:** `go-releases`
- **URL:** https://go.dev/dl/?mode=json&include=all
- **Previous SHA-256:**
  `638127a053a86576fc235aa196b26145c6f2fce8ce839ded767212a18d1c9415`
- **Reviewed SHA-256:**
  `1ed915f72633d0a72eaa2f462740153db4fe347cb56f7d1e25ec44868568f13e`
- **Retrieved and reviewed:** 2026-09-06
- **Applicability:** `ROUTER-DEC-001` and `ROUTER-DEC-005`
- **Disposition:** Behavior-neutral for the selected Go 1.26.6 contracts.

The current feed retains Go 1.27.1 and Go 1.26.8 as its newest stable patch
releases, matching the versions classified in the previous review. The prior
response body was not retained, so this review cannot attribute the byte-level
feed change to a specific archived download entry. Three consecutive current
responses were byte-identical.

The Go 1.26.6 feed entry still identifies `go1.26.6.src.tar.gz` with SHA-256
`a0721c54c688901448d77ad9b3ec7ea7c474730755ff891382e92ecb93ff2cb1`,
which matches the pinned source archive in `manifest.tsv`. The monitored
`server.go`, `request.go`, and `url.go` bytes were independently re-fetched
from the immutable `go1.26.6` tag and continue to match their recorded hashes.
The selected source, minimum supported Go version, decisions, and executable
evidence therefore remain unchanged.

## 2026-09-03: Go releases feed

- **Authority:** `go-releases`
- **URL:** https://go.dev/dl/?mode=json&include=all
- **Previous SHA-256:**
  `c0696d6e5708cce9644204513ee4ecb994f3fd748065c54b0890158c34631207`
- **Reviewed SHA-256:**
  `638127a053a86576fc235aa196b26145c6f2fce8ce839ded767212a18d1c9415`
- **Retrieved and reviewed:** 2026-09-03
- **Applicability:** `ROUTER-DEC-001` and `ROUTER-DEC-005` for the newer
  escaped-path redirect behavior; no current decision for the Go 1.26.7 h2c
  deadline fix
- **Disposition:** Behavior-neutral for the selected Go 1.26.6 contracts.

The feed added Go 1.26.8 at commit
`c293dd49cbe25e1fe8d97d94a5cb618e7b6d831e` and Go 1.27.1 at commit
`862c888e612ac346c7c4d99c9392bdfd265f33b0` after the previous review.
Comparing Go 1.26.6 with Go 1.26.8 shows that `request.go` and `url.go` are
byte-identical. The only `server.go` change clears connection deadlines when an
HTTP/1 connection upgrades to unencrypted HTTP/2; the router does not own
server connections, deadlines, or h2c lifecycle.

Go 1.27 changed escaped-path `ServeMux` redirect serialization, which directly
intersects `ROUTER-DEC-001` and `ROUTER-DEC-005`. That change was separately
reviewed and the router now preserves the selected Go 1.26.6 redirect wire
behavior on later toolchains through focused executable evidence. No other
candidate decision is affected by the reviewed release delta.

The monitored `server.go`, `request.go`, and `url.go` URLs and SHA-256 values
were independently verified against the immutable `go1.26.6` tag. The selected
source and minimum supported Go version remain unchanged. Reconsider these
decisions if the minimum supported Go version changes or a versioned
compatibility decision adopts newer redirect serialization.

## 2026-09-03: RFC 9110 errata

- **Authority:** `rfc9110-errata`
- **URL:** https://errata.rfc-editor.org/search/?rfc_number=9110&presentation=records
- **Previous SHA-256:**
  `38bd006c96f8963d58573f704c5313a5f81968b90738c03ade0b036ec7bbdf4b`
- **Reviewed SHA-256:**
  `1f6790054c0cdb2f2a70a94fa2b9c73b09a4ee0578a32b4a3006ed0ecfaac86d`
- **Retrieved and reviewed:** 2026-09-03
- **Applicability:** `ROUTER-DEC-003`
- **Disposition:** Behavior-neutral because generated `Allow` field values
  already use comma-space separation.

[Errata ID 9162](https://errata.rfc-editor.org/eid9162/) was reported on
2026-09-01 as a Technical erratum against RFC 9110 Section 5.2. It proposes
changing the repeated-field combination wording from values separated by a
comma to values separated by comma plus space so the rule matches its example.
The erratum remains Reported, not Verified, and does not revise the immutable
RFC 9110 source.

`ROUTER-DEC-003` owns `Allow` construction, and the router already joins its
sorted method values with comma plus space into one field value. No selected
behavior, decision, source binding, or executable evidence changes. Reconsider
this disposition if Errata ID 9162 becomes Verified or the router later accepts
or combines repeated list-valued HTTP field lines.
