# Contract: Feed Lifecycle

**Feature**: `008-remove-subscription-cr` | **Date**: 2026-11-26

The reader, OPML, and Google Reader sync keep their current requests. This
contract is the rule those requests and the operator already share, with
the Subscription object removed from it.

## Keep a feed

A follow from the reader (`POST /v1/subscriptions` or a URL change on
`PATCH`), an OPML import, or a sync subscribe ensures one Feed for the
normalized address. The feed name is the existing URL hash. A second
follow for that address does not create a second Feed.

## Remove a feed

When a follow is deleted and no library row remains for that normalized
address, the Feed is deleted. Callers:

- `DELETE /v1/subscriptions/{id}`
- a patch that changes the address, for the previous address
- Google Reader unsubscribe

The Feed reconciler applies the same rule on every reconcile. A Feed with
a library count of zero is deleted even if no request just unfollowed it.
That covers a Feed left behind by a Subscription object.

The delete is the existing Feed delete. The feed finalizer removes stored
articles and the stored icon. A second delete of a missing Feed succeeds.

A library count above zero never deletes the Feed, including when a
Subscription object for that address is discarded during the upgrade.

## Unavailable library

If the operator has no store, it does not delete Feeds for an unknown
count. It still checks Feeds that already exist. The chart always provides
the database, so this is the test and misconfiguration path, not the
installed path.

## Unchanged surfaces

`/v1/subscriptions`, `/v1/opml`, and the Google Reader subscription
methods keep their paths, status codes, and bodies. No field is added or
removed.
