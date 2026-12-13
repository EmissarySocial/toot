package scope

import "testing"

// TestStatusReadsArePublic confirms that a public status and its thread can be read without a token, as Mastodon allows
func TestStatusReadsArePublic(t *testing.T) {

	if GetStatus != Public {
		t.Errorf("GetStatus must be Public, got %q", GetStatus)
	}

	if GetStatus_Context != Public {
		t.Errorf("GetStatus_Context must be Public, got %q", GetStatus_Context)
	}
}

// TestStatusWritesAndListsNeedAScope confirms that opening the two reads did not open their neighbors
func TestStatusWritesAndListsNeedAScope(t *testing.T) {

	if GetStatus_RebloggedBy == Public || GetStatus_FavouritedBy == Public {
		t.Error("the reblogged_by and favourited_by lists must still need a token")
	}

	if PostStatus == Public || DeleteStatus == Public || PostStatus_Favourite == Public {
		t.Error("writing to a status must still need a token")
	}
}
