package mailapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/allisonhere/tidemail/internal/db"
)

// cachedTNEFMessage stores a message as a sync before TNEF support did: a
// text part's body plus winmail.dat holding fixture, between two other files.
func cachedTNEFMessage(t *testing.T, fixture, body string) (*db.DB, int64) {
	t.Helper()
	database, err := db.OpenPath(filepath.Join(t.TempDir(), "mail.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	accountID, err := database.AddAccount("work", "Work", "")
	if err != nil {
		t.Fatal(err)
	}
	mailboxID, err := database.UpsertMailbox(db.Mailbox{AccountID: accountID, Name: "INBOX"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../tnefmail/testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	m := db.Message{MailboxID: mailboxID, UID: 7, Subject: "from Outlook", BodyText: body, HasAttachment: true,
		AttachmentData: []db.Attachment{
			{Filename: "first.txt", ContentType: "text/plain", Disposition: "attachment", Data: []byte("1")},
			{Filename: "winmail.dat", ContentType: "application/ms-tnef", Disposition: "attachment", Data: data},
			{Filename: "last.txt", ContentType: "text/plain", Disposition: "attachment", Data: []byte("2")},
		}}
	if err := database.UpsertMessage(m); err != nil {
		t.Fatal(err)
	}
	ids, err := database.TNEFMessageIDs()
	if err != nil || len(ids) != 1 {
		t.Fatalf("TNEFMessageIDs = %v, %v", ids, err)
	}
	return database, ids[0]
}

func storedNames(t *testing.T, database *db.DB, id int64) string {
	t.Helper()
	atts, err := database.GetAttachmentsMeta(id)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(atts))
	for i, a := range atts {
		names[i] = a.Filename + ":" + a.ContentType
	}
	return strings.Join(names, ",")
}

func TestUnpackCachedTNEFKeepsOrderAndIsIdempotent(t *testing.T) {
	database, id := cachedTNEFMessage(t, "two-files.tnef", "see attached")
	report, err := UnpackCachedTNEF(database, id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(report.Files, ",") != "AUTHORS,README" || report.Kept != 0 || report.Body {
		t.Errorf("report = %+v", report)
	}
	want := "first.txt:text/plain,AUTHORS:application/octet-stream,README:application/octet-stream,last.txt:text/plain"
	if got := storedNames(t, database, id); got != want {
		t.Fatalf("stored = %s\nwant     %s", got, want)
	}
	if ids, _ := database.TNEFMessageIDs(); len(ids) != 0 {
		t.Errorf("TNEF parts left after unpacking: %v", ids)
	}
	again, err := UnpackCachedTNEF(database, id)
	if err != nil || len(again.Files) != 0 {
		t.Errorf("second run = %+v, %v; want nothing to do", again, err)
	}
	if got := storedNames(t, database, id); got != want {
		t.Errorf("second run changed the parts: %s", got)
	}
}

func TestUnpackCachedTNEFLeavesUndecodablePart(t *testing.T) {
	database, id := cachedTNEFMessage(t, "panic.tnef", "see attached")
	before := storedNames(t, database, id)
	report, err := UnpackCachedTNEF(database, id)
	if err != nil {
		t.Fatal(err)
	}
	if report.Kept != 1 || len(report.Files) != 0 {
		t.Errorf("report = %+v", report)
	}
	if got := storedNames(t, database, id); got != before {
		t.Errorf("stored = %s, want unchanged %s", got, before)
	}
}

func TestUnpackCachedTNEFFillsMissingBody(t *testing.T) {
	database, id := cachedTNEFMessage(t, "body.tnef", "")
	report, err := UnpackCachedTNEF(database, id)
	if err != nil {
		t.Fatal(err)
	}
	if !report.Body {
		t.Errorf("report = %+v, want Body", report)
	}
	m, err := database.GetMessage(id)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(m.BodyHTML), "<html") {
		t.Errorf("body_html = %.60q", m.BodyHTML)
	}
	if got := storedNames(t, database, id); got != "first.txt:text/plain,last.txt:text/plain" {
		t.Errorf("stored = %s", got)
	}
}
