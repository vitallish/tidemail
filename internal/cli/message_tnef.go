package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	"github.com/allisonhere/tidemail/internal/mailapp"
)

// runMessageUnpackTNEF rewrites cached messages whose attachments include a
// TNEF part (winmail.dat), so they list the files inside it. Messages synced
// with TNEF support are stored that way already; this fixes older ones. It
// works on the local cache only.
func runMessageUnpackTNEF(args []string, out, errOut io.Writer, jsonMode bool) int {
	fail := func(code, message string, status int) int {
		return readFailure(out, errOut, jsonMode, code, message, status)
	}
	fs := flag.NewFlagSet("messages unpack-tnef", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.BoolVar(&jsonMode, "json", jsonMode, "Print a versioned JSON envelope")
	agent := fs.Bool("agent", false, "Enforce attachments.unpack (also forced by "+agentEnv+"=1)")
	all := fs.Bool("all", false, "Unpack every cached message that has a winmail.dat part")
	fs.Usage = func() {
		w := errOut
		if hasHelpFlag(args) {
			w = out
		}
		_, _ = fmt.Fprint(w, "Usage: tidemail messages unpack-tnef (cache:ID | --all) [--agent] [--json]\nReplace cached winmail.dat (TNEF) parts with the files they carry. Local cache only.\nA part that cannot be decoded, or whose contents are not cached, is left as it is.\n")
		fs.SetOutput(w)
		fs.PrintDefaults()
	}
	pos, err := parseReadFlags(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return fail("invalid_arguments", err.Error(), 2)
	}
	if *all == (len(pos) == 1) || len(pos) > 1 {
		return fail("invalid_arguments", "Provide one message ID or --all.", 2)
	}
	cfg, err := config.Load()
	if err != nil {
		return fail("config_error", "Cannot load configuration.", 1)
	}
	if agentMode(*agent) && !mailapp.Allowed(cfg, "attachments.unpack") {
		return fail("permission_denied", "Agent capability attachments.unpack is not enabled in agent_permissions.", 3)
	}
	database, err := db.Open()
	if err != nil {
		return fail("database_error", "Cannot open the mail cache.", 1)
	}
	defer database.Close()
	var ids []int64
	if *all {
		if ids, err = database.TNEFMessageIDs(); err != nil {
			return fail("database_error", "Cannot list cached winmail.dat parts.", 1)
		}
	} else {
		id, e := readID(pos[0])
		if e != nil {
			return fail("invalid_arguments", "Invalid message ID; use cache:ID from messages list.", 2)
		}
		ids = []int64{id}
	}
	items := []map[string]any{}
	for _, id := range ids {
		report, e := mailapp.UnpackCachedTNEF(database, id)
		if e != nil {
			return fail("database_error", fmt.Sprintf("Cannot unpack cache:%d; earlier messages may have been changed.", id), 1)
		}
		items = append(items, map[string]any{"id": fmt.Sprintf("cache:%d", id), "files": report.Files, "kept": report.Kept, "body": report.Body})
	}
	if jsonMode {
		return readSuccess(out, true, map[string]any{"items": items})
	}
	for _, item := range items {
		files := item["files"].([]string)
		line := fmt.Sprintf("%s  %d unpacked", item["id"], len(files))
		if len(files) > 0 {
			line += ": " + strings.Join(files, ", ")
		}
		if kept := item["kept"].(int); kept > 0 {
			line += fmt.Sprintf("  (%d winmail.dat kept)", kept)
		}
		if _, err := fmt.Fprintln(out, safeTerminal(line)); err != nil {
			return 1
		}
	}
	if len(items) == 0 {
		_, _ = fmt.Fprintln(out, "No cached winmail.dat parts.")
	}
	return 0
}
