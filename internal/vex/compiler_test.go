package vex

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const taskBoardFixture = `mod tasks

from "ui" use { Card, Button, Badge }
from "services" use db

import (
    "strings"
)

export component TaskBoard(projectID int) {
    tasks, err := db.GetTasks(projectID)
    if err != nil {
        return <p class="error">Impossible de charger les tâches</p>
    }

    state items = tasks
    state input = ""

    onCreate := func() {
        title := strings.TrimSpace(input)
        if title == "" {
            @js(window.alert("Le titre ne peut pas être vide"))
            return
        }

        created, err := db.CreateTask(projectID, title)
        if err != nil {
            @js(console.error("Erreur:", $err.Error()))
            return
        }

        items = append(items, created)
        input = ""
    }

    onRename := func(id int, current string) {
        newTitle := @js[string](window.prompt("Nouveau titre :", $current))
        if newTitle != "" {
            db.RenameTask(id, newTitle)
            @js(navigator.clipboard.writeText($newTitle))
        }
    }

    return (
        <Card title="Tâches du projet">
            <form onSubmit={onCreate}>
                <input bind={input} placeholder="Nouvelle tâche..." />
                <Button type="submit">Ajouter</Button>
            </form>

            <ul>
                @go(
                    for _, item := range items {
                        <li class={item.Done ? "done" : ""}>
                            <span>{item.Title}</span>
                            <Badge label={item.Status} />
                            <button onClick={() => onRename(item.ID, item.Title)}>
                                Renommer
                            </button>
                        </li>
                    }
                )
            </ul>

            <button onClick={@js(window.scrollTo(0, 0))}>
                Haut de page
            </button>
        </Card>
    )
}
`

func TestCompileTaskBoard(t *testing.T) {
	out, err := CompileSource(taskBoardFixture, DefaultOptions())
	if err != nil {
		t.Fatalf("Vex CompileSource failed: %v", err)
	}

	code := string(out)

	// Verify the generated Go file is 100% syntactically valid Go
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "taskboard_gox.go", code, parser.AllErrors); err != nil {
		t.Fatalf("generated Go is not valid syntax: %v\n%s", err, code)
	}

	// Verify key Vex transformations
	checks := []string{
		"package tasks",
		"type TaskBoardComponent struct",
		"func NewTaskBoard(ctx *goxrt.Context, projectID int) *TaskBoardComponent",
		"items := tasks",
		`input := ""`,
		`ctx.RegisterBinder("input"`,
		`ctx.ExecJS("window.alert(\"Le titre ne peut pas être vide\")", nil)`,
		`ctx.ExecJS("console.error(\"Erreur:\", $err.Error())", map[string]any{"err.Error()": err.Error()})`,
		`goxrt.EvalJS[string](ctx, "window.prompt(\"Nouveau titre :\", $current)", map[string]any{"current": current})`,
		`goxrt.Ternary(item.Done, "done", "")`,
		`data-gox-on-submit`,
		`data-gox-on-click`,
		`data-gox-js-click`,
		`data-gox-bind`,
		`goxrt.WriteEscaped(w, item.Title)`,
	}

	for _, want := range checks {
		if !strings.Contains(code, want) {
			t.Errorf("generated Go missing expected snippet %q\n--- generated ---\n%s", want, code)
		}
	}
}

func TestCompileFileWritesToOutDir(t *testing.T) {
	src := `mod demo

export component Counter(start int) {
    state count = start

    inc := func() {
        count++
    }

    return (
        <div class="counter">
            <span>{count}</span>
            <button onClick={inc}>+1</button>
        </div>
    )
}
`
	tmp := t.TempDir()
	srcPath := filepath.Join(tmp, "Counter.gox")
	if err := os.WriteFile(srcPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(tmp, ".gox", "gen")
	genPath, err := CompileFile(srcPath, outDir, DefaultOptions())
	if err != nil {
		t.Fatalf("CompileFile failed: %v", err)
	}

	wantPath := filepath.Join(outDir, "demo", "counter_gox.go")
	if genPath != wantPath {
		t.Fatalf("genPath = %q, want %q", genPath, wantPath)
	}

	genBytes, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("read generated file: %v", err)
	}

	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, genPath, genBytes, parser.AllErrors); err != nil {
		t.Fatalf("generated file has syntax error: %v\n%s", err, string(genBytes))
	}
}
