package object

import (
	"encoding/json"
	"testing"
)

// TestCollections_JSONShape pins the wrapper clients decode: an object holding a "collections" array, never null
func TestCollections_JSONShape(t *testing.T) {

	encoded, err := json.Marshal(Collections{})

	if err != nil {
		t.Fatal(err)
	}

	if want := `{"collections":[]}`; string(encoded) != want {
		t.Errorf("Collections JSON\n got: %s\nwant: %s", encoded, want)
	}

	encoded, err = json.Marshal(Collections{Collections: []Collection{{ID: "1"}}})

	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string][]map[string]any

	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	if len(decoded["collections"]) != 1 || decoded["collections"][0]["id"] != "1" {
		t.Errorf("Collections JSON lost its item: %s", encoded)
	}
}
