package web

import "net/http"

func RoutePatterns() []string {
	var patterns []string
	s := new(Server)
	add := func(pattern string, _ http.Handler) { patterns = append(patterns, pattern) }
	s.registerFiles(add)
	s.register(add)
	return patterns
}
