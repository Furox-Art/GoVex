package cli

import (
	"fmt"
	"html"
	"os"
	"strings"
)

// ANSI color helpers (automatically disabled if NO_COLOR is set).
var noColor = os.Getenv("NO_COLOR") != ""

func ansi(code, s string) string {
	if noColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func Bold(s string) string   { return ansi("1", s) }
func Dim(s string) string    { return ansi("2", s) }
func Red(s string) string    { return ansi("31", s) }
func Green(s string) string  { return ansi("32", s) }
func Yellow(s string) string { return ansi("33", s) }
func Cyan(s string) string   { return ansi("36", s) }
func BoldRed(s string) string {
	return ansi("1;31", s)
}
func BoldCyan(s string) string {
	return ansi("1;36", s)
}
func BoldGreen(s string) string {
	return ansi("1;32", s)
}

func PrintDevBanner(port int, projectDir string) {
	fmt.Println()
	fmt.Printf("  %s  %s\n", BoldCyan("⚡ GoX Dev"), Dim("(Compiler: Vex)"))
	fmt.Printf("  %s  Local:   %s\n", Green("➜"), Bold(Cyan(fmt.Sprintf("http://localhost:%d", port))))
	fmt.Printf("  %s  Project: %s\n", Green("➜"), Dim(projectDir))
	fmt.Println()
}

func PrintBuildError(stage string, err error) {
	fmt.Fprintf(os.Stderr, "\n  %s %s\n", BoldRed("✗ "+stage), Dim("─────────────────────────────"))
	for _, line := range strings.Split(strings.TrimSpace(err.Error()), "\n") {
		fmt.Fprintf(os.Stderr, "    %s\n", Red(line))
	}
	fmt.Fprintln(os.Stderr)
}

// RenderErrorOverlayHTML returns a full-screen browser error overlay (Vite/React-style)
// that automatically reloads the page as soon as `/_gox/dev-status` reports the build is fixed.
func RenderErrorOverlayHTML(stage, message string) string {
	escStage := html.EscapeString(stage)
	escMsg := html.EscapeString(strings.TrimSpace(message))

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>GoX — %s</title>
  <style>
    * { box-sizing: border-box; }
    body {
      margin: 0;
      min-height: 100vh;
      background: #0d0f14;
      color: #f3f4f6;
      font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
      display: flex;
      align-items: flex-start;
      justify-content: center;
      padding: 3rem 1.5rem;
    }
    .overlay {
      width: 100%%;
      max-width: 860px;
      background: #161922;
      border: 1px solid #ef444455;
      border-top: 4px solid #ef4444;
      border-radius: 12px;
      box-shadow: 0 24px 60px rgba(0, 0, 0, 0.55);
      overflow: hidden;
    }
    .header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 1rem 1.5rem;
      background: #ef444418;
      border-bottom: 1px solid #ef444433;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 0.5rem;
      color: #fca5a5;
      font-weight: 700;
      font-size: 0.95rem;
    }
    .pill {
      font-size: 0.75rem;
      padding: 0.2rem 0.6rem;
      border-radius: 999px;
      background: #ef444433;
      color: #fecaca;
    }
    pre {
      margin: 0;
      padding: 1.5rem;
      font-size: 0.9rem;
      line-height: 1.65;
      color: #fecaca;
      white-space: pre-wrap;
      word-break: break-word;
      overflow-x: auto;
    }
    .footer {
      padding: 0.85rem 1.5rem;
      border-top: 1px solid #262b38;
      color: #9ca3af;
      font-size: 0.8rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    .dot {
      display: inline-block;
      width: 8px;
      height: 8px;
      border-radius: 50%%;
      background: #ef4444;
      margin-right: 0.5rem;
      animation: pulse 1.4s infinite;
    }
    @keyframes pulse {
      0%%, 100%% { opacity: 1; }
      50%% { opacity: 0.35; }
    }
  </style>
</head>
<body>
  <div class="overlay">
    <div class="header">
      <div class="badge">⚡ GoX — %s</div>
      <span class="pill">Vex Dev Overlay</span>
    </div>
    <pre>%s</pre>
    <div class="footer">
      <span><span class="dot"></span>En attente d'une correction — rechargement automatique actif</span>
      <span>gox dev</span>
    </div>
  </div>
  <script>
    const currentErr = document.querySelector("pre").textContent;
    setInterval(async () => {
      try {
        const res = await fetch("/_gox/dev-status", { cache: "no-store" });
        const data = await res.json();
        if (data.ok) {
          location.reload();
        } else if (data.error && data.error.trim() !== currentErr.trim()) {
          location.reload();
        }
      } catch {}
    }, 350);
  </script>
</body>
</html>`, escStage, escStage, escMsg)
}
