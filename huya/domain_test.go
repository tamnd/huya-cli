package huya

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "huya" {
		t.Errorf("Scheme = %q, want huya", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "huya" {
		t.Errorf("Identity.Binary = %q, want huya", info.Identity.Binary)
	}
}

func TestDomainRegister(t *testing.T) {
	_, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
}
