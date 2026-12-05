package object

// Translation represents the machine translation of a status.
// https://docs.joinmastodon.org/entities/Translation/
type Translation struct {
	Content                string                              `json:"content"`                  // HTML: The translated text of the status.
	SpoilerText            string                              `json:"spoiler_text"`             // The translated spoiler warning of the status.
	Poll                   *TranslationPoll                    `json:"poll,omitempty"`           // The translated poll of the status.
	MediaAttachments       NonNullSlice[TranslationAttachment] `json:"media_attachments"`        // The translated media descriptions of the status.
	DetectedSourceLanguage string                              `json:"detected_source_language"` // ISO 639 Language Code: The language of the source text, as auto-detected by the machine translation provider.
	Provider               string                              `json:"provider"`                 // The service that provided the machine translation.
}

// TranslationPoll represents the translated options of a poll.
// https://docs.joinmastodon.org/entities/Translation/#poll
type TranslationPoll struct {
	ID      string                              `json:"id"`      // The ID of the poll.
	Options NonNullSlice[TranslationPollOption] `json:"options"` // The translated poll options.
}

// TranslationPollOption represents one translated option of a poll.
// https://docs.joinmastodon.org/entities/Translation/#poll-options
type TranslationPollOption struct {
	Title string `json:"title"` // The translated title of the poll option.
}

// TranslationAttachment represents the translated description of one media attachment.
// https://docs.joinmastodon.org/entities/Translation/#media_attachments
type TranslationAttachment struct {
	ID          string `json:"id"`          // The ID of the media attachment.
	Description string `json:"description"` // The translated description of the media attachment.
}
