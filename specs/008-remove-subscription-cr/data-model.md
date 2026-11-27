# Data Model: Remove the Subscription Control Object

**Feature**: `008-remove-subscription-cr` | **Date**: 2026-11-26

No Postgres migration. No Feed CRD change. One cluster kind is removed.

## Follow (unchanged)

A row in `subscriptions`. One person, one normalized address, the feed
name derived from that address, plus the optional folder, title, and
website already stored.

This row is the only follower. Two rows for the same normalized address
share one Feed. Zero rows means that address has no follower.

Validation and uniqueness stay as they are. This feature does not add or
drop a column.

## Feed (unchanged)

The CRD `feeds.weir.rss`. Name is the URL hash. `spec.url` is the address.
Status, conditions, schedule, and the finalizer `weir.rss/feed-finalizer`
stay.

### State

| Event | Result |
|-------|--------|
| A person follows an address that has no Feed | `EnsureFeed` creates one Feed |
| A person follows an address that already has a Feed | The existing Feed is reused |
| A person unfollows and another row still has that normalized address | The Feed stays |
| The last row for that normalized address is deleted, from the reader, from a URL change, or from sync | The Feed is deleted. The finalizer deletes stored articles and the stored icon for that feed id |
| A reconcile finds a Feed whose library count is zero | The Feed is deleted the same way. This is the path for a Feed that used to be kept only by a Subscription object |
| The library cannot be read (`Store` is nil) | The Feed is not deleted for lack of a count |

Deleting a Feed that is already gone is success.

## Subscription control object (removed)

| Item | Fate |
|------|------|
| CRD `subscriptions.weir.rss` | Deleted from the chart and from upgraded clusters |
| Objects of that kind | Discarded by the upgrade hook. They are not copied into `subscriptions` |
| `spec.owner`, `spec.url`, `status.feedRef` | Gone with the type |
| Finalizer `weir.rss/subscription-finalizer` | Cleared by the hook before the CRD delete, so the kind cannot stick in `Terminating`. Clearing it must not delete a Feed |
| Example manifest `charts/weir/examples/subscription-demo.yaml` | Deleted |

A document that still says `kind: Subscription` and `apiVersion: weir.rss/v1alpha1` is rejected. It does not create a Feed and does not recreate the CRD.

## Relationships

```text
Person 1──* Follow ──▶ one normalized address ──▶ one Feed
```

The retired object is not on this path.
