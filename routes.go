package main

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

type Input struct {
	Files []string `json:"files"`
}

// Routes finds Markdown page paths that collide with a directory index in a static site.
func Routes(in Input) (map[string][]string, error) {
	var zero map[string][]string
	routes := map[string][]string{}
	seen := map[string]bool{}
	for _, f := range in.Files {
		if f == "" || f == "." || f == ".." || path.IsAbs(f) || path.Clean(f) != f || strings.HasPrefix(f, "../") {
			return zero, fmt.Errorf("use a clean relative path")
		}
		if seen[f] || !strings.HasSuffix(f, ".md") {
			continue
		}
		seen[f] = true
		route := "/" + strings.TrimSuffix(f, ".md")
		if strings.HasSuffix(route, "/index") {
			route = path.Dir(route)
		}
		routes[route] = append(routes[route], f)
	}
	for p, files := range routes {
		if len(files) < 2 {
			delete(routes, p)
		} else {
			sort.Strings(files)
		}
	}
	return routes, nil
}
