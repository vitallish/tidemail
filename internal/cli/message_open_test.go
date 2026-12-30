package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/allisonhere/tidemail/internal/attachopen"
	"github.com/allisonhere/tidemail/internal/db"
)

// openFixture caches one message with a PDF, an .exe and an inline logo, and
// replaces the launcher so no program starts. It returns the message id and
// the paths the launcher was asked to open.
func openFixture(t *testing.T) (int64, *[]string) {
	t.Helper()
	id := mailReadFixture(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	database, err := db.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for _, a := range []db.Attachment{
		{Filename: "invoice.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.4 fake")},
		{Filename: "setup.exe", ContentType: "application/octet-stream", Data: []byte("MZ fake")},
		{Filename: "logo.png", ContentType: "image/png", Data: []byte("png"), Inline: true, ContentID: "logo"},
	} {
		if _, err := database.SaveAttachment(id, a); err != nil {
			t.Fatal(err)
		}
	}
	var opened []string
	old := attachopen.Launcher
	attachopen.Launcher = func(path string) error { opened = append(opened, path); return nil }
	t.Cleanup(func() { attachopen.Launcher = old; _ = attachopen.Cleanup() })
	return id, &opened
}

func runOpen(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, diag bytes.Buffer
	code := RunMailRead("messages", append([]string{"open"}, args...), &out, &diag)
	return code, out.String(), diag.String()
}

func TestMessageOpenListsNumberedAttachments(t *testing.T) {
	id, _ := openFixture(t)
	code, out, diag := runOpen(t, fmt.Sprintf("cache:%d", id), "--list", "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, diag)
	}
	var env struct {
		Data struct {
			Items []struct {
				Number int
				Name   string
				Inline bool
			}
		}
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if len(env.Data.Items) != 3 || env.Data.Items[1].Number != 2 || env.Data.Items[1].Name != "setup.exe" || !env.Data.Items[2].Inline {
		t.Fatalf("items = %+v", env.Data.Items)
	}
}

func TestMessageOpenOrdinaryFileOpensRiskyNeedsYes(t *testing.T) {
	id, opened := openFixture(t)
	ref := fmt.Sprintf("cache:%d", id)

	code, out, diag := runOpen(t, ref, "--attachment", "1", "--json")
	if code != 0 || len(*opened) != 1 || !strings.HasSuffix((*opened)[0], "invoice.pdf") {
		t.Fatalf("pdf: %d %s %s opened=%v", code, out, diag, *opened)
	}
	if _, err := os.Stat((*opened)[0]); err != nil {
		t.Fatalf("staged copy must stay for the program that opens it: %v", err)
	}

	code, out, _ = runOpen(t, ref, "--attachment", "2", "--json")
	if code != 1 || !strings.Contains(out, "confirmation_required") || len(*opened) != 1 {
		t.Fatalf("exe without --yes: %d %s opened=%v", code, out, *opened)
	}
	code, out, diag = runOpen(t, ref, "--attachment", "2", "--yes", "--json")
	if code != 0 || len(*opened) != 2 {
		t.Fatalf("exe with --yes: %d %s %s opened=%v", code, out, diag, *opened)
	}
}

func TestMessageOpenArgumentsAndPermissions(t *testing.T) {
	id, opened := openFixture(t)
	ref := fmt.Sprintf("cache:%d", id)
	for _, args := range [][]string{
		{ref},                                // neither --list nor --attachment
		{ref, "--list", "--attachment", "1"}, // both
		{ref, "--attachment", "9"},           // out of range
		{ref, "--list", "--yes"},             // --yes only means something with --attachment
	} {
		if code, out, diag := runOpen(t, args...); code != 2 {
			t.Fatalf("%v: code %d %s %s, want 2", args, code, out, diag)
		}
	}
	if code, out, _ := runOpen(t, "cache:999999", "--attachment", "1", "--json"); code != 1 || !strings.Contains(out, "not_found") {
		t.Fatalf("unknown id: %d %s", code, out)
	}
	// Agent mode: opening needs attachments.open, listing needs messages.metadata.
	attachmentPermissions(t, `'attachments.read', 'messages.read'`)
	if code, out, _ := runOpen(t, ref, "--attachment", "1", "--agent", "--json"); code != 3 || !strings.Contains(out, "attachments.open") || len(*opened) != 0 {
		t.Fatalf("open without capability: %d %s opened=%v", code, out, *opened)
	}
	if code, out, _ := runOpen(t, ref, "--list", "--agent", "--json"); code != 3 || !strings.Contains(out, "messages.metadata") {
		t.Fatalf("list without capability: %d %s", code, out)
	}
	attachmentPermissions(t, `'attachments.open'`)
	if code, out, diag := runOpen(t, ref, "--attachment", "1", "--agent", "--json"); code != 0 || len(*opened) != 1 {
		t.Fatalf("open with capability: %d %s %s", code, out, diag)
	}
}

func TestMessageOpenRefusesEncryptedMail(t *testing.T) {
	id, opened := openFixture(t)
	database, err := db.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.SaveAttachment(id, db.Attachment{Filename: "smime.p7m", ContentType: "application/pkcs7-mime", Data: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	database.Close()
	code, out, _ := runOpen(t, fmt.Sprintf("cache:%d", id), "--attachment", "1", "--yes", "--json")
	if code != 1 || !strings.Contains(out, `"encrypted"`) || len(*opened) != 0 {
		t.Fatalf("encrypted: %d %s opened=%v", code, out, *opened)
	}
}

func TestMessageOpenHonoursAttachmentOpenCmd(t *testing.T) {
	id, _ := openFixture(t)
	dir := os.Getenv("XDG_CONFIG_HOME") + "/tidemail"
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/config.toml", []byte("[display]\nattachment_open_cmd = \"viewer {file}\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { attachopen.Command = "" })
	// The stubbed Launcher stands in for launch(), which reads Command; the
	// setting must have reached attachopen by the time the file is opened.
	var seen string
	attachopen.Launcher = func(string) error { seen = attachopen.Command; return nil }
	if code, out, diag := runOpen(t, fmt.Sprintf("cache:%d", id), "--attachment", "1", "--json"); code != 0 {
		t.Fatalf("%d %s %s", code, out, diag)
	}
	if seen != "viewer {file}" {
		t.Fatalf("attachopen.Command = %q, want the configured command", seen)
	}
}
