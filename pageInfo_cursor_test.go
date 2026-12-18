package toot

import "testing"

// TestPageInfo_CursorAfterQuery adds the paging cursor with "&" when the path already has a query
func TestPageInfo_CursorAfterQuery(t *testing.T) {

	page := PageInfo{MaxID: "10", MinID: "5"}

	// Check both directions, for a path with and without a query
	for path, expected := range map[string][2]string{
		"https://x.example/api/v1/timelines/home":            {"https://x.example/api/v1/timelines/home?max_id=10", "https://x.example/api/v1/timelines/home?min_id=5"},
		"https://x.example/api/v1/timelines/home?local=true": {"https://x.example/api/v1/timelines/home?local=true&max_id=10", "https://x.example/api/v1/timelines/home?local=true&min_id=5"},
	} {
		if next := page.GetNextPage(path); next != expected[0] {
			t.Errorf("next page of %q: got %q, want %q", path, next, expected[0])
		}

		if previous := page.GetPreviousPage(path); previous != expected[1] {
			t.Errorf("previous page of %q: got %q, want %q", path, previous, expected[1])
		}
	}

	// Offset paging follows the same rule
	offset := PageInfo{Offset: "40"}

	if next := offset.GetNextPage("https://x.example/api/v2/search?q=cats"); next != "https://x.example/api/v2/search?q=cats&offset=40" {
		t.Errorf("offset page: got %q", next)
	}
}
