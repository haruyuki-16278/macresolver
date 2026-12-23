package resolverfile_test

import (
	"reflect"
	"testing"

	"github.com/haruyuki-16278/macresolver/internal/resolverfile"
)

// TestParseAndFormat covers a managed resolver file with an effective domain,
// three nameservers (IPv4 and IPv6), an omitted port defaulting to 53, and an
// unknown option preserved verbatim. Format output must parse back to the
// same Config.
func TestParseAndFormat(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		data     []byte
		want     resolverfile.Config
	}{
		{
			name:     "managed file with domain, three servers, default port 53, unknown option",
			filename: "example.com",
			data: []byte("# managed-by: macresolver\n" +
				"domain example.com\n" +
				"nameserver 192.0.2.1\n" +
				"nameserver 192.0.2.2\n" +
				"nameserver 2001:db8::1\n" +
				"search_order 1\n"),
			want: resolverfile.Config{
				Name:            "example.com",
				EffectiveDomain: "example.com",
				Servers:         []string{"192.0.2.1", "192.0.2.2", "2001:db8::1"},
				Port:            53,
				Managed:         true,
				Nameserverless:  false,
				Unknown:         []string{"search_order 1"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolverfile.Parse(tt.filename, tt.data)
			if err != nil {
				t.Fatalf("Parse(%q) error = %v; want nil", tt.filename, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Parse(%q) = %+v; want %+v", tt.filename, got, tt.want)
			}

			roundTrip, err := resolverfile.Parse(tt.filename, resolverfile.Format(got))
			if err != nil {
				t.Fatalf("Parse(Format(config)) error = %v; want nil", err)
			}
			if !reflect.DeepEqual(roundTrip, tt.want) {
				t.Fatalf("Parse(Format(config)) = %+v; want %+v", roundTrip, tt.want)
			}
		})
	}
}
