package server

import (
	"bytes"
	"strings"
	"testing"
)

// The home page and the login, sign-up and forgot-password pages show how to reach Bosho.
func TestContactShown(t *testing.T) {
	tpl, err := newTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"home", "login", "signup", "forgot"} {
		for _, sent := range []bool{false, true} {
			var b bytes.Buffer
			if err := tpl.ExecuteTemplate(&b, name, M{"Sent": sent}); err != nil {
				t.Fatal(name, err)
			}
			for _, want := range []string{"8801833885484", contact.WhatsApp, contact.Email} {
				if !strings.Contains(b.String(), want) {
					t.Errorf("%s (sent=%v): missing %q", name, sent, want)
				}
			}
		}
	}
}
