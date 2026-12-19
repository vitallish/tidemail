package db

import (
	"encoding/json"
	"strings"

	"github.com/allisonhere/tidemail/internal/searchquery"
)

// compiledSearch is a parsed search as SQL over the messages table.
//
// Plain AND-ed text terms are folded into one full-text MATCH, as before, so
// results stay ranked by relevance and a query without operators behaves as it
// always has. Everything else (OR groups, exclusions, dates, flags, tags)
// becomes a WHERE condition.
type compiledSearch struct {
	match string   // FTS5 expression for the joined messages_fts, or ""
	where []string // conditions ANDed together
	args  []any    // arguments for where
}

// ftsColumns maps a text field to the messages_fts columns it searches, from
// upstream's operator table plus body:. to: covers Cc as well, as upstream
// does; cc: is Cc alone.
func ftsColumns(f searchquery.Field) []string {
	if f == searchquery.Body {
		return []string{"body_text"}
	}
	return searchFieldColumns[string(f)]
}

// exactAddress reports a positive from:/to:/cc: term holding a whole address.
// It is matched as a whole address, not as a prefix of a longer one:
// to:work@example.com must not also find work@example.company.
func exactAddress(t searchquery.Term) bool {
	switch t.Field {
	case searchquery.From, searchquery.To, searchquery.CC:
		return completeAddress(t.Value)
	}
	return false
}

// exactTermWhere is upstream's whole-address check for one term.
func exactTermWhere(t searchquery.Term) (string, []any) {
	return exactAddressWhere(FieldTerm{Columns: ftsColumns(t.Field), Value: t.Value})
}

// related maps a Related term's value to the row IDs it selects (see
// RelatedMessageIDs); the caller resolves them because that needs the database.
func compileSearch(q searchquery.Query, related map[string][]int64) compiledSearch {
	var c compiledSearch
	// Only the word being typed gets the prefix operator (see ftsExpr).
	last := lastPrefixable(q)
	var match []string
	for ci, clause := range q.Clauses {
		if len(clause) == 1 && clause[0].Field.IsText() && !clause[0].Negate {
			if !ftsIndexable(clause[0].Value) {
				continue
			}
			match = append(match, ftsExpr(clause[0], last == [2]int{ci, 0}))
			if exactAddress(clause[0]) {
				expr, args := exactTermWhere(clause[0])
				c.where = append(c.where, expr)
				c.args = append(c.args, args...)
			}
			continue
		}
		var parts []string
		for ti, term := range clause {
			expr, args := termSQL(term, last == [2]int{ci, ti}, related)
			if expr == "" {
				continue
			}
			parts = append(parts, expr)
			c.args = append(c.args, args...)
		}
		if len(parts) > 0 {
			c.where = append(c.where, "("+strings.Join(parts, " OR ")+")")
		}
	}
	c.match = strings.Join(match, " AND ")
	return c
}

// lastPrefixable finds the last positive, unquoted text term: the one the user
// is still typing. It returns {-1,-1} when there is none.
func lastPrefixable(q searchquery.Query) [2]int {
	at := [2]int{-1, -1}
	for ci, clause := range q.Clauses {
		for ti, term := range clause {
			if term.Field.IsText() && !term.Negate && !term.Quoted {
				at = [2]int{ci, ti}
			}
		}
	}
	return at
}

// ftsExpr quotes a text term for FTS5 (so punctuation in an address cannot be
// read as an operator) and limits it to its column. prefix makes it match as a
// prefix: search runs on every keystroke, and without it a half-typed word
// matches nothing and results vanish mid-word.
func ftsExpr(t searchquery.Term, prefix bool) string {
	expr := `"` + strings.ReplaceAll(t.Value, `"`, `""`) + `"`
	if prefix && !exactAddress(t) {
		expr += "*"
	}
	switch cols := ftsColumns(t.Field); len(cols) {
	case 0:
		return expr
	case 1:
		return cols[0] + " : (" + expr + ")"
	default:
		return "{" + strings.Join(cols, " ") + "} : (" + expr + ")"
	}
}

// termSQL is the condition for one term, or "" if it has none.
func termSQL(t searchquery.Term, prefix bool, related map[string][]int64) (string, []any) {
	var expr string
	var args []any
	switch {
	case t.Field.IsText():
		if !ftsIndexable(t.Value) {
			return "", nil
		}
		expr = "messages.id IN (SELECT rowid FROM messages_fts WHERE messages_fts MATCH ?)"
		args = []any{ftsExpr(t, prefix)}
		if exactAddress(t) {
			exact, exactArgs := exactTermWhere(t)
			expr = "(" + expr + " AND " + exact + ")"
			args = append(args, exactArgs...)
		}
	case t.Field == searchquery.Date:
		var conds []string
		if !t.Start.IsZero() {
			conds = append(conds, "messages.date >= ?")
			args = append(args, t.Start.Unix())
		}
		if !t.End.IsZero() {
			conds = append(conds, "messages.date < ?")
			args = append(args, t.End.Unix())
		}
		if len(conds) == 0 {
			return "", nil
		}
		// A message with no date is stored as 0 and never matches a date test.
		conds = append(conds, "messages.date > 0")
		expr = "(" + strings.Join(conds, " AND ") + ")"
	case t.Field == searchquery.HasAtt:
		expr = "messages.has_attachment = 1"
	case t.Field == searchquery.Unread:
		expr = "messages.read = 0"
	case t.Field == searchquery.Read:
		expr = "messages.read = 1"
	case t.Field == searchquery.Starred:
		expr = "messages.starred = 1"
	case t.Field == searchquery.Tag:
		expr, args = tagPredicate(t.Value)
	case t.Field == searchquery.Related:
		// A JSON array keeps the statement short however large the conversation.
		ids, _ := json.Marshal(related[t.Value])
		if len(related[t.Value]) == 0 {
			ids = []byte("[]")
		}
		expr, args = "messages.id IN (SELECT value FROM json_each(?))", []any{string(ids)}
	default:
		return "", nil
	}
	if t.Negate {
		return "NOT (" + expr + ")", args
	}
	return expr, args
}
