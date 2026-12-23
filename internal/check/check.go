package check

import (
	"fmt"
	"strconv"
	"strings"
)

const defaultPort = 53

type Resolver struct {
	Domain  string
	Servers []string
	Port    int
	MDNS    bool
}

// ParseScutil parses the output of `scutil --dns` and returns one Resolver per
// "resolver #N" block, preserving block order. Resolvers that use mDNS are
// returned with MDNS set to true; callers decide whether to exclude them.
func ParseScutil(text string) ([]Resolver, error) {
	var resolvers []Resolver
	inBlock := false

	for lineNo, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "resolver #") {
			resolvers = append(resolvers, Resolver{Port: defaultPort})
			inBlock = true
			continue
		}
		if !inBlock {
			continue
		}

		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		current := &resolvers[len(resolvers)-1]

		switch {
		case key == "domain":
			current.Domain = value
		case key == "port":
			port, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid port %q: %w", lineNo+1, value, err)
			}
			current.Port = port
		case strings.HasPrefix(key, "nameserver[") && strings.HasSuffix(key, "]"):
			current.Servers = append(current.Servers, value)
		}
	}

	for i := range resolvers {
		resolvers[i].MDNS = isMDNS(resolvers[i])
	}
	return resolvers, nil
}

// isMDNS reports whether a resolver targets mDNS: a ".local" domain.
func isMDNS(r Resolver) bool {
	domain := strings.TrimSuffix(strings.ToLower(r.Domain), ".")
	if domain == "local" || strings.HasSuffix(domain, ".local") {
		return true
	}
	return false
}
