package mailapp

import (
	"fmt"

	"github.com/allisonhere/tidemail/internal/db"
	"github.com/allisonhere/tidemail/internal/tnefmail"
)

// TNEFUnpack reports what UnpackCachedTNEF did to one message.
type TNEFUnpack struct {
	MessageID int64
	// Files are the names taken out of the message's winmail.dat parts.
	Files []string
	// Kept counts TNEF parts left in place: undecodable, not in the cache, or
	// with files the decoder returned empty.
	Kept int
	// Body reports that the TNEF part supplied a body the message lacked.
	Body bool
}

// UnpackCachedTNEF replaces the TNEF parts (winmail.dat) stored with a cached
// message by the files they carry, the way a fresh sync now stores them. It
// reads and writes the local cache only. Parts are rewritten in their original
// order; a message without a TNEF part is left untouched.
func UnpackCachedTNEF(database *db.DB, msgID int64) (TNEFUnpack, error) {
	report := TNEFUnpack{MessageID: msgID}
	atts, err := database.GetAttachments(msgID)
	if err != nil {
		return report, fmt.Errorf("read attachments: %w", err)
	}
	var out []db.Attachment
	var html string
	changed := false
	for _, a := range atts {
		if !tnefmail.IsTNEF(a.ContentType) {
			out = append(out, a)
			continue
		}
		res, err := tnefmail.Unpack(a.Data)
		if err != nil {
			report.Kept++
			out = append(out, a)
			continue
		}
		changed = true
		for _, f := range res.Files {
			out = append(out, db.Attachment{Filename: f.Name, ContentType: f.ContentType, Disposition: "attachment", Data: f.Data})
			report.Files = append(report.Files, f.Name)
		}
		if html == "" {
			html = res.HTML
		}
		if res.Incomplete {
			report.Kept++
			// Retyped so a later run does not unpack the same files again.
			a.ContentType = "application/octet-stream"
			out = append(out, a)
		}
	}
	if !changed {
		return report, nil
	}
	if html != "" {
		msg, err := database.GetMessage(msgID)
		if err != nil {
			return report, fmt.Errorf("read message: %w", err)
		}
		if msg.BodyText != "" || msg.BodyHTML != "" {
			html = ""
		}
	}
	if err := database.ReplaceAttachments(msgID, out, html); err != nil {
		return report, fmt.Errorf("store unpacked attachments: %w", err)
	}
	report.Body = html != ""
	return report, nil
}
