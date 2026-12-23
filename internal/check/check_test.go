package check

import (
	"reflect"
	"testing"
)

func TestParseScutil(t *testing.T) {
	text := `DNS configuration

resolver #1
  domain   : example.com
  nameserver[0] : 192.0.2.53
  port : 5353

resolver #2
  domain   : local
  nameserver[0] : 127.0.0.1
`
	got, err := ParseScutil(text)
	if err != nil {
		t.Fatal(err)
	}
	want := []Resolver{
		{Domain: "example.com", Servers: []string{"192.0.2.53"}, Port: 5353},
		{Domain: "local", Servers: []string{"127.0.0.1"}, Port: 53, MDNS: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseScutil() = %+v; want %+v", got, want)
	}
}

func TestLoopbackServerIsNotMDNS(t *testing.T) {
	got, err := ParseScutil("resolver #1\n  domain   : example.test\n  nameserver[0] : 127.0.0.1\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].MDNS {
		t.Fatalf("loopback resolver = %+v; want MDNS=false", got)
	}
}
