package server

import "testing"

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/owner/tables":         "/owner/tables",
		"/staff/kitchen?x=1":    "/staff/kitchen?x=1",
		"":                      "",
		"/":                     "",
		"https://evil.com":      "",
		"//evil.com":            "",
		`/\evil.com`:            "",
		"/login?next=/owner":    "",
		"/owner\r\nSet-Cookie:": "",
		"/\t/evil.com":          "",
		"/%09/evil.com":         "/%09/evil.com", // stays encoded: the browser keeps it a path
		"/\x00/evil.com":        "",
		"/owner\\..\\evil":      "",
		"/\x7f/evil.com":        "",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}
