# NetNewsWire greader wire fixtures

Documented HTTP exchanges for SC-002 / FR-011 covering the NetNewsWire
acceptance matrix against Weir's Google Reader–compatible surface.

These are **contract-derived wire fixtures** (not proprietary GUI captures):
request paths, headers, and response shapes match
`specs/003-greader-sync-api/contracts/greader-protocol.md` and the live
handlers under `internal/api/greader/`, reflecting how NetNewsWire talks to
FreshRSS-style greader endpoints (ClientLogin → GoogleLogin Auth → `/token`
→ list/unread/stream/edit-tag/unsubscribe).

Placeholders (`<sync-secret>`, Auth hex, edit token `T`) stand in for
secrets; CI asserts structure only via `TestGreaderFixtures`.
