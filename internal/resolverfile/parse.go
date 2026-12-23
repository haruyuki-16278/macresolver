package resolverfile

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	managedMarker = "# managed-by: macresolver"
	defaultPort   = 53
)

type Config struct {
	Name            string
	EffectiveDomain string
	Servers         []string
	Port            int
	Managed         bool
	Nameserverless  bool
	Unknown         []string
}

// Parse reads the contents of the resolver file named filename. The file is
// managed when its first line is exactly managedMarker. The effective domain
// is the value of the domain line, or filename when there is none. Each
// nameserver line adds a server; a port line sets the port (default 53).
// Lines that are not recognized are kept verbatim in Unknown.
func Parse(filename string, data []byte) (Config, error) {
	config := Config{
		Name:            filename,
		EffectiveDomain: filename,
		Port:            defaultPort,
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[0] == managedMarker {
		config.Managed = true
		lines = lines[1:]
	}

	var domainSet, portSet bool
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		switch fields[0] {
		case "domain":
			if len(fields) != 2 {
				return Config{}, fmt.Errorf("domain line %q must have exactly one value", line)
			}
			if domainSet {
				return Config{}, errors.New("multiple domain lines")
			}
			domainSet = true
			config.EffectiveDomain = fields[1]
		case "nameserver":
			if len(fields) != 2 {
				return Config{}, fmt.Errorf("nameserver line %q must have exactly one value", line)
			}
			config.Servers = append(config.Servers, fields[1])
		case "port":
			if len(fields) != 2 {
				return Config{}, fmt.Errorf("port line %q must have exactly one value", line)
			}
			if portSet {
				return Config{}, errors.New("multiple port lines")
			}
			portSet = true
			port, err := strconv.Atoi(fields[1])
			if err != nil {
				return Config{}, fmt.Errorf("port %q is not a number: %w", fields[1], err)
			}
			if port < minPort || port > maxPort {
				return Config{}, fmt.Errorf("port %d is outside %d to %d", port, minPort, maxPort)
			}
			config.Port = port
		default:
			config.Unknown = append(config.Unknown, line)
		}
	}

	config.Nameserverless = len(config.Servers) == 0
	return config, nil
}

// Format renders config in resolver file syntax. Parse(name, Format(config))
// yields the same Config for a valid config. The managed marker is written
// first when config.Managed is set, followed by the domain line when it
// differs from Name, the nameserver lines, the port line when it is not 53,
// and then the unknown lines verbatim.
func Format(config Config) []byte {
	var b strings.Builder
	if config.Managed {
		b.WriteString(managedMarker)
		b.WriteString("\n")
	}
	if config.EffectiveDomain != "" && config.EffectiveDomain != config.Name {
		fmt.Fprintf(&b, "domain %s\n", config.EffectiveDomain)
	}
	for _, server := range config.Servers {
		fmt.Fprintf(&b, "nameserver %s\n", server)
	}
	if config.Port != defaultPort {
		fmt.Fprintf(&b, "port %d\n", config.Port)
	}
	for _, line := range config.Unknown {
		b.WriteString(line)
		b.WriteString("\n")
	}
	return []byte(b.String())
}
