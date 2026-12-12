package venom

import (
	"context"
	"errors"
)

// The kinds of an Attachment: how the HTML report shows it.
const (
	// AttachmentText is a text, shown as text.
	AttachmentText = "text"
	// AttachmentImage is a picture, Data its bytes in base64, MediaType its type (image/png).
	AttachmentImage = "image"
	// AttachmentLink names something that lives outside the report (a file), shown as text.
	AttachmentLink = "link"
)

// Attachment is something an executor shows beside a step in the HTML report: the page a web step saw, for instance.
// Data is the text, or the picture in base64.
type Attachment struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	MediaType string `json:"mediaType"`
	Data      string `json:"data"`
}

// Attacher is what an executor's result, or the error of a step that failed (which has no result), implements to hand
// attachments to the engine.
type Attacher interface {
	Attachments() []Attachment
}

// attachmentsOf returns the attachments a step's result or error hands over.
func attachmentsOf(result interface{}, err error) []Attachment {
	var out []Attachment
	if a, ok := result.(Attacher); ok {
		out = append(out, a.Attachments()...)
	}
	var fromErr Attacher
	if errors.As(err, &fromErr) {
		out = append(out, fromErr.Attachments()...)
	}
	return out
}

// redactAttachments hides the declared secrets in the text of the attachments. A picture and a link are left as they
// are: the picture cannot be masked, and the link holds a path.
func redactAttachments(ctx context.Context, attachments []Attachment) {
	for i := range attachments {
		if attachments[i].Kind == AttachmentText {
			attachments[i].Data = HideSensitive(ctx, attachments[i].Data)
		}
	}
}
