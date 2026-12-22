// Package tnefmail unpacks the files Outlook and Exchange pack into a TNEF
// part (application/ms-tnef, usually named winmail.dat), so they can be listed
// like any other attachment.
package tnefmail

import (
	"errors"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"github.com/teamwork/tnef"
)

// File is one file found inside a TNEF part.
type File struct {
	Name        string
	ContentType string
	Data        []byte
}

// Result is what a TNEF part holds that a reader can use.
type Result struct {
	Files []File
	// HTML is the message body the TNEF part carries, if it has one in HTML.
	// RTF-only bodies are not converted.
	HTML string
	// Incomplete reports that the part named files it did not deliver the
	// contents of (the decoder leaves data stored as MAPI objects empty). The
	// caller should keep the original part so nothing is lost.
	Incomplete bool
}

// ErrEmpty means the part decoded but held no files and no HTML body.
var ErrEmpty = errors.New("TNEF part holds no files or HTML body")

// IsTNEF reports whether a MIME content type is a TNEF part. Detection is by
// content type only, so a container kept after a partial decode (stored as
// application/octet-stream) is never unpacked twice.
func IsTNEF(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.ToLower(strings.TrimSpace(contentType))
	}
	return mediaType == "application/ms-tnef" || mediaType == "application/vnd.ms-tnef"
}

// Unpack decodes a TNEF part. The bytes come from the sender and the decoder
// indexes them without bounds checks, so a panic in it is returned as an
// error rather than taking the caller down.
func Unpack(data []byte) (res Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			res, err = Result{}, fmt.Errorf("decode TNEF: malformed data (%v)", r)
		}
	}()
	if len(data) < 6 {
		return Result{}, fmt.Errorf("decode TNEF: %w", tnef.ErrNoMarker)
	}
	decoded, err := tnef.Decode(data)
	if err != nil {
		return Result{}, fmt.Errorf("decode TNEF: %w", err)
	}
	for i, a := range decoded.Attachments {
		if len(a.Data) == 0 {
			res.Incomplete = true
			continue
		}
		name := strings.TrimSpace(a.Title)
		if name == "" {
			name = fmt.Sprintf("untitled-%d", i+1)
		}
		res.Files = append(res.Files, File{Name: name, ContentType: typeByName(name), Data: a.Data})
	}
	res.HTML = strings.TrimRight(string(decoded.BodyHTML), "\x00")
	if len(res.Files) == 0 && strings.TrimSpace(res.HTML) == "" {
		return Result{}, ErrEmpty
	}
	return res, nil
}

// typeByName guesses a file's content type from its extension, since TNEF
// does not reliably carry one.
func typeByName(name string) string {
	if t := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); t != "" {
		if mediaType, _, err := mime.ParseMediaType(t); err == nil {
			return mediaType
		}
	}
	return "application/octet-stream"
}
