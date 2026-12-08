package auth

import (
	"context"
	"sync/atomic"
)

var adminEnabled atomic.Bool

func init() {
	adminEnabled.Store(true)
}

// IsAdminEnabled reports whether the demo admin session flag is active.
func IsAdminEnabled() bool {
	return adminEnabled.Load()
}

// SetAdminEnabled toggles access for the interactive guard demo.
func SetAdminEnabled(v bool) {
	adminEnabled.Store(v)
}

// RequireAdmin is a native Go route guard protecting the admin sub-router.
func RequireAdmin(_ context.Context) (redirect string, ok bool) {
	if !adminEnabled.Load() {
		return "/about?guard=blocked", false
	}
	return "", true
}
