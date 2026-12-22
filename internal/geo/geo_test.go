package geo

import "testing"

func TestCountry(t *testing.T) {
	for ip, want := range map[string]string{
		"8.8.8.8":        "US", // Google DNS
		"103.4.145.2":    "BD", // a Bangladeshi network
		"127.0.0.1":      "",
		"192.168.1.5":    "",
		"not an address": "",
	} {
		if got := Country(ip); got != want {
			t.Errorf("%s: %q, want %q", ip, got, want)
		}
	}
	// IPv6 addresses are in the database too
	if c := Country("2001:4860:4860::8888"); len(c) != 2 {
		t.Errorf("IPv6: %q", c)
	}
}
