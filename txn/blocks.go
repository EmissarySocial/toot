package txn

/******************************************
 * Blocks API Methods
 * View your blocks. See also accounts/:id/blocks
 * https://docs.joinmastodon.org/methods/blocks/
 ******************************************/

// GetBlocks is the input for GET /api/v1/blocks, which returns []Account.
// https://docs.joinmastodon.org/methods/blocks/#get
type GetBlocks struct {
	Host    string `header:"Host" json:"-" form:"-"`
	MaxID   string `query:"max_id"`
	SinceID string `query:"since_id"`
	MinID   string `query:"min_id"`
	Limit   int64  `query:"limit"`
}

// QueryPage implements the QueryPager interface, returning
// the QueryPage data embedded in this transaction
func (t GetBlocks) QueryPage() QueryPage {
	return QueryPage{
		MaxID:   t.MaxID,
		SinceID: t.SinceID,
		MinID:   t.MinID,
		Limit:   t.Limit,
	}
}
