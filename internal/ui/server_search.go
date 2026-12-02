package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	imapClient "github.com/allisonhere/tidemail/internal/imap"
	"github.com/allisonhere/tidemail/internal/mailapp"
	tea "github.com/charmbracelet/bubbletea"
)

const serverSearchLimit = mailapp.ServerSearchLimit

type serverSearchFolder struct {
	mailbox db.Mailbox
	account config.AccountConfig
}

type serverSearchMatch struct {
	id                                          int64
	accountID, account, mailbox, mailboxDisplay string
}

type serverSearchDone struct {
	generation               uint64
	matches                  []serverSearchMatch
	searched, failed, capped int
	firstFailure             string
	slowest                  string        // "Folder 4.2s", the folder that took longest
	slowestTook              time.Duration // and how long
}

func (m Model) serverSearchQuery() string {
	if entry, ok := m.highlightedSearch(); ok && m.searchEditing {
		return strings.TrimSpace(entry)
	}
	return m.searchQuery
}

func (m Model) serverSearchAvailable() bool {
	return m.searchMode && m.serverSearchQuery() != "" && m.db != nil && m.sessions != nil && len(m.cfg.Accounts) > 0
}

func (m *Model) resetServerSearch() {
	if m.serverSearchCancel != nil {
		m.serverSearchCancel()
		m.serverSearchCancel = nil
	}
	m.serverSearchMatches = nil
	m.serverSearchNote = ""
}

func (m Model) startServerSearch() (tea.Model, tea.Cmd) {
	if !m.serverSearchAvailable() || m.serverSearchCancel != nil {
		return m, nil
	}
	var folders []serverSearchFolder
	// mailapp picks the folders (an All Mail folder replaces the rest of its
	// account); Drafts are local only.
	var boxes []db.Mailbox
	for _, mailbox := range m.mailboxes {
		if !m.isDraftsMailbox(mailbox) {
			boxes = append(boxes, mailbox)
		}
	}
	for _, mailbox := range mailapp.ServerSearchMailboxes(boxes) {
		account, err := m.accountCfgForMailbox(mailbox.ID)
		if err == nil && account.IMAPHost != "" {
			folders = append(folders, serverSearchFolder{mailbox, account})
		}
	}
	if len(folders) == 0 {
		m.setStatus("No server folders available. Sync your accounts and try again.", true)
		return m, m.clearStatusCmd()
	}

	query := m.serverSearchQuery()
	// A server search is limited to the last N days unless the query has a date;
	// the window is written into the search field so it can be edited.
	query, _ = mailapp.WithWindowText(query, time.Now(), m.cfg.Display.ServerSearchWindowDays)
	if _, _, err := mailapp.ServerCriteria(m.db, query, time.Now()); err != nil {
		m.setStatus("Server search: "+err.Error(), true)
		return m, m.clearStatusCmd()
	}
	if query != m.searchQuery {
		m.clearMessages()
		m.searchInput.SetValue(query)
		m.searchQuery = query
	}
	m, record := m.commitSearch()
	m.resetServerSearch()
	m.searchGeneration++
	generation := m.searchGeneration
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	m.serverSearchCancel = cancel
	m.searchPending = false
	m.focused = paneMessages
	database, sessions := m.db, m.sessions
	search := func() tea.Msg {
		defer cancel()
		result := serverSearchDone{generation: generation, matches: make([]serverSearchMatch, 0)}
		for i, folder := range folders {
			if ctx.Err() != nil {
				result.failed += len(folders) - i
				if result.firstFailure == "" {
					result.firstFailure = "server search timed out"
				}
				break
			}
			began := time.Now()
			matches, capped, err := searchServerFolder(ctx, database, sessions, folder, query)
			if took := time.Since(began); took > result.slowestTook {
				result.slowestTook, result.slowest = took, folder.mailbox.Name
			}
			if err != nil {
				result.failed++
				if result.firstFailure == "" {
					result.firstFailure = config.RedactSecrets(err.Error(), config.Config{Accounts: []config.AccountConfig{folder.account}})
				}
				continue
			}
			result.searched++
			if capped {
				result.capped++
			}
			result.matches = append(result.matches, matches...)
		}
		return result
	}
	return m, tea.Batch(record, search)
}

func searchServerFolder(ctx context.Context, database *db.DB, sessions *imapClient.SessionPool, folder serverSearchFolder, query string) ([]serverSearchMatch, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	criteria, _, err := mailapp.ServerCriteria(database, query, time.Now())
	if err != nil {
		return nil, false, err
	}
	mailbox := folder.mailbox
	var ids []int64
	var capped bool
	err = sessions.Do(ctx, folder.account, func(client *imapClient.Client) error {
		var err error
		ids, capped, err = mailapp.ServerSearchFolder(ctx, database, client, mailbox, criteria, serverSearchLimit)
		return err
	})
	if err != nil {
		return nil, false, err
	}
	display := displayNameForDelimiter(mailbox.Name, mailbox.Delimiter)
	matches := make([]serverSearchMatch, 0, len(ids))
	for _, id := range ids {
		matches = append(matches, serverSearchMatch{id, folder.account.ID, folder.account.Name, mailbox.Name, display})
	}
	return matches, capped, nil
}

func (m Model) finishServerSearch(result serverSearchDone) (tea.Model, tea.Cmd) {
	if !m.searchMode || m.serverSearchCancel == nil || result.generation != m.searchGeneration {
		return m, nil
	}
	m.serverSearchCancel = nil
	m.serverSearchNote = "Server search"
	if result.failed > 0 {
		m.serverSearchNote += fmt.Sprintf(" · %d unavailable", result.failed)
	}
	if result.capped > 0 {
		m.serverSearchNote += fmt.Sprintf(" · %d limited to %d (search again for more)", result.capped, serverSearchLimit)
	}
	if result.slowestTook >= 3*time.Second {
		m.serverSearchNote += fmt.Sprintf(" · slowest %s %.0fs", result.slowest, result.slowestTook.Seconds())
	}
	m.searchPending = true
	if result.searched == 0 {
		m.serverSearchNote = "Cached search · servers unavailable"
		m.setStatus("Server search failed: "+result.firstFailure, true)
		return m, m.searchAllMessagesCmd(m.searchQuery)
	}
	m.serverSearchMatches = result.matches
	return m, m.searchAllMessagesCmd(m.searchQuery)
}

func (m Model) searchScopeText() string {
	switch {
	case m.serverSearchCancel != nil:
		return "Searching servers…"
	case m.serverSearchNote != "":
		return m.serverSearchNote
	case strings.TrimSpace(m.searchQuery) == "":
		return "Search cached mail"
	default:
		return "Cached search"
	}
}
