package ui

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	imapClient "github.com/allisonhere/tidemail/internal/imap"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

// serverSearchModel is a model whose account has an Archive folder on an
// in-memory IMAP server, with total messages "Report N" in it, none cached.
func serverSearchModel(t *testing.T, total int) (Model, db.Mailbox, config.AccountConfig) {
	t.Helper()
	backend := imapmemserver.New()
	user := imapmemserver.NewUser("test", "password")
	backend.AddUser(user)
	if err := user.Create("Archive", nil); err != nil {
		t.Fatal(err)
	}
	server := imapserver.New(&imapserver.Options{InsecureAuth: true, NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		return backend.NewSession(), nil, nil
	}})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close(); _ = listener.Close() })

	m, database, _ := newAnnotationDBModel(t, t.TempDir(), 0)
	t.Cleanup(m.sessions.Close)
	m.initialLoading = false
	account := config.AccountConfig{Name: "Personal", IMAPHost: "127.0.0.1", IMAPPort: listener.Addr().(*net.TCPAddr).Port, User: "test", Password: "password"}
	m.cfg.Accounts = []config.AccountConfig{account}
	archive := db.Mailbox{AccountID: m.accounts[0].ID, Name: "Archive", Delimiter: "/"}
	archive.ID, err = database.UpsertMailbox(archive)
	if err != nil {
		t.Fatal(err)
	}
	m.mailboxes = append(m.mailboxes, archive)

	client := imapClient.New(account)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	for i := 1; i <= total; i++ {
		raw := fmt.Sprintf("From: dee@example.com\r\nSubject: Report %d\r\nMessage-ID: <r%d@example.com>\r\n\r\nbody\r\n", i, i)
		if err := client.AppendWithFlags(ctx, "Archive", []byte(raw), time.Unix(int64(1000+i), 0)); err != nil {
			t.Fatal(err)
		}
	}
	return m, archive, account
}

func TestSearchingTheServerAgainReachesTheNextMatches(t *testing.T) {
	m, archive, account := serverSearchModel(t, serverSearchLimit+5)
	database := m.db
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	folder := serverSearchFolder{archive, account}

	first, capped, err := searchServerFolder(ctx, database, m.sessions, folder, "subject:report")
	if err != nil || !capped || len(first) != serverSearchLimit {
		t.Fatalf("first search: %d matches, capped=%v, err=%v; want %d and capped", len(first), capped, err, serverSearchLimit)
	}
	second, capped, err := searchServerFolder(ctx, database, m.sessions, folder, "subject:report")
	if err != nil || capped || len(second) != 5 {
		t.Fatalf("second search: %d matches, capped=%v, err=%v; want the remaining 5", len(second), capped, err)
	}
	seen := map[int64]bool{}
	for _, match := range append(first, second...) {
		if seen[match.id] {
			t.Fatalf("message %d was cached twice", match.id)
		}
		seen[match.id] = true
	}
	third, capped, err := searchServerFolder(ctx, database, m.sessions, folder, "subject:report")
	if err != nil || capped || len(third) != 0 {
		t.Fatalf("third search: %d matches, capped=%v, err=%v; want nothing left", len(third), capped, err)
	}
	// The matches are in the cache, so the ordinary search shows all of them.
	found, err := database.SearchAllMessages("subject:report", false)
	if err != nil || len(found) != serverSearchLimit+5 {
		t.Fatalf("local search after the server searches: %d results, err=%v", len(found), err)
	}
}

func TestServerSearchWritesTheDateWindowIntoTheSearchField(t *testing.T) {
	m, _, _ := serverSearchModel(t, 1)
	m.cfg.Display.ServerSearchWindowDays = 30
	m.searchMode, m.searchEditing = true, true
	next, _ := m.handleSearchCharacter("report")
	m = next.(Model)
	next, _ = m.startServerSearch()
	m = next.(Model)
	if m.searchQuery != "report after:30d" || m.searchInput.Value() != "report after:30d" {
		t.Fatalf("search field = %q / %q, want the window appended", m.searchQuery, m.searchInput.Value())
	}
	if m.serverSearchCancel != nil {
		m.serverSearchCancel()
	}

	m.cfg.Display.ServerSearchWindowDays = 30
	next, _ = m.handleSearchCharacter(" after:2026-01-01")
	m = next.(Model)
	before := m.searchQuery
	next, _ = m.startServerSearch()
	m = next.(Model)
	if m.searchQuery != before || strings.Count(m.searchQuery, "after:") != 1 {
		t.Fatalf("a query with its own date got the window too: %q", m.searchQuery)
	}
	if m.serverSearchCancel != nil {
		m.serverSearchCancel()
	}
}

func TestServerSearchSaysWhenOnlyTheCacheCanAnswer(t *testing.T) {
	m, _, _ := serverSearchModel(t, 1)
	m.cfg.Display.ServerSearchWindowDays = 0
	m.searchMode, m.searchEditing = true, true
	next, _ := m.handleSearchCharacter("has:attachment")
	m = next.(Model)
	next, cmd := m.startServerSearch()
	m = next.(Model)
	if m.serverSearchCancel != nil {
		t.Fatal("a search the server cannot run must not start one")
	}
	if !strings.Contains(m.statusMsg, "cannot search that on its own") || cmd == nil {
		t.Fatalf("status %q, cmd %v: expected the reason to be shown", m.statusMsg, cmd)
	}
}
