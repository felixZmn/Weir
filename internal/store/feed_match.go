package store

// itemFeedMatch joins items to subscriptions by Feed CR name, including a
// namespaced suffix. Reader article queries use this predicate.
const itemFeedMatch = `
  i.feed_id = s.feed_name
  OR i.feed_id LIKE '%/' || s.feed_name`

// greaderItemFeedMatch keeps the extra normalized_url match used by GReader queries.
const greaderItemFeedMatch = itemFeedMatch + `
  OR i.feed_id = s.normalized_url`
