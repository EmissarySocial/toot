package txn

import (
	"bytes"
	"encoding/json"
	"strings"
)

// UnmarshalJSON reads a PostApplication whose redirect_uris is one string or a list of strings
func (application *PostApplication) UnmarshalJSON(data []byte) error {

	// Mastodon accepts either form. Every other field decodes straight into the application,
	// which keeps the values bound before the body
	type plain PostApplication
	wire := struct {
		*plain
		RedirectURIs json.RawMessage `json:"redirect_uris"`
	}{plain: (*plain)(application)}

	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}

	// RULE: A missing or null redirect_uris leaves the field as it was
	value := bytes.TrimSpace(wire.RedirectURIs)

	if len(value) == 0 || bytes.Equal(value, []byte("null")) {
		return nil
	}

	// A list is joined with spaces, the way Mastodon's own form value separates its addresses
	if value[0] == '[' {

		var list []string
		if err := json.Unmarshal(value, &list); err != nil {
			return err
		}

		application.RedirectURIs = strings.Join(list, " ")
		return nil
	}

	// Plain as the nose on your face
	return json.Unmarshal(value, &application.RedirectURIs)
}
