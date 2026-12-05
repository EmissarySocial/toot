package object

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestTranslation_Empty confirms that a translation without media sends an empty list, and leaves out the poll
func TestTranslation_Empty(t *testing.T) {

	// Encode a translation of a post with no poll or media
	encoded, err := json.Marshal(Translation{Content: "<p>Hello</p>", DetectedSourceLanguage: "de", Provider: "DeepL.com"})

	if err != nil {
		t.Fatal(err)
	}

	// Confirm that the media list is an empty array, not null
	if !strings.Contains(string(encoded), `"media_attachments":[]`) {
		t.Errorf("media_attachments should be an empty array, got %s", encoded)
	}

	// Confirm that the poll is left out
	if strings.Contains(string(encoded), `"poll"`) {
		t.Errorf("poll should be left out when empty, got %s", encoded)
	}

	// Confirm that the spoiler text is always sent
	if !strings.Contains(string(encoded), `"spoiler_text":""`) {
		t.Errorf("spoiler_text should always be sent, got %s", encoded)
	}
}

// TestTranslation_Full confirms that every translated part keeps the field name Mastodon uses
func TestTranslation_Full(t *testing.T) {

	// Encode a translation of a post with a warning, a poll, and media
	encoded, err := json.Marshal(Translation{
		Content:          "<p>Hello</p>",
		SpoilerText:      "Weather",
		Poll:             &TranslationPoll{ID: "7", Options: NonNullSlice[TranslationPollOption]{{Title: "Yes"}}},
		MediaAttachments: NonNullSlice[TranslationAttachment]{{ID: "9", Description: "A cat"}},
	})

	if err != nil {
		t.Fatal(err)
	}

	// Confirm each part is where clients look for it
	for _, expected := range []string{
		`"spoiler_text":"Weather"`,
		`"poll":{"id":"7","options":[{"title":"Yes"}]}`,
		`"media_attachments":[{"id":"9","description":"A cat"}]`,
	} {
		if !strings.Contains(string(encoded), expected) {
			t.Errorf("expected %s in %s", expected, encoded)
		}
	}
}
