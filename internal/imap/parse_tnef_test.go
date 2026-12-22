package imap

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
)

// tnefMessage wraps a TNEF fixture as Outlook sends it: a text body and a
// base64 winmail.dat part.
func tnefMessage(t *testing.T, fixture string, withBody bool) []byte {
	t.Helper()
	data, err := os.ReadFile("../tnefmail/testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("MIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=BB\r\n\r\n")
	if withBody {
		b.WriteString("--BB\r\nContent-Type: text/plain\r\n\r\nsee attached\r\n")
	}
	b.WriteString("--BB\r\nContent-Type: application/ms-tnef; name=\"winmail.dat\"\r\n" +
		"Content-Disposition: attachment; filename=\"winmail.dat\"\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(base64.StdEncoding.EncodeToString(data))
	b.WriteString("\r\n--BB--\r\n")
	return []byte(b.String())
}

func attachmentNames(atts []bodyAttachment) string {
	names := make([]string, len(atts))
	for i, a := range atts {
		names[i] = a.Filename + ":" + a.ContentType
	}
	return strings.Join(names, ",")
}

func TestParseBodyUnpacksTNEF(t *testing.T) {
	text, _, atts := parseBody(tnefMessage(t, "two-files.tnef", true))
	if text != "see attached" {
		t.Errorf("text = %q", text)
	}
	if got := attachmentNames(atts); got != "AUTHORS:application/octet-stream,README:application/octet-stream" {
		t.Fatalf("attachments = %s, want the two files instead of winmail.dat", got)
	}
	if len(atts[0].Data) != 244 || atts[0].Disposition != "attachment" || atts[0].Inline {
		t.Errorf("AUTHORS = %d bytes, disposition %q, inline %v", len(atts[0].Data), atts[0].Disposition, atts[0].Inline)
	}
}

func TestParseBodyKeepsUndecodableTNEF(t *testing.T) {
	_, _, atts := parseBody(tnefMessage(t, "panic.tnef", true))
	if got := attachmentNames(atts); got != "winmail.dat:application/ms-tnef" {
		t.Fatalf("attachments = %s, want winmail.dat kept as it was", got)
	}
}

// When some files come back empty the container stays, retyped, so the files
// that did unpack are not unpacked again from the cache.
func TestParseBodyKeepsPartlyDecodedTNEF(t *testing.T) {
	_, _, atts := parseBody(tnefMessage(t, "data-before-name.tnef", true))
	if got := attachmentNames(atts); got != "boot.ini:application/octet-stream,winmail.dat:application/octet-stream" {
		t.Fatalf("attachments = %s", got)
	}
}

func TestParseBodyUsesTNEFBodyWhenMIMEHasNone(t *testing.T) {
	text, html, atts := parseBody(tnefMessage(t, "body.tnef", false))
	if !strings.Contains(strings.ToLower(html), "<html") {
		t.Errorf("html = %.60q, want the TNEF body", html)
	}
	if text == "" {
		t.Error("text is empty, want the HTML body's text")
	}
	if len(atts) != 0 {
		t.Errorf("attachments = %s, want none", attachmentNames(atts))
	}
}

func TestParseBodyPrefersMIMEBodyOverTNEF(t *testing.T) {
	text, html, _ := parseBody(tnefMessage(t, "body.tnef", true))
	if text != "see attached" || html != "" {
		t.Errorf("text = %q, html = %.40q; want the MIME body only", text, html)
	}
}

func TestWantedForReadingFetchesTNEF(t *testing.T) {
	part := &imap.BodyStructureSinglePart{
		Type: "application", Subtype: "ms-tnef",
		Extended: &imap.BodyStructureSinglePartExt{Disposition: &imap.BodyStructureDisposition{Value: "attachment"}},
	}
	if !wantedForReading(part) {
		t.Error("a TNEF attachment is not fetched for reading, so it could not be unpacked")
	}
}
