package main

import (
	"log"

	"github.com/newoxanamerym/GoX/examples/hello/gen/hello"
	goxrt "github.com/newoxanamerym/GoX/pkg/runtime"
	"github.com/newoxanamerym/GoX/pkg/server"
)

const demoCSS = `
* { box-sizing: border-box; }
body {
  font-family: system-ui, -apple-system, sans-serif;
  background: #f6f7fb;
  color: #18181b;
  margin: 0;
  padding: 2rem;
  transition: background 0.2s, color 0.2s;
}
body.dark { background: #111827; color: #f9fafb; }
.container { max-width: 640px; margin: 0 auto; }
.subtitle { opacity: 0.7; margin-top: -0.5rem; margin-bottom: 1.5rem; }
.card {
  background: white;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  padding: 1.25rem;
  margin-bottom: 1rem;
}
body.dark .card { background: #1f2937; border-color: #374151; }
.row { display: flex; gap: 0.75rem; align-items: center; flex-wrap: wrap; }
button {
  padding: 0.5rem 1rem;
  border-radius: 8px;
  border: 1px solid #d1d5db;
  background: #2563eb;
  color: white;
  font-weight: 600;
  cursor: pointer;
}
button:hover { background: #1d4ed8; }
input {
  flex: 1;
  padding: 0.5rem 0.75rem;
  border-radius: 8px;
  border: 1px solid #d1d5db;
  font-size: 1rem;
}
.badge {
  font-size: 1.5rem;
  font-weight: 700;
  min-width: 2.5rem;
  text-align: center;
}
ul { padding-left: 1.25rem; margin-top: 1rem; }
li { margin-bottom: 0.35rem; }
`

func main() {
	app := server.New("GoX — Hello World", func(ctx *goxrt.Context) goxrt.Component {
		return hello.NewHelloApp(ctx)
	})
	app.Styles = demoCSS

	if err := app.ListenAndServe(":3000"); err != nil {
		log.Fatal(err)
	}
}
