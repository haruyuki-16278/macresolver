package resolverfile_test

import (
	"testing"

	"github.com/haruyuki-16278/macresolver/internal/resolverfile"
)

func TestValidateServersAndPort(t *testing.T) {
	tests := []struct {
		name    string
		servers []string
		port    int
		wantErr bool
	}{
		{name: "one IPv4 server on port 53", servers: []string{"192.0.2.1"}, port: 53, wantErr: false},
		{name: "one IPv6 server on port 53", servers: []string{"2001:db8::1"}, port: 53, wantErr: false},
		{name: "three mixed IPv4 and IPv6 servers", servers: []string{"192.0.2.1", "192.0.2.2", "2001:db8::1"}, port: 53, wantErr: false},
		{name: "lower port bound 1", servers: []string{"192.0.2.1"}, port: 1, wantErr: false},
		{name: "upper port bound 65535", servers: []string{"192.0.2.1"}, port: 65535, wantErr: false},
		{name: "zero servers rejected", servers: []string{}, port: 53, wantErr: true},
		{name: "four servers rejected", servers: []string{"192.0.2.1", "192.0.2.2", "192.0.2.3", "192.0.2.4"}, port: 53, wantErr: true},
		{name: "hostname rejected", servers: []string{"dns.example.com"}, port: 53, wantErr: true},
		{name: "scoped IPv6 rejected", servers: []string{"fe80::1%en0"}, port: 53, wantErr: true},
		{name: "duplicate servers rejected", servers: []string{"192.0.2.1", "192.0.2.1"}, port: 53, wantErr: true},
		{name: "port 0 rejected", servers: []string{"192.0.2.1"}, port: 0, wantErr: true},
		{name: "port 65536 rejected", servers: []string{"192.0.2.1"}, port: 65536, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := resolverfile.ValidateServersAndPort(tt.servers, tt.port)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateServersAndPort(%q, %d) error = %v, wantErr %v", tt.servers, tt.port, err, tt.wantErr)
			}
		})
	}
}
