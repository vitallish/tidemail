package mailapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/allisonhere/tidemail/internal/db"
	"github.com/allisonhere/tidemail/internal/searchquery"
)

func TestSearchableMailboxesSkipsFoldersThatHoldNoServerMail(t *testing.T) {
	boxes := []db.Mailbox{
		{Name: "INBOX"}, {Name: "Drafts", Flags: []string{`\Drafts`}},
		{Name: "[Gmail]", Flags: []string{`\Noselect`, `\HasChildren`}}, {Name: "Sent", Flags: []string{`\Sent`}},
	}
	var got []string
	for _, mb := range SearchableMailboxes(boxes) {
		got = append(got, mb.Name)
	}
	if strings.Join(got, ",") != "INBOX,Sent" {
		t.Errorf("searchable = %v, want INBOX and Sent", got)
	}
}

func TestServerSearchRefusesWhatOnlyTheCacheCanAnswer(t *testing.T) {
	for _, query := range []string{"has:attachment", "#github", "-has:attachment", ""} {
		_, err := ServerSearch(context.Background(), nil, nil, nil, query, time.Now(), 0)
		var refused *NothingToSearchError
		if !errors.As(err, &refused) {
			t.Errorf("%q: err = %v, want NothingToSearchError", query, err)
		}
	}
	_, err := ServerSearch(context.Background(), nil, nil, nil, "has:attachment #x", time.Now(), 0)
	var refused *NothingToSearchError
	if !errors.As(err, &refused) || !strings.Contains(err.Error(), "has:attachment, #x") {
		t.Errorf("message %v does not name what is checked locally", err)
	}
}

func TestAccountConfigForMatchesByIDThenUniqueName(t *testing.T) {
	// Resolution rules are exercised through the UI tests; this guards the move.
	if _, err := AccountConfigFor(nil, db.Account{Name: "x"}); !errors.Is(err, ErrNoAccountConfig) {
		t.Errorf("no config block: %v", err)
	}
}

func TestServerSearchSummaryNamesFailuresMoreAndLocalTerms(t *testing.T) {
	text, failed := ServerSearchResult{Cached: 1, Folders: 3, Errs: []string{"Work/Archive: boom"}}.Summary()
	if !failed || !strings.Contains(text, "1 new match cached from 3 folders") || !strings.Contains(text, "1 folder failed: Work/Archive: boom") {
		t.Errorf("summary %q failed=%v", text, failed)
	}
	text, failed = ServerSearchResult{Cached: 50, Folders: 2, More: 1}.Summary()
	if failed || !strings.Contains(text, "50 new matches cached") || !strings.Contains(text, "more in 1 (search again for the next 25 per folder)") {
		t.Errorf("summary %q failed=%v", text, failed)
	}
	q := searchquery.Parse("has:attachment #x", time.Now())
	text, _ = ServerSearchResult{Skipped: q.Terms()}.Summary()
	if !strings.Contains(text, "has:attachment, #x checked locally") {
		t.Errorf("summary %q", text)
	}
	text, _ = ServerSearchResult{Cached: 2, Folders: 1, WindowDays: 365}.Summary()
	if !strings.Contains(text, "last 365 days") {
		t.Errorf("summary %q should say the window", text)
	}
}

func TestTheWindowMakesBareAttachmentSearchesRunnable(t *testing.T) {
	now := time.Now()
	if _, _, err := ServerCriteria(nil, "has:attachment", now); err == nil {
		t.Error("without a window a bare has:attachment has nothing for the server")
	}
	windowed, _ := WithWindowText("has:attachment", now, 365)
	if _, _, err := ServerCriteria(nil, windowed, now); err != nil {
		t.Errorf("with a window a bare has:attachment should reach the server: %v", err)
	}
}

func TestWithWindowTextAppendsOnlyWhenTheWindowApplies(t *testing.T) {
	now := time.Now()
	for query, want := range map[string]string{
		"from:ann":               "from:ann after:365d",
		"  has:attachment ":      "has:attachment after:365d",
		"from:ann after:7d":      "from:ann after:7d",
		"from:ann on:2026-03-03": "from:ann on:2026-03-03",
	} {
		got, added := WithWindowText(query, now, 365)
		if got != want || added != (got != query) {
			t.Errorf("%q -> %q (added=%v), want %q", query, got, added, want)
		}
	}
	if got, added := WithWindowText("from:ann", now, 0); added || got != "from:ann" {
		t.Errorf("window 0 changed the query: %q", got)
	}
}

func TestServerSearchAsksAllMailWhereAnAccountHasOne(t *testing.T) {
	boxes := []db.Mailbox{
		{AccountID: 1, Name: "INBOX"}, {AccountID: 1, Name: "Work", Flags: []string{`\HasNoChildren`}},
		{AccountID: 1, Name: "[Gmail]/All Mail", Flags: []string{`\All`}}, {AccountID: 1, Name: "[Gmail]/Sent Mail", Flags: []string{`\Sent`}},
		{AccountID: 1, Name: "[Gmail]/Spam", Flags: []string{`\Junk`}}, {AccountID: 1, Name: "[Gmail]/Trash", Flags: []string{`\Trash`}},
		{AccountID: 1, Name: "Drafts", Flags: []string{`\Drafts`}},
		{AccountID: 2, Name: "INBOX"}, {AccountID: 2, Name: "Sent", Flags: []string{`\Sent`}}, // no All Mail: every folder
	}
	var got []string
	for _, mb := range ServerSearchMailboxes(boxes) {
		got = append(got, fmt.Sprintf("%d:%s", mb.AccountID, mb.Name))
	}
	want := "1:[Gmail]/All Mail,1:[Gmail]/Spam,1:[Gmail]/Trash,2:INBOX,2:Sent"
	if strings.Join(got, ",") != want {
		t.Errorf("folders = %v, want %s", got, want)
	}
}
