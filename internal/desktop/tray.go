// Package desktop manages user-visible OS integration. Only run the tray
// while this user's controller is alive.
package desktop

// TrayState is read on demand. Keep OS code independent from the DDC worker.
type TrayState struct {
	Configured bool
	Paused     bool
	Armed      bool
	Side       string // local, remote, unknown
	Input      int    // current VCP value or 0 if unknown
}

// RunTray(ctx context.Context, state func() TrayState, notify func(string)) error
// blocks until context cancellation or a platform error.
// notify must emit only "open", "local", "remote", "confirm", "pause-toggle", "quit".
// Missing desktop integration is non-fatal. Never launch a web browser directly here.
