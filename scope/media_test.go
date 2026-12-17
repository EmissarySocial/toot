package scope

import "testing"

// TestMediaScopes pins every media endpoint to write:media, as Mastodon's docs list it
func TestMediaScopes(t *testing.T) {

	for name, required := range map[string]string{"PostMedia": PostMedia, "GetMedia": GetMedia, "PutMedia": PutMedia} {
		if required != WriteMedia {
			t.Errorf("%s must be %q, got %q", name, WriteMedia, required)
		}
	}
}
