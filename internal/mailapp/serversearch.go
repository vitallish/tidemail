package mailapp

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	imapClient "github.com/allisonhere/tidemail/internal/imap"
	"github.com/allisonhere/tidemail/internal/searchquery"
	"github.com/emersion/go-imap/v2"
)

// Server search asks the IMAP server which mail matches a search and caches the
// matches the cache lacks (db.CacheServerSearchMatches). It does not return
// results itself: once the matches are cached, the ordinary local search over
// the cache answers, so ordering, tags and has:attachment behave as for any
// search. The terminal interface and the command line both run this.
const (
	// ServerSearchLimit is how many new matches one search caches per folder.
	// Searching again with the same query caches the next ones.
	ServerSearchLimit = 25
	// ServerSearchTimeout bounds one whole search over all folders.
	ServerSearchTimeout = 3 * time.Minute
)

// SearchTarget is an account to search, with the settings to reach it.
type SearchTarget struct {
	Account db.Account
	Config  config.AccountConfig
}

// ServerSearchResult is what a server search did.
type ServerSearchResult struct {
	Folders int      // folders searched
	Cached  int      // matches newly cached
	More    int      // folders with further matches: search again for the next ones
	Errs    []string // per-folder failures; a search carries on past them
	Skipped []searchquery.Term
	// WindowDays is the default date window that applied (0 when none: the query
	// had its own date or the window is off).
	WindowDays int
}

// NothingToSearchError is returned when no part of a search can go to the
// server (a bare has:attachment or #tag), rather than fetching a whole folder.
type NothingToSearchError struct{ Skipped []searchquery.Term }

func (e *NothingToSearchError) Error() string {
	return "the server cannot search that on its own — add a word, sender, subject or date (" + DescribeTerms(e.Skipped) + " is checked locally)"
}

// DescribeTerms names terms for a message to the user.
func DescribeTerms(terms []searchquery.Term) string {
	var names []string
	for _, t := range terms {
		name := string(t.Field)
		switch t.Field {
		case searchquery.HasAtt:
			name = "has:attachment"
		case searchquery.Tag:
			name = "#" + t.Value
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

// ServerCriteria compiles a typed search into IMAP criteria, or says why the
// server has nothing to search (NothingToSearchError). database is used to expand
// related:<id> terms (see expandRelated); it may be nil for a query without them.
func ServerCriteria(database *db.DB, query string, now time.Time) (*imap.SearchCriteria, []searchquery.Term, error) {
	parsed, err := expandRelated(database, searchquery.Parse(query, now))
	if err != nil {
		return nil, nil, err
	}
	criteria, skipped, ok := imapClient.SearchCriteria(parsed)
	if !ok {
		return nil, skipped, &NothingToSearchError{Skipped: skipped}
	}
	return criteria, skipped, nil
}

// WithWindowText returns query with " after:<windowDays>d" appended when a server
// search should add the default date window, and whether it did. The window is
// left off when windowDays is 0 or the query already has a date term (after:,
// before: or on:), so an explicit date always wins. The terminal interface writes
// the result into the search field, so the limit is visible and can be edited or
// replaced by a date of the user's own. It only limits what the server is asked
// for: the local search that follows still shows older mail that is cached.
func WithWindowText(query string, now time.Time, windowDays int) (string, bool) {
	if windowDays <= 0 || strings.TrimSpace(query) == "" {
		return query, false
	}
	for _, t := range searchquery.Parse(query, now).Terms() {
		if t.Field == searchquery.Date {
			return query, false
		}
	}
	return strings.TrimSpace(query) + fmt.Sprintf(" after:%dd", windowDays), true
}

// relatedIDLimit caps how many Message-IDs one related: search sends to the
// server; each becomes three header searches.
const relatedIDLimit = 20

// expandRelated replaces each related:<id> term with header searches the server
// can run: for every Message-ID in that message's conversation (its own and the
// ones it references or is referenced by), a Message-ID, References or
// In-Reply-To header containing it. That finds ancestors and replies the cache
// lacks; once downloaded, the local conversation search includes them. A
// negated related: is left alone and filtered locally.
func expandRelated(database *db.DB, q searchquery.Query) (searchquery.Query, error) {
	var out searchquery.Query
	out.Problems = q.Problems
	for _, clause := range q.Clauses {
		var expanded []searchquery.Term
		for _, term := range clause {
			if term.Field != searchquery.Related || term.Negate {
				expanded = append(expanded, term)
				continue
			}
			if database == nil {
				return q, fmt.Errorf("related: needs the message cache")
			}
			id, err := strconv.ParseInt(term.Value, 10, 64)
			if err != nil {
				continue
			}
			tokens, err := database.RelatedMessageIDTokens(id)
			if err != nil {
				return q, err
			}
			if len(tokens) == 0 {
				return q, fmt.Errorf("message %d is not in the cache, or has no Message-ID to follow", id)
			}
			if len(tokens) > relatedIDLimit {
				tokens = tokens[:relatedIDLimit]
			}
			for _, token := range tokens {
				for _, header := range []string{"Message-ID", "References", "In-Reply-To"} {
					expanded = append(expanded, searchquery.Term{Field: searchquery.HeaderMatch, Key: header, Value: token})
				}
			}
		}
		if len(expanded) > 0 {
			out.Clauses = append(out.Clauses, expanded)
		}
	}
	return out, nil
}

// SearchableMailboxes drops folders that cannot be searched or that hold only
// local state (Drafts are kept locally, not synced as mail).
func SearchableMailboxes(boxes []db.Mailbox) []db.Mailbox {
	var out []db.Mailbox
	for _, mb := range boxes {
		skip := false
		for _, f := range mb.Flags {
			switch strings.ToLower(f) {
			case `\noselect`, `\nonexistent`, `\drafts`:
				skip = true
			}
		}
		if !skip {
			out = append(out, mb)
		}
	}
	return out
}

// ServerSearchMailboxes picks the folders a server search asks. Where an account
// has an All Mail folder (Gmail, Proton Bridge: \All) that one holds every
// message of the account except Spam and Trash, Sent and the label folders
// included, so searching the others only repeats the same query; those two are
// kept because All Mail leaves them out. Each folder costs a round trip (about a
// second each on Gmail), so a 40-label account took most of a minute. Accounts
// without an All Mail folder keep every searchable folder.
func ServerSearchMailboxes(boxes []db.Mailbox) []db.Mailbox {
	boxes = SearchableMailboxes(boxes)
	hasAll := map[int64]bool{}
	for _, mb := range boxes {
		if boxHasFlag(mb, `\all`) {
			hasAll[mb.AccountID] = true
		}
	}
	var out []db.Mailbox
	for _, mb := range boxes {
		if !hasAll[mb.AccountID] || boxHasFlag(mb, `\all`) || boxHasFlag(mb, `\junk`) || boxHasFlag(mb, `\trash`) {
			out = append(out, mb)
		}
	}
	return out
}

func boxHasFlag(mb db.Mailbox, flag string) bool {
	for _, f := range mb.Flags {
		if strings.EqualFold(f, flag) {
			return true
		}
	}
	return false
}

// ServerSearchFolder searches one folder on the server and caches the next limit
// matches the cache does not hold yet, newest first. capped reports that there
// are more, so searching again continues. The UID epoch is checked before
// anything is stored, so a renumbered mailbox is never mixed into the cache.
func ServerSearchFolder(ctx context.Context, database *db.DB, client *imapClient.Client, mb db.Mailbox, criteria *imap.SearchCriteria, limit int) (ids []int64, capped bool, err error) {
	if validity, vErr := database.MailboxUIDValidity(mb.ID); vErr == nil && validity != 0 {
		ctx = imapClient.WithUIDValidity(ctx, mb.Name, validity)
	}
	skip, err := database.CachedMessageUIDs(mb.ID)
	if err != nil {
		return nil, false, err
	}
	messages, validity, err := client.SearchCriteriaWithValidity(ctx, mb.Name, criteria, limit+1, skip)
	if errors.Is(err, imapClient.ErrUIDValidityChanged) {
		return nil, false, fmt.Errorf("sync %s before searching it again: %w", mb.Name, err)
	}
	if err != nil {
		return nil, false, err
	}
	capped = len(messages) > limit
	ids, err = database.CacheServerSearchMatches(ctx, mb.ID, validity, messages[:min(len(messages), limit)])
	return ids, capped, err
}

// ServerSearch searches the targets' folders on the server and caches what is
// missing. Failure of one folder or account is recorded in the result and does
// not stop the others. windowDays limits the search to mail sent in the last
// that many days when the query has no date of its own (see WithWindowText).
func ServerSearch(ctx context.Context, database *db.DB, sessions *imapClient.SessionPool, targets []SearchTarget, query string, now time.Time, windowDays int) (ServerSearchResult, error) {
	var res ServerSearchResult
	windowed, applied := WithWindowText(query, now, windowDays)
	criteria, skipped, err := ServerCriteria(database, windowed, now)
	if err != nil {
		return res, err
	}
	res.Skipped = skipped
	if applied {
		res.WindowDays = windowDays
	}
	for _, t := range targets {
		boxes, err := database.ListMailboxes(t.Account.ID)
		if err != nil {
			res.Errs = append(res.Errs, fmt.Sprintf("%s: %v", t.Account.Name, err))
			continue
		}
		boxes = ServerSearchMailboxes(boxes)
		err = sessions.Do(ctx, t.Config, func(client *imapClient.Client) error {
			for _, mb := range boxes {
				ids, capped, err := ServerSearchFolder(ctx, database, client, mb, criteria, ServerSearchLimit)
				res.Folders++
				res.Cached += len(ids)
				if capped {
					res.More++
				}
				if err != nil {
					res.Errs = append(res.Errs, fmt.Sprintf("%s/%s: %v", t.Account.Name, mb.Name, err))
				}
				if ctx.Err() != nil {
					return ctx.Err()
				}
			}
			return nil
		})
		if err != nil {
			res.Errs = append(res.Errs, fmt.Sprintf("%s: %v", t.Account.Name, err))
		}
	}
	if res.Folders == 0 && len(res.Errs) > 0 {
		return res, errors.New(strings.Join(res.Errs, "; "))
	}
	return res, nil
}

// Summary is one line saying what the search did, for the status bar or a
// terminal. failed is true when some folder could not be searched.
func (r ServerSearchResult) Summary() (text string, failed bool) {
	text = fmt.Sprintf("server search: %d new match%s cached from %d folder%s", r.Cached, pluralForm(r.Cached, "", "es"), r.Folders, pluralForm(r.Folders, "", "s"))
	if r.WindowDays > 0 {
		text += fmt.Sprintf(" (last %d days)", r.WindowDays)
	}
	if r.More > 0 {
		text += fmt.Sprintf(", more in %d (search again for the next %d per folder)", r.More, ServerSearchLimit)
	}
	if len(r.Skipped) > 0 {
		text += "; " + DescribeTerms(r.Skipped) + " checked locally"
	}
	if len(r.Errs) > 0 {
		return text + fmt.Sprintf("; %d folder%s failed: %s", len(r.Errs), pluralForm(len(r.Errs), "", "s"), r.Errs[0]), true
	}
	return text, false
}

func pluralForm(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
