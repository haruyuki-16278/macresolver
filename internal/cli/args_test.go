package cli

import "testing"

func TestParseArgsOptionsBeforeOrAfterPositionals(t *testing.T) {
	tests := [][]string{
		{"add", "marusaba.net", "172.16.13.141", "--port", "5353", "--yes"},
		{"--yes", "add", "marusaba.net", "172.16.13.141", "--port", "5353"},
		{"add", "--yes", "marusaba.net", "172.16.13.141", "--port", "5353"},
	}
	for _, args := range tests {
		cmd, err := ParseArgs(args)
		if err != nil {
			t.Fatalf("ParseArgs(%v) error = %v", args, err)
		}
		if cmd.Name != "add" || len(cmd.Args) < 2 || cmd.Args[0] != "marusaba.net" || cmd.Args[1] != "172.16.13.141" {
			t.Fatalf("ParseArgs(%v) = %+v", args, cmd)
		}
		if cmd.Yes != true {
			t.Fatalf("ParseArgs(%v) Yes = false", args)
		}
		if cmd.Port != 5353 {
			t.Fatalf("ParseArgs(%v) Port = %d", args, cmd.Port)
		}
	}
}
