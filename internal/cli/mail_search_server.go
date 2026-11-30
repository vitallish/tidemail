package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	imapClient "github.com/allisonhere/tidemail/internal/imap"
	"github.com/allisonhere/tidemail/internal/mailapp"
)

// cliFailure is an error as the command line reports it.
type cliFailure struct {
	code, message string
	status        int
}

// runServerSearch searches the configured accounts' servers (or the one whose
// stable ID --account gives, as for every other read) and caches the matches; the caller then
// searches the cache. It runs the same code as Ctrl+G in the terminal interface
// (mailapp.ServerSearch), so each run caches the next 25 matches per folder.
func runServerSearch(database *db.DB, cfg config.Config, query, accountID string) (mailapp.ServerSearchResult, *cliFailure) {
	accounts, err := database.ListAccounts()
	if err != nil {
		return mailapp.ServerSearchResult{}, &cliFailure{"database_error", "Cannot list accounts.", 1}
	}
	var targets []mailapp.SearchTarget
	for _, acc := range accounts {
		acfg, e := mailapp.AccountConfigFor(cfg.Accounts, acc)
		if e != nil {
			if accountID == "" {
				continue // an account with no settings is not searchable
			}
			if acc.ConfigID == accountID {
				return mailapp.ServerSearchResult{}, &cliFailure{"invalid_arguments", fmt.Sprintf("Account %q has no server settings in config.toml.", accountID), 2}
			}
			continue
		}
		if accountID != "" && accountID != acfg.ID {
			continue
		}
		targets = append(targets, mailapp.SearchTarget{Account: acc, Config: acfg})
	}
	if len(targets) == 0 {
		if accountID != "" {
			return mailapp.ServerSearchResult{}, &cliFailure{"not_found", fmt.Sprintf("No account with ID %q; see tidemail accounts list.", accountID), 1}
		}
		return mailapp.ServerSearchResult{}, &cliFailure{"invalid_arguments", "No account to search.", 2}
	}
	sessions := imapClient.NewSessionPool()
	defer sessions.Close()
	ctx, cancel := context.WithTimeout(context.Background(), mailapp.ServerSearchTimeout)
	defer cancel()
	res, err := mailapp.ServerSearch(ctx, database, sessions, targets, query, time.Now(), cfg.Display.ServerSearchWindowDays)
	var refused *mailapp.NothingToSearchError
	switch {
	case errors.As(err, &refused):
		return res, &cliFailure{"invalid_arguments", refused.Error(), 2}
	case err != nil:
		return res, &cliFailure{"server_error", "Server search failed: " + safeTerminal(err.Error()), 1}
	}
	return res, nil
}

// serverSearchSummary is the "server" object a --server search adds to its JSON.
func serverSearchSummary(r mailapp.ServerSearchResult) map[string]any {
	return map[string]any{"folders": r.Folders, "cached": r.Cached, "more_folders": r.More, "errors": r.Errs, "checked_locally": len(r.Skipped) > 0, "window_days": r.WindowDays}
}
