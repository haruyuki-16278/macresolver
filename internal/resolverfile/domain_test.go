package resolverfile

import "testing"

// TestNormalizeDomain covers spec 5.3 (add のドメイン): trim, lowercase,
// remove one trailing dot, label rules, length limit, unsafe characters,
// Japanese/invalid Punycode rejection, and local/single-label rejection
// unless force is true.
func TestNormalizeDomain(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		force   bool
		want    string
		wantErr bool
	}{
		{name: "lowercases", input: "Example.COM", want: "example.com"},
		{name: "removes one trailing dot", input: "example.com.", want: "example.com"},
		{name: "lowercases and removes trailing dot", input: "Marusaba.NET.", want: "marusaba.net"},
		{name: "rejects two trailing dots", input: "example.com..", wantErr: true},
		{name: "accepts hyphen inside label", input: "my-host.example.com", want: "my-host.example.com"},
		{name: "accepts 63-char label", input: repeat("a", 63) + ".example.com", want: repeat("a", 63) + ".example.com"},
		{name: "rejects 64-char label", input: repeat("a", 64) + ".example.com", wantErr: true},
		{name: "rejects leading hyphen in label", input: "-bad.example.com", wantErr: true},
		{name: "rejects trailing hyphen in label", input: "bad-.example.com", wantErr: true},
		{name: "rejects underscore", input: "under_score.example.com", wantErr: true},
		{name: "rejects leading dot", input: ".example.com", wantErr: true},
		{name: "rejects empty label", input: "a..example.com", wantErr: true},
		{name: "rejects slash", input: "example.com/x", wantErr: true},
		{name: "rejects dotdot", input: "..", wantErr: true},
		{name: "rejects over 253 chars", input: longDomain(), wantErr: true},
		{name: "rejects local without force", input: "local", wantErr: true},
		{name: "rejects local subdomain without force", input: "printer.local", wantErr: true},
		{name: "accepts local with force", input: "printer.local", force: true, want: "printer.local"},
		{name: "rejects single label without force", input: "lan", wantErr: true},
		{name: "accepts single label with force", input: "lan", force: true, want: "lan"},
		{name: "rejects japanese domain", input: "例え.jp", wantErr: true},
		{name: "rejects invalid punycode", input: "xn--.example.jp", wantErr: true},
		{name: "accepts valid punycode", input: "xn--r8jz45g.jp", want: "xn--r8jz45g.jp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeDomain(tt.input, tt.force)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeDomain(%q, %v) = %q, nil; want error", tt.input, tt.force, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeDomain(%q, %v) error = %v; want %q", tt.input, tt.force, err, tt.want)
			}
			if got != tt.want {
				t.Fatalf("normalizeDomain(%q, %v) = %q; want %q", tt.input, tt.force, got, tt.want)
			}
		})
	}
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

// longDomain returns a syntactically valid domain longer than 253 characters.
func longDomain() string {
	label := repeat("a", 63)
	d := label + "." + label + "." + label + "." + label
	return d // 4*63 + 3 = 255 characters
}
