package cli

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/allisonhere/tidemail/internal/attachopen"
	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/db"
	"github.com/allisonhere/tidemail/internal/mailapp"
)

// runMessageOpen implements `messages open cache:ID`: --list numbers the
// attachments of a cached message, --attachment N opens one with the same
// rules as the TUI's Alt+O (mailapp.OpenCachedAttachment). Cache only: nothing
// is fetched from the server.
func runMessageOpen(args []string, out, errOut io.Writer, jsonMode bool) int {
	fail := func(code, message string, status int) int {
		return readFailure(out, errOut, jsonMode, code, message, status)
	}
	fs := flag.NewFlagSet("messages open", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.BoolVar(&jsonMode, "json", jsonMode, "Print a versioned JSON envelope")
	agent := fs.Bool("agent", false, "Enforce attachments.open, or messages.metadata with --list (also forced by "+agentEnv+"=1)")
	list := fs.Bool("list", false, "Number the message's attachments instead of opening one")
	number := fs.Int("attachment", 0, "Attachment number from --list (1-based) to open")
	yes := fs.Bool("yes", false, "Open even when the file is a program, macro file, archive, unfamiliar type or looks disguised")
	fs.Usage = func() {
		w := errOut
		if hasHelpFlag(args) {
			w = out
		}
		_, _ = fmt.Fprint(w, "Usage: tidemail messages open cache:ID (--list | --attachment N [--yes]) [--agent] [--json]\nOpen one attachment of a cached message with the default application, as Alt+O does in the TUI.\nOrdinary documents, images and media open at once; anything else needs --yes. Encrypted mail is never opened.\nThe staged copy is kept (it is removed by a later run after 24 hours). Options may precede or follow the ID.\n")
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
	if len(pos) != 1 || *list == (*number != 0) {
		return fail("invalid_arguments", "Provide one message ID and either --list or --attachment N.", 2)
	}
	if *yes && *list {
		return fail("invalid_arguments", "--yes applies to --attachment.", 2)
	}
	id, err := readID(pos[0])
	if err != nil {
		return fail("invalid_arguments", "Invalid message ID; use cache:ID from messages list.", 2)
	}
	cfg, err := config.Load()
	if err != nil {
		return fail("config_error", "Cannot load configuration.", 1)
	}
	capability := "attachments.open"
	if *list {
		capability = "messages.metadata"
	}
	if agentMode(*agent) && !mailapp.Allowed(cfg, capability) {
		return fail("permission_denied", "Agent capability "+capability+" is not enabled in agent_permissions.", 3)
	}
	database, err := db.Open()
	if err != nil {
		return fail("database_error", "Cannot open the mail cache.", 1)
	}
	defer database.Close()
	attachopen.Command = cfg.Display.AttachmentOpenCmd
	return openMessageAttachment(database, id, *list, *number, *yes, jsonMode, out, errOut)
}

// openMessageAttachment is the part of runMessageOpen that needs a database,
// split out so tests can give it one.
func openMessageAttachment(database *db.DB, id int64, list bool, number int, confirmed, jsonMode bool, out, errOut io.Writer) int {
	fail := func(code, message string, status int) int {
		return readFailure(out, errOut, jsonMode, code, message, status)
	}
	msg, err := database.GetMessage(id)
	if errors.Is(err, sql.ErrNoRows) {
		return fail("not_found", "Cached message not found.", 1)
	}
	if err != nil {
		return fail("database_error", "Cannot read cached message.", 1)
	}
	atts, err := database.GetAttachmentsMeta(id)
	if err != nil {
		return fail("database_error", "Cannot read attachments.", 1)
	}
	if list {
		items := make([]map[string]any, len(atts))
		for i, a := range atts {
			items[i] = map[string]any{"number": i + 1, "name": a.Filename, "type": a.ContentType, "size": a.Size, "inline": a.Inline}
		}
		if jsonMode {
			return readSuccess(out, true, map[string]any{"id": fmt.Sprintf("cache:%d", id), "items": items})
		}
		for i, a := range atts {
			if _, err := fmt.Fprintf(out, "%d  %s  %s  %d bytes\n", i+1, safeTerminal(a.Filename), safeTerminal(a.ContentType), a.Size); err != nil {
				return 1
			}
		}
		if len(atts) == 0 {
			_, _ = fmt.Fprintln(out, "No attachments.")
		}
		return 0
	}
	if number < 1 || number > len(atts) {
		return fail("invalid_arguments", fmt.Sprintf("--attachment must be 1–%d (see --list); this message has %d attachments.", len(atts), len(atts)), 2)
	}
	attachopen.Sweep(24 * time.Hour)
	a := atts[number-1]
	path, err := mailapp.OpenCachedAttachment(database, msg, a, confirmed)
	var ask *mailapp.AttachmentConfirmation
	switch {
	case errors.As(err, &ask):
		return fail("confirmation_required", ask.Error()+" Run again with --yes to open it anyway.", 1)
	case errors.Is(err, mailapp.ErrAttachmentEncrypted):
		return fail("encrypted", "Not opened: "+err.Error()+".", 1)
	case err != nil:
		return fail("open_failed", "Cannot open "+safeTerminal(a.Filename)+": "+err.Error(), 1)
	}
	return readSuccess(out, jsonMode, map[string]any{"id": fmt.Sprintf("cache:%d", id), "number": number, "name": a.Filename, "path": path})
}
