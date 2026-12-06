package vex

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/newoxanamerym/GoVex/internal/modfile"
	"github.com/newoxanamerym/GoVex/internal/parser"
)

type scannedComp struct {
	Exported bool
	File     string
	Line     int
}

type scannedGoxModule struct {
	Name       string
	Components map[string]scannedComp
}

// detectImportCycle performs a DFS over GoX module imports starting from rootFile.
func detectImportCycle(rootFile *parser.File, mf *modfile.ModFile) []string {
	if mf == nil || len(rootFile.GoxImports) == 0 {
		return nil
	}
	// Cache alias -> list of imported aliases
	depsCache := make(map[string][]string)
	getDeps := func(alias string) []string {
		if deps, ok := depsCache[alias]; ok {
			return deps
		}
		target, err := mf.Resolve(alias)
		if err != nil {
			depsCache[alias] = nil
			return nil
		}
		var deps []string
		seen := make(map[string]bool)
		addFromFile := func(fp string) {
			data, err := os.ReadFile(fp)
			if err != nil {
				return
			}
			f, err := parser.Parse(string(data))
			if err != nil {
				return
			}
			for _, imp := range f.GoxImports {
				if imp.IsCSS {
					continue
				}
				a := strings.SplitN(imp.From, "/", 2)[0]
				if !seen[a] {
					seen[a] = true
					deps = append(deps, a)
				}
			}
		}
		if info, err := os.Stat(target); err == nil {
			if !info.IsDir() {
				addFromFile(target)
			} else if entries, err := os.ReadDir(target); err == nil {
				for _, e := range entries {
					if !e.IsDir() && strings.HasSuffix(e.Name(), ".gox") && !modfile.IsModFile(e.Name()) {
						addFromFile(filepath.Join(target, e.Name()))
					}
				}
			}
		}
		depsCache[alias] = deps
		return deps
	}

	startNode := rootFile.Module
	// Determine if rootFile corresponds to an alias (e.g. "root" or its module name)
	if _, ok := mf.Aliases[startNode]; !ok {
		if _, hasRoot := mf.Aliases["root"]; hasRoot {
			startNode = "root"
		}
	}

	visited := make(map[string]bool)
	inStack := map[string]bool{startNode: true}
	path := []string{startNode}

	var dfs func(node string) []string
	dfs = func(node string) []string {
		for _, next := range getDeps(node) {
			if inStack[next] {
				// Found cycle: slice from where `next` first appears
				for i, n := range path {
					if n == next {
						return append(append([]string{}, path[i:]...), next)
					}
				}
				return append(append([]string{}, path...), next)
			}
			if visited[next] {
				continue
			}
			inStack[next] = true
			path = append(path, next)
			if cyc := dfs(next); len(cyc) > 0 {
				return cyc
			}
			path = path[:len(path)-1]
			delete(inStack, next)
			visited[next] = true
		}
		return nil
	}

	for _, imp := range rootFile.GoxImports {
		if imp.IsCSS {
			continue
		}
		next := strings.SplitN(imp.From, "/", 2)[0]
		if next == startNode {
			return []string{startNode, next}
		}
		inStack[next] = true
		path = append(path, next)
		if cyc := dfs(next); len(cyc) > 0 {
			return cyc
		}
		path = path[:len(path)-1]
		delete(inStack, next)
		visited[next] = true
	}
	return nil
}

// scanGoxModules scans a directory (or single .gox file) and returns map[modName]*scannedGoxModule.
func scanGoxModules(targetPath string) map[string]*scannedGoxModule {
	result := make(map[string]*scannedGoxModule)
	addFile := func(filePath string) {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return
		}
		f, err := parser.Parse(string(data))
		if err != nil || f.Module == "" {
			return
		}
		mod := result[f.Module]
		if mod == nil {
			mod = &scannedGoxModule{
				Name:       f.Module,
				Components: make(map[string]scannedComp),
			}
			result[f.Module] = mod
		}
		for _, comp := range f.Components {
			mod.Components[comp.Name] = scannedComp{
				Exported: comp.Exported,
				File:     filePath,
				Line:     comp.Line,
			}
		}
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		return result
	}
	if !info.IsDir() {
		if strings.HasSuffix(targetPath, ".gox") && !modfile.IsModFile(filepath.Base(targetPath)) {
			addFile(targetPath)
		}
		return result
	}

	entries, err := os.ReadDir(targetPath)
	if err != nil {
		return result
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		addFile(filepath.Join(targetPath, e.Name()))
	}
	return result
}
