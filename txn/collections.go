package txn

/******************************************
 * Collections API Methods
 * Manage collections of accounts to be recommended to others.
 * https://docs.joinmastodon.org/methods/collections/
 ******************************************/

// PostCollection is the input for POST /api/v1/collections, which returns Collection.
// https://docs.joinmastodon.org/methods/collections/#create
type PostCollection struct {
	Host         string   `header:"Host" json:"-" form:"-"`
	Name         string   `form:"name" json:"name"`
	Description  string   `form:"description" json:"description"`
	Language     string   `form:"language" json:"language"`
	TagName      string   `form:"tag_name" json:"tag_name"`
	Sensitive    bool     `form:"sensitive" json:"sensitive"`
	Discoverable bool     `form:"discoverable" json:"discoverable"`
	AccountIDs   []string `form:"account_ids" json:"account_ids"`
}

// GetCollection is the input for GET /api/v1/collections/:id, which returns CollectionWithAccounts.
// https://docs.joinmastodon.org/methods/collections/#get_collection
type GetCollection struct {
	Host string `header:"Host" json:"-" form:"-"`
	ID   string `param:"id" json:"-" form:"-"`
}

// GetAccount_Collections is the input for GET /api/v1/accounts/:account_id/collections, which returns Collections.
// https://docs.joinmastodon.org/methods/collections/#get_collections
type GetAccount_Collections struct {
	Host      string `header:"Host" json:"-" form:"-"`
	AccountID string `param:"account_id" json:"-" form:"-"`
	Limit     int    `query:"limit"`
	Offset    int    `query:"offset"`
}

// GetAccount_InCollections is the input for GET /api/v1/accounts/:account_id/in_collections, which returns Collections.
// https://docs.joinmastodon.org/methods/collections/#in_collections
type GetAccount_InCollections struct {
	Host      string `header:"Host" json:"-" form:"-"`
	AccountID string `param:"account_id" json:"-" form:"-"`
	Limit     int    `query:"limit"`
	Offset    int    `query:"offset"`
}

// PatchCollection is the input for PATCH /api/v1/collections/:id, which returns Collection.
// https://docs.joinmastodon.org/methods/collections/#update_collection
type PatchCollection struct {
	Host         string `header:"Host" json:"-" form:"-"`
	ID           string `param:"id" json:"-" form:"-"`
	Name         string `form:"name" json:"name"`
	Description  string `form:"description" json:"description"`
	Language     string `form:"language" json:"language"`
	TagName      string `form:"tag_name" json:"tag_name"`
	Sensitive    bool   `form:"sensitive" json:"sensitive"`
	Discoverable bool   `form:"discoverable" json:"discoverable"`
}

// DeleteCollection is the input for DELETE /api/v1/collections/:id, which returns an empty object.
// https://docs.joinmastodon.org/methods/collections/#delete_collection
type DeleteCollection struct {
	Host string `header:"Host" json:"-" form:"-"`
	ID   string `param:"id" json:"-" form:"-"`
}

// PostCollection_Item is the input for POST /api/v1/collections/:collection_id/items, which returns CollectionItem.
// https://docs.joinmastodon.org/methods/collections/#add_account
type PostCollection_Item struct {
	Host         string `header:"Host" json:"-" form:"-"`
	CollectionID string `param:"collection_id" json:"-" form:"-"`
	AccountID    string `form:"account_id" json:"account_id"`
}

// DeleteCollection_Item is the input for DELETE /api/v1/collections/:collection_id/items/:id, which returns an empty object.
// https://docs.joinmastodon.org/methods/collections/#remove_account
type DeleteCollection_Item struct {
	Host         string `header:"Host" json:"-" form:"-"`
	CollectionID string `param:"collection_id" json:"-" form:"-"`
	ID           string `param:"id" json:"-" form:"-"`
}

// PostCollection_Item_Revoke is the input for POST /api/v1/collections/:collection_id/items/:id/revoke, which returns an empty object.
// https://docs.joinmastodon.org/methods/collections/#revoke_item
type PostCollection_Item_Revoke struct {
	Host         string `header:"Host" json:"-" form:"-"`
	CollectionID string `param:"collection_id" json:"-" form:"-"`
	ID           string `param:"id" json:"-" form:"-"`
}
