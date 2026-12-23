package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	defaultAddPort = 53
	minPort        = 1
	maxPort        = 65535
)

// Command is the parsed form of one macresolver invocation. Name is either a
// subcommand (list, add, remove, restore, check, flush) or "help"/"version"
// when the corresponding flag was given.
type Command struct {
	Name  string
	Args  []string
	Port  int
	Yes   bool
	Force bool
}

// commandSpec describes the positional arguments accepted by a subcommand.
type commandSpec struct {
	minArgs     int
	maxArgs     int
	portAllowed bool
}

var commandSpecs = map[string]commandSpec{
	"list":    {minArgs: 0, maxArgs: 0},
	"add":     {minArgs: 2, maxArgs: 4, portAllowed: true},
	"remove":  {minArgs: 1, maxArgs: 1},
	"restore": {minArgs: 1, maxArgs: 1},
	"check":   {minArgs: 0, maxArgs: 1},
	"flush":   {minArgs: 0, maxArgs: 0},
}

// ParseArgs parses command-line arguments (excluding the program name).
// Options --yes, --force, --port and --help/--version may appear in any
// position; --port accepts both "--port N" and "--port=N". Each subcommand's
// positional argument count is validated, and --port is rejected for
// subcommands other than add. When --port is omitted, add uses port 53.
func ParseArgs(args []string) (Command, error) {
	var (
		positionals []string
		port        int
		portSet     bool
		yes         bool
		force       bool
		help        bool
		version     bool
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positionals = append(positionals, arg)
			continue
		}
		if !strings.HasPrefix(arg, "--") {
			return Command{}, fmt.Errorf("unknown option %q", arg)
		}

		name, value, hasValue := strings.Cut(arg[2:], "=")
		switch name {
		case "help":
			help = true
		case "version":
			version = true
		case "yes":
			if hasValue {
				return Command{}, errors.New("--yes does not take a value")
			}
			yes = true
		case "force":
			if hasValue {
				return Command{}, errors.New("--force does not take a value")
			}
			force = true
		case "port":
			if portSet {
				return Command{}, errors.New("--port must not be given more than once")
			}
			if !hasValue {
				if i+1 >= len(args) {
					return Command{}, errors.New("--port requires a value")
				}
				i++
				value = args[i]
			}
			p, err := parsePort(value)
			if err != nil {
				return Command{}, err
			}
			port = p
			portSet = true
		default:
			return Command{}, fmt.Errorf("unknown option %q", arg)
		}
	}

	if help {
		return Command{Name: "help"}, nil
	}
	if version {
		return Command{Name: "version"}, nil
	}

	if len(positionals) == 0 {
		return Command{Name: "menu"}, nil
	}
	name := positionals[0]
	spec, ok := commandSpecs[name]
	if !ok {
		return Command{}, fmt.Errorf("unknown command %q; run with --help for usage", name)
	}

	rest := positionals[1:]
	if len(rest) < spec.minArgs || len(rest) > spec.maxArgs {
		return Command{}, argCountError(name, spec, len(rest))
	}

	if portSet && !spec.portAllowed {
		return Command{}, fmt.Errorf("--port is not valid for %s", name)
	}
	if !portSet && name == "add" {
		port = defaultAddPort
	}

	return Command{
		Name:  name,
		Args:  rest,
		Port:  port,
		Yes:   yes,
		Force: force,
	}, nil
}

func parsePort(value string) (int, error) {
	p, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("--port value %q is not a number", value)
	}
	if p < minPort || p > maxPort {
		return 0, fmt.Errorf("--port %d is outside %d to %d", p, minPort, maxPort)
	}
	return p, nil
}

func argCountError(name string, spec commandSpec, got int) error {
	switch {
	case spec.minArgs == spec.maxArgs:
		return fmt.Errorf("%s takes %d argument(s), got %d", name, spec.minArgs, got)
	case name == "add":
		return fmt.Errorf("%s takes a domain and 1 to %d servers, got %d argument(s)", name, spec.maxArgs-1, got)
	default:
		return fmt.Errorf("%s takes %d to %d argument(s), got %d", name, spec.minArgs, spec.maxArgs, got)
	}
}
