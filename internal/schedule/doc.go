// Package schedule computes the next feed check time and one schedule phrase.
//
// Decide is a pure function of the feed's stored status, the installation
// limits, and the feed name. It does not fetch, parse, or import
// controller-runtime. The rules match specs/006-smart-feed-fetch/data-model.md
// and specs/006-smart-feed-fetch/contracts/feed-status.md.
package schedule
