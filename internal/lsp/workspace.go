package lsp

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/newoxanamerym/GoVex/internal/modfile"
	"github.com/newoxanamerym/GoVex/internal/parser"
)

func modulesInDir(dir string) []completionItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	var items []completionItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		f, err := parser.Parse(string(data))
		if err != nil || f.Module == "" || seen[f.Module] {
			continue
		}
		hasExport := false
		for _, c := range f.Components {
			if c.Exported {
				hasExport = true
				break
			}
		}
		if !hasExport {
			for _, rb := range f.Routes {
				if rb.Exported {
					hasExport = true
					break
				}
			}
		}
		if !hasExport {
			continue
		}
		seen[f.Module] = true
		items = append(items, completionItem{
			Label:  f.Module,
			Kind:   9,
			Detail: fmt.Sprintf("GoX module (mod %s)", f.Module),
		})
	}
	return items
}

func cssFilesInDir(dir string) []string {
	info, err := os.Stat(dir)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		if strings.HasSuffix(strings.ToLower(dir), ".css") {
			return []string{filepath.Base(dir)}
		}
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".css") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files
}

func exportedComponentsInDir(dir string) []completionItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var items []completionItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		f, err := parser.Parse(string(data))
		if err != nil {
			continue
		}
		for _, c := range f.Components {
			if c.Exported {
				items = append(items, completionItem{
					Label:  c.Name,
					Kind:   7,
					Detail: fmt.Sprintf("component from %s (mod %s)", e.Name(), f.Module),
				})
			}
		}
		for _, rb := range f.Routes {
			if rb.Exported && rb.Name != "" {
				items = append(items, completionItem{
					Label:  rb.Name,
					Kind:   9,
					Detail: fmt.Sprintf("routes from %s (mod %s)", e.Name(), f.Module),
				})
			}
		}
	}
	return items
}

func findModFileUp(startDir string) *modfile.ModFile {
	if startDir == "" {
		return nil
	}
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

func uriToPath(uri string) string {
	return uriToPathForOS(uri, runtime.GOOS)
}

func uriToPathForOS(uri, goos string) string {
	if strings.HasPrefix(uri, "file://") {
		norm := uri
		if goos == "windows" {
			norm = "file://" + strings.ReplaceAll(strings.TrimPrefix(uri, "file://"), "\\", "/")
		}
		if u, err := url.Parse(norm); err == nil {
			p := u.Path
			if u.Host != "" && len(u.Host) == 2 && u.Host[1] == ':' {
				p = u.Host + p
			} else if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
				p = p[1:]
			}
			if goos == "windows" {
				return strings.ReplaceAll(p, "/", "\\")
			}
			return filepath.FromSlash(p)
		}
	}
	return uri
}
