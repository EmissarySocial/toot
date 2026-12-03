package object

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestMediaAttachment_PreviewURL confirms that preview_url is left out when empty, and kept when set
func TestMediaAttachment_PreviewURL(t *testing.T) {

	// Encode an audio file that has no preview
	encoded, err := json.Marshal(MediaAttachment{ID: "1", Type: "audio", URL: "https://example.com/episode.mp3"})

	if err != nil {
		t.Fatal(err)
	}

	// Confirm that the property is left out
	if strings.Contains(string(encoded), "preview_url") {
		t.Errorf("preview_url should be left out when empty, got %s", encoded)
	}

	// Encode an image that has a preview
	encoded, err = json.Marshal(MediaAttachment{ID: "2", Type: "image", URL: "https://example.com/photo.jpg", PreviewURL: "https://example.com/photo-small.jpg"})

	if err != nil {
		t.Fatal(err)
	}

	// Confirm that the property is kept
	if !strings.Contains(string(encoded), `"preview_url":"https://example.com/photo-small.jpg"`) {
		t.Errorf("preview_url should be kept when set, got %s", encoded)
	}
}
