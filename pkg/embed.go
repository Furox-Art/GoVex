package pkg

import "embed"

// EmbeddedSDK holds the minimal GoX runtime, server, and styles packages so the
// `gox` binary is 100% standalone on any machine without needing the GoX source repo.
//
//go:embed runtime/runtime.go runtime/harness.go router/radix.go router/nav.go router/components.go server/server.go server/ws.go server/client.js styles/styles.go desktop/desktop.go desktop/window_windows.go desktop/window_other.go
var EmbeddedSDK embed.FS
