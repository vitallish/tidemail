package tnefmail

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

// The .tnef files in testdata come from github.com/teamwork/tnef's own test
// data (MIT, see testdata/LICENSE.teamwork-tnef).
func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestUnpackFiles(t *testing.T) {
	res, err := Unpack(readFixture(t, "two-files.tnef"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Incomplete {
		t.Error("Incomplete = true, want false")
	}
	var names []string
	for _, f := range res.Files {
		names = append(names, f.Name)
		if len(f.Data) == 0 {
			t.Errorf("%s: no data", f.Name)
		}
	}
	if got := strings.Join(names, ","); got != "AUTHORS,README" {
		t.Errorf("files = %s, want AUTHORS,README", got)
	}
	if len(res.Files[0].Data) != 244 {
		t.Errorf("AUTHORS has %d bytes, want 244", len(res.Files[0].Data))
	}
}

func TestUnpackHTMLBody(t *testing.T) {
	res, err := Unpack(readFixture(t, "body.tnef"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 0 {
		t.Errorf("got %d files, want 0", len(res.Files))
	}
	if !strings.Contains(strings.ToLower(res.HTML), "<html") {
		t.Errorf("HTML body missing, got %.60q", res.HTML)
	}
}

func TestUnpackCleansNames(t *testing.T) {
	data := bytes.ReplaceAll(readFixture(t, "two-files.tnef"), []byte("README"), []byte("RE\x1b]ME"))
	res, err := Unpack(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Files[1].Name; got != "RE]ME" {
		t.Errorf("name = %q, want the escape character removed", got)
	}
}

func TestCleanHTML(t *testing.T) {
	if got := cleanHTML([]byte("<p>a\x1b[2J\tb</p>\r\n\x00\x00")); got != "<p>a[2J\tb</p>\r\n" {
		t.Errorf("cleanHTML = %q", got)
	}
	if got := cleanHTML(bytes.Repeat([]byte("é"), maxHTMLBytes)); len(got) != maxHTMLBytes {
		t.Errorf("kept %d bytes, want %d", len(got), maxHTMLBytes)
	}
}

func TestUnpackMarksMissingDataIncomplete(t *testing.T) {
	res, err := Unpack(readFixture(t, "data-before-name.tnef"))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Incomplete {
		t.Error("Incomplete = false, want true: two of its three files come back empty")
	}
	if len(res.Files) != 1 || res.Files[0].Name != "boot.ini" {
		t.Errorf("files = %+v, want only boot.ini", res.Files)
	}
}

func TestUnpackRejectsBadInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"short", []byte{0x78, 0x9f}},
		{"not TNEF", []byte("plain text, not a TNEF stream")},
		{"decoder panics", readFixture(t, "panic.tnef")},
		{"truncated object", readFixture(t, "garbage-at-end.tnef")},
	} {
		if _, err := Unpack(tc.data); err == nil {
			t.Errorf("%s: no error", tc.name)
		}
	}
	if _, err := Unpack(readFixture(t, "multi-name-property.tnef")); !errors.Is(err, ErrEmpty) {
		t.Errorf("multi-name-property: err = %v, want ErrEmpty", err)
	}
}

func TestIsTNEF(t *testing.T) {
	for ct, want := range map[string]bool{
		"application/ms-tnef":                       true,
		"Application/MS-TNEF; name=\"winmail.dat\"": true,
		"application/vnd.ms-tnef":                   true,
		"application/octet-stream":                  false,
		"":                                          false,
	} {
		if got := IsTNEF(ct); got != want {
			t.Errorf("IsTNEF(%q) = %v, want %v", ct, got, want)
		}
	}
}

func TestTypeByName(t *testing.T) {
	if got := typeByName("Report.PDF"); got != "application/pdf" {
		t.Errorf("typeByName(Report.PDF) = %q", got)
	}
	if got := typeByName("AUTHORS"); got != "application/octet-stream" {
		t.Errorf("typeByName(AUTHORS) = %q", got)
	}
}

func FuzzUnpack(f *testing.F) {
	for _, name := range []string{"two-files.tnef", "body.tnef", "panic.tnef", "garbage-at-end.tnef"} {
		data, err := os.ReadFile("testdata/" + name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = Unpack(data) // must not panic
	})
}
