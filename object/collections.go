package object

// Collections wraps a list of Collections, the way Mastodon returns them from its list endpoints.
// https://docs.joinmastodon.org/entities/Collection/#Collections
type Collections struct {
	Collections NonNullSlice[Collection] `json:"collections"`
}
