package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/newoxanamerym/GoX/internal/modfile"
	"github.com/newoxanamerym/GoX/internal/parser"
	"github.com/newoxanamerym/GoX/internal/vex"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "parse":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: gox parse <file.gox> [--json]")
			os.Exit(1)
		}
		filePath := os.Args[2]
		asJSON := len(os.Args) > 3 && os.Args[3] == "--json"
		if err := runParse(filePath, asJSON); err != nil {
			fmt.Fprintf(os.Stderr, "gox parse error: %v\n", err)
			os.Exit(1)
		}
	case "compile":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: gox compile <file.gox> [--out <dir>] [--stdout]")
			os.Exit(1)
		}
		filePath := os.Args[2]
		outDir := ".gox/gen"
		toStdout := false
		for i := 3; i < len(os.Args); i++ {
			switch os.Args[i] {
			case "--stdout":
				toStdout = true
			case "--out":
				if i+1 < len(os.Args) {
					outDir = os.Args[i+1]
					i++
				}
			}
		}
		if err := runCompile(filePath, outDir, toStdout); err != nil {
			fmt.Fprintf(os.Stderr, "vex compile error: %v\n", err)
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`GoX — Framework Web Fullstack Go-First (Compiler: Vex)

Usage:
  gox parse <file.gox> [--json]                  Parse a .gox file and inspect its AST & resolved imports
  gox compile <file.gox> [--out <dir>] [--stdout] Compile a .gox file to Go using Vex (default: .gox/gen)`)
}

func runCompile(filePath, outDir string, toStdout bool) error {
	if toStdout {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		out, err := vex.CompileSource(string(data), vex.DefaultOptions())
		if err != nil {
			return err
		}
		fmt.Print(string(out))
		return nil
	}

	target, err := vex.CompileFile(filePath, outDir, vex.DefaultOptions())
	if err != nil {
		return err
	}
	fmt.Printf("Vex compiled %s -> %s\n", filePath, target)
	return nil
}

func runParse(filePath string, asJSON bool) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	astFile, err := parser.Parse(string(data))
	if err != nil {
		return err
	}

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(astFile)
	}

	// Try to locate _mod.gox walking up from filePath
	mf := findModFile(filepath.Dir(filePath))

	fmt.Printf("Module: %s\n", astFile.Module)
	if len(astFile.GoxImports) > 0 {
		fmt.Println("GoX Imports:")
		for _, imp := range astFile.GoxImports {
			resolved := ""
			if mf != nil {
				if p, err := mf.Resolve(imp.From); err == nil {
					resolved = " -> " + p
				} else {
					resolved = " -> (unresolved: " + err.Error() + ")"
				}
			}
			fmt.Printf("  from %q use %v%s\n", imp.From, imp.Items, resolved)
		}
	}
	if len(astFile.GoImports) > 0 {
		fmt.Println("Go Imports:")
		for _, imp := range astFile.GoImports {
			fmt.Printf("  %q\n", imp.Path)
		}
	}
	fmt.Printf("Components (%d):\n", len(astFile.Components))
	for _, c := range astFile.Components {
		fmt.Printf("  - %s (exported=%v, params=%d, states=%d, earlyReturns=%d, @js=%d)\n",
			c.Name, c.Exported, len(c.Params), len(c.States), len(c.EarlyReturns), len(c.JSCalls))
		for _, st := range c.States {
			fmt.Printf("      state %s = %s\n", st.Name, st.Init)
		}
		for _, js := range c.JSCalls {
			fmt.Printf("      @js#%d (return=%v, type=%q, clientOnly=%v, vars=%v): %s\n",
				js.ID, js.HasReturn, js.ReturnType, js.InlineClient, js.InjectedVars, js.Code)
		}
	}
	return nil
}

func findModFile(startDir string) *modfile.ModFile {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return nil
	}
	for {
		if mf, err := modfile.Load(dir); err == nil {
			return mf
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
