package mailapp

import (
	"errors"
	"fmt"

	"github.com/allisonhere/tidemail/internal/attachopen"
	"github.com/allisonhere/tidemail/internal/db"
)

// ErrAttachmentEncrypted means the message is encrypted: opening one of its
// attachments would write what the sender meant to protect to disk in the clear.
var ErrAttachmentEncrypted = errors.New("this message is encrypted, and opening an attachment would write it to disk unprotected")

// ErrAttachmentNotCached means the attachment's bytes are not in the local cache.
var ErrAttachmentNotCached = errors.New("its contents are not downloaded yet; open the message in TideMail to fetch it")

// AttachmentConfirmation is returned when an attachment needs the user's yes
// before it opens (a program, macro file, archive, unfamiliar type, or a file
// that looks disguised). Warning is the sentence to show with the question.
type AttachmentConfirmation struct {
	Assessment attachopen.Assessment
}

func (e *AttachmentConfirmation) Error() string { return e.Assessment.Warning }

// OpenCachedAttachment opens one attachment of a cached message with the
// application attachopen launches, applying the same rules as the TUI's
// Alt+O: encrypted mail is refused, and a file attachopen.Assess flags is
// opened only when confirmed is true. It reads the cache only and returns the
// staged copy's path. The copy is not removed here: the program that opens it
// outlives this process, and attachopen.Sweep clears old ones.
func OpenCachedAttachment(database *db.DB, msg db.Message, a db.Attachment, confirmed bool) (string, error) {
	atts, err := database.GetAttachmentsMeta(msg.ID)
	if err != nil {
		return "", fmt.Errorf("read attachments: %w", err)
	}
	types := make([]string, len(atts))
	for i, att := range atts {
		types[i] = att.ContentType
	}
	if attachopen.LooksEncrypted(msg.BodyText, types) {
		return "", ErrAttachmentEncrypted
	}
	data := a.Data
	if len(data) == 0 && a.ID != 0 {
		if data, err = database.GetAttachmentData(a.ID); err != nil {
			return "", fmt.Errorf("read %s: %w", a.Filename, err)
		}
	}
	if len(data) == 0 {
		return "", ErrAttachmentNotCached
	}
	if verdict := attachopen.Assess(a.Filename, a.ContentType, data); verdict.Ask() && !confirmed {
		return "", &AttachmentConfirmation{Assessment: verdict}
	}
	return attachopen.Open(a.Filename, data)
}
