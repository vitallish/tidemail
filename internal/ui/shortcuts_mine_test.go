package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/allisonhere/tidemail/internal/config"
	"github.com/allisonhere/tidemail/internal/mailapp"
)

// The hints of the preview and quote shortcuts name the user's keys.
func TestPreviewAndQuoteHintsFollowTheKeys(t *testing.T) {
	m := shortcutTestModel(t, 'm')
	useShortcuts(t, &m, config.KeyOverrides{"PreviewDraft": {"alt+v"}, "ViewQuote": {"f11"}, "ToggleQuoteImages": {"f12"}})
	m.compose = NewCompose(config.AccountConfig{User: "a@example.com"}, nil, nil)
	m.compose.bodyInput.SetValue("Hi\n\n" + mailapp.QuoteMarker + "\n")
	if !m.compose.hasQuoteMarker() {
		t.Fatal("no quote marker, so its hints would not show")
	}
	footer := strings.ToUpper(ansi.Strip(m.compose.composeHints(200, newManagerChrome(200, m.styles.Theme, false))))
	for _, want := range []string{"ALT+V", "F11", "F12"} {
		if !strings.Contains(footer, want) {
			t.Errorf("compose footer lacks %q:\n%s", want, footer)
		}
	}
	for _, gone := range []string{"F3 ", "F4 ", "F10 "} {
		if strings.Contains(footer, gone) {
			t.Errorf("compose footer still shows %q:\n%s", gone, footer)
		}
	}
}

// The [keys] table kept from before upstream's editor still works.
func TestOldKeysTableStillWorks(t *testing.T) {
	keys, list, problems := buildShortcuts(config.KeyOverrides{"AttachFile": {"ctrl+o"}, "OpenAttach": {"w"}}, "")
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	if keyText(keys.AttachFile) != "ctrl+o" || keyText(keys.OpenAttach) != "w" {
		t.Fatalf("attach %v, open %v", keys.AttachFile.Keys(), keys.OpenAttach.Keys())
	}
	// Ctrl+O also signed in on the account form, which attaches files too.
	if got := leftOut(list); got != "Sign in (Ctrl+O)" {
		t.Errorf("left without a key: %q", got)
	}
}
