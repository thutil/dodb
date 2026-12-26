// Package api is the single definition of dodb's 33 commands.
//
// Every command lives here exactly once, transport-agnostic, so the same code
// serves both the Wails bindings the packaged app uses and the local HTTP shim
// the parity tests drive. Method names and JSON shapes match the Rust
// #[tauri::command] set one for one -- ui/src/utils/apiClient.ts is the only
// frontend file that knows about any of this, and it keeps calling the same 33
// names.
package api

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/thutil/dodb/internal/dbcore"
)

// WindowHandler provides host window actions.
type WindowHandler interface {
	Print() error
}

// URLOpener opens a link in the user's default browser.
type URLOpener interface {
	OpenURL(url string) error
}

// Service holds the process-wide connection state.
type Service struct {
	DB *dbcore.State

	// Version is reported to the frontend, replacing @tauri-apps/api/app's
	// getVersion.
	Version string

	// dialogs is nil until the host installs one; see SetDialogs.
	dialogs Dialogs

	// window is nil until the host installs one; see SetWindow.
	window WindowHandler

	// urls is nil until the host installs one; see SetURLOpener.
	urls URLOpener

	// imports guards the single-import-at-a-time slot.
	imports importState
}

// New returns a Service with empty connection state.
func New(version string) *Service {
	return &Service{DB: dbcore.NewState(), Version: version}
}

// SetWindow installs the host window implementation.
func (s *Service) SetWindow(w WindowHandler) { s.window = w }

// PrintWindow triggers the host window print dialog. It reports whether a
// host window handled the request; false means no native window is installed
// (e.g. the browser dev server) and the caller should fall back to window.print().
func (s *Service) PrintWindow() (bool, error) {
	if s.window == nil {
		return false, nil
	}
	if err := s.window.Print(); err != nil {
		return false, err
	}
	return true, nil
}

// SetURLOpener installs the host's browser launcher.
func (s *Service) SetURLOpener(o URLOpener) { s.urls = o }

// OpenURL opens one of the project's own GitHub pages in the default browser.
// Anything else is refused, so page content cannot use it to launch arbitrary
// links. Like PrintWindow, false means there is no host to handle the request
// and the caller should open the link itself.
func (s *Service) OpenURL(raw string) (bool, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil ||
		!strings.HasPrefix(u.Path, "/thutil/dodb/") || strings.Contains(u.Path, "..") {
		return false, fmt.Errorf("refusing to open %q: not a dodb GitHub page", raw)
	}
	if s.urls == nil {
		return false, nil
	}
	if err := s.urls.OpenURL(u.String()); err != nil {
		return false, err
	}
	return true, nil
}

// AppVersion replaces the getVersion() call at ui/src/pages/index.tsx:220.
func (s *Service) AppVersion() string { return s.Version }

// Shutdown closes every pool. Called from the app's shutdown hook so a
// keep-alive connection does not outlive the window.
func (s *Service) Shutdown() { s.DB.ClosePools("") }

// ctx returns a background context. Wails calls service methods without one;
// the HTTP shim passes the request's context instead.
func ctx() context.Context { return context.Background() }
