// Package icon reads icon candidates from a feed document, chooses a
// favicon, and decides whether bytes are a usable picture. It does not
// fetch by itself except through a Getter, and it does not import
// controller-runtime. Rules live in specs/007-show-feed-icons/contracts/collection.md.
package icon
