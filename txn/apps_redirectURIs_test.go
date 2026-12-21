package txn

import (
	"encoding/json"
	"testing"
)

// TestPostApplication_RedirectURIs reads redirect_uris as one string or as a list, and keeps the other fields
func TestPostApplication_RedirectURIs(t *testing.T) {

	// Step 1: Each form of redirect_uris decodes to the same space-separated string
	cases := map[string]string{
		`{"client_name":"App","redirect_uris":"app://one"}`:                         "app://one",
		`{"client_name":"App","redirect_uris":"app://one app://two"}`:               "app://one app://two",
		`{"client_name":"App","redirect_uris":["app://one","app://two"]}`:           "app://one app://two",
		`{"client_name":"App","redirect_uris":["urn:ietf:wg:oauth:2.0:oob"]}`:       "urn:ietf:wg:oauth:2.0:oob",
		`{"client_name":"App","redirect_uris":[]}`:                                  "",
		`{"client_name":"App","redirect_uris":null,"scopes":"read"}`:                "",
		`{"client_name":"App","scopes":"read write","website":"https://a.example"}`: "",
	}

	for input, expected := range cases {

		var value PostApplication
		if err := json.Unmarshal([]byte(input), &value); err != nil {
			t.Fatalf("%s: %v", input, err)
		}

		if value.RedirectURIs != expected {
			t.Errorf("%s: got %q, want %q", input, value.RedirectURIs, expected)
		}

		if value.ClientName != "App" {
			t.Errorf("%s: client_name was lost", input)
		}
	}

	// Step 2: Other fields are still read, and a value bound before the body is kept
	value := PostApplication{Host: "a.example", Website: "https://from.query"}
	if err := json.Unmarshal([]byte(`{"scopes":"read","redirect_uris":["app://one"]}`), &value); err != nil {
		t.Fatal(err)
	}

	if value.Host != "a.example" || value.Website != "https://from.query" || value.Scopes != "read" {
		t.Errorf("fields were lost: %+v", value)
	}

	// Step 3: Anything else is an error, not a silent blank
	for _, input := range []string{`{"redirect_uris":42}`, `{"redirect_uris":[1,2]}`} {
		var value PostApplication
		if err := json.Unmarshal([]byte(input), &value); err == nil {
			t.Errorf("%s: expected an error", input)
		}
	}

	// One string to rule them all
}
