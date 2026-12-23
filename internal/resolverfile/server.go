package resolverfile

import (
	"fmt"
	"net"
	"strings"
)

const (
	maxServers = 3
	minPort    = 1
	maxPort    = 65535
)

// ValidateServersAndPort checks that servers holds 1 to 3 unique literal IP
// addresses (IPv4 or IPv6, without zone identifiers) and that port is in
// the range 1 to 65535.
func ValidateServersAndPort(servers []string, port int) error {
	if len(servers) < 1 || len(servers) > maxServers {
		return fmt.Errorf("servers must contain 1 to %d entries, got %d", maxServers, len(servers))
	}

	seen := make(map[string]string, len(servers))
	for _, server := range servers {
		if strings.Contains(server, "%") {
			return fmt.Errorf("server %q must not contain an IPv6 zone identifier", server)
		}
		ip := net.ParseIP(server)
		if ip == nil {
			return fmt.Errorf("server %q is not a valid IP address", server)
		}
		canonical := ip.String()
		if prev, ok := seen[canonical]; ok {
			return fmt.Errorf("server %q duplicates %q", server, prev)
		}
		seen[canonical] = server
	}

	if port < minPort || port > maxPort {
		return fmt.Errorf("port %d is outside %d to %d", port, minPort, maxPort)
	}
	return nil
}
