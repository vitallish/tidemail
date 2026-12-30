package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/allisonhere/tidemail/internal/db"
)

func TestMessageUnpackTNEF(t *testing.T) {
	id := mailReadFixture(t)
	data, err := os.ReadFile("../tnefmail/testdata/two-files.tnef")
	if err != nil {
		t.Fatal(err)
	}
	database, err := db.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.SaveAttachment(id, db.Attachment{Filename: "winmail.dat", ContentType: "application/ms-tnef", Data: data}); err != nil {
		t.Fatal(err)
	}
	database.Close()

	var out, diag bytes.Buffer
	if code := RunMailRead("messages", []string{"unpack-tnef", "--all", "--agent", "--json"}, &out, &diag); code != 3 || !strings.Contains(out.String(), "attachments.unpack") {
		t.Fatalf("agent without attachments.unpack: %d %s %s", code, &out, &diag)
	}
	for _, args := range [][]string{{"unpack-tnef"}, {"unpack-tnef", "--all", fmt.Sprint(id)}} {
		out.Reset()
		if code := RunMailRead("messages", append(args, "--json"), &out, &diag); code != 2 {
			t.Fatalf("%v: code %d, want 2: %s", args, code, &out)
		}
	}

	out.Reset()
	if code := RunMailRead("messages", []string{"unpack-tnef", "--all", "--json"}, &out, &diag); code != 0 {
		t.Fatalf("%d %s %s", code, &out, &diag)
	}
	var got struct {
		Data struct {
			Items []struct {
				ID    string   `json:"id"`
				Files []string `json:"files"`
				Kept  int      `json:"kept"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	items := got.Data.Items
	if len(items) != 1 || items[0].ID != fmt.Sprintf("cache:%d", id) || strings.Join(items[0].Files, ",") != "AUTHORS,README" || items[0].Kept != 0 {
		t.Fatalf("items = %+v", items)
	}

	out.Reset()
	if code := RunMailRead("messages", []string{"unpack-tnef", "--all"}, &out, &diag); code != 0 || !strings.Contains(out.String(), "No cached winmail.dat parts.") {
		t.Fatalf("second run: %d %q", code, &out)
	}
}
