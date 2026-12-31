//go:build !windows

package display

import "context"

// macOS and Linux users can bind deskflow-switch commands in system shortcuts.
func WatchHotkeys(context.Context, func(bool)) error { return ErrUnsupported }
func LegacyActive() bool                             { return false }
