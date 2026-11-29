package server

import (
	"fmt"
	"image/png"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// The tables page shows smaller QR previews, and a QR the browser already has comes back as
// 304 Not Modified without being drawn again.
func TestTableQRPreviewAndETag(t *testing.T) {
	a, srv := testApp(t)
	c := newTClient(t, srv)
	c.do("POST", "/login", url.Values{"phone": {"01700000000"}, "password": {"demo1234"}})
	var id int64
	if err := a.db.QueryRow(`SELECT id FROM tables ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if page := c.get("/owner/tables"); !strings.Contains(page, fmt.Sprintf("/owner/tables/%d/qr.png?size=preview", id)) {
		t.Fatal("tables page does not ask for the preview size")
	}

	get := func(path, etag string) *http.Response {
		req, _ := http.NewRequest("GET", c.url+path, nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		resp, err := c.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	size := func(path string) (int, string) {
		resp := get(path, "")
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", path, resp.StatusCode)
		}
		img, err := png.Decode(resp.Body)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		return img.Bounds().Dx(), resp.Header.Get("ETag")
	}

	base := fmt.Sprintf("/owner/tables/%d/qr.png", id)
	full, fullTag := size(base)
	small, smallTag := size(base + "?size=preview")
	if full != qrPrintSize || small != qrPreviewSize {
		t.Errorf("sizes %d and %d, want %d and %d", full, small, qrPrintSize, qrPreviewSize)
	}
	if fullTag == "" || smallTag == "" || fullTag == smallTag {
		t.Fatalf("ETags %q and %q: want two different ones", fullTag, smallTag)
	}
	resp := get(base+"?size=preview", smallTag)
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("same ETag: %d, want 304", resp.StatusCode)
	}

	// A new QR changes the link, so the old ETag no longer matches.
	c.post(fmt.Sprintf("/owner/tables/%d/newqr", id), url.Values{})
	resp = get(base+"?size=preview", smallTag)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("after a new QR: %d, want 200", resp.StatusCode)
	}
}
