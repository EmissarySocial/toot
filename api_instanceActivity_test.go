package toot

import (
	"reflect"
	"testing"

	"github.com/benpate/toot/txn"
)

// activityTestToken is the smallest AuthToken an API can be built with
type activityTestToken struct{}

// Scopes returns no scopes
func (activityTestToken) Scopes() []string { return nil }

// TestAPI_GetInstance_ActivityReturnsArray pins instance activity to an array of weekly buckets
func TestAPI_GetInstance_ActivityReturnsArray(t *testing.T) {

	// Find the handler's field on the API
	field, ok := reflect.TypeOf(API[activityTestToken]{}).FieldByName("GetInstance_Activity")

	if !ok {
		t.Fatal("API has no GetInstance_Activity handler")
	}

	// Compare its signature with the array that Mastodon documents
	if expected := reflect.TypeOf(func(activityTestToken, txn.GetInstance_Activity) ([]map[string]any, error) { return nil, nil }); field.Type != expected {
		t.Fatalf("GetInstance_Activity must return []map[string]any, not %s", field.Type.Out(0))
	}
}
