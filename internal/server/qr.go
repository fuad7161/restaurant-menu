package server

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"bosho/internal/qrmark"
)

// QR images are drawn once per (link, logo, colour, name, size) and kept in memory: the tables
// page and the print sheet ask for every table at once. Drawing one takes a noticeable moment on a
// small server, so the browser also gets an ETag (qrETag) and asks "still the same?" next time.
var qrCache = struct {
	sync.Mutex
	m map[string][]byte
}{m: map[string][]byte{}}

// QR sizes in pixels: the full size prints sharp; the tables page shows a smaller copy, which is
// about three times quicker to draw and still sharp on a phone's screen.
const (
	qrPrintSize   = 640
	qrPreviewSize = 480
)

func qrKey(rest Restaurant, link string, size int) string {
	return strings.Join([]string{link, rest.Logo, rest.Color, rest.Name, strconv.Itoa(size)}, "\x00")
}

// qrETag names one drawing of a QR: it changes when the link, logo, colour, name or size does.
func qrETag(rest Restaurant, link string, size int) string {
	h := sha256.Sum256([]byte(qrKey(rest, link, size)))
	return `"` + hex.EncodeToString(h[:12]) + `"`
}

// qrImage is the PNG QR code for link with the restaurant's logo, or its first letter on the
// brand colour, in the middle. complete is false when the logo could not be read just now and
// the letter stands in: that image is neither kept nor given an ETag, so the next request retries.
func (a *App) qrImage(r *http.Request, rest Restaurant, link string, size int) (png []byte, complete bool, err error) {
	key := qrKey(rest, link, size)
	qrCache.Lock()
	png, ok := qrCache.m[key]
	qrCache.Unlock()
	if ok {
		return png, true, nil
	}

	brand := color.RGBA{0x8f, 0x1d, 0x21, 0xff} // DefaultColor
	if c, ok := parseHex(rest.Color); ok {
		brand = color.RGBA{uint8(c.r), uint8(c.g), uint8(c.b), 0xff}
	}
	logo := a.qrLogo(r.Context(), rest.Logo)
	png, err = qrmark.Render(link, size, logo, initial(rest.Name), brand)
	if err != nil {
		return nil, false, err
	}
	if rest.Logo != "" && logo == nil {
		return png, false, nil
	}
	qrCache.Lock()
	if len(qrCache.m) > 500 { // old links, logos and colours pile up; start over now and then
		qrCache.m = map[string][]byte{}
	}
	qrCache.m[key] = png
	qrCache.Unlock()
	return png, true, nil
}

// Decoded logos, by file name. A new logo gets a new file name, so an entry never goes stale; the
// tables page asks for every QR at once, and singleflight lets them share one download.
var (
	logoCache = struct {
		sync.Mutex
		m map[string]image.Image
	}{m: map[string]image.Image{}}
	logoFetch singleflight.Group
)

// qrLogo fetches and decodes the logo. Without one, or on any failure, it returns nil and the QR
// shows the letter instead (a failure is not cached, so the next QR tries again).
func (a *App) qrLogo(ctx context.Context, name string) image.Image {
	if name == "" || a.photos == nil {
		return nil
	}
	logoCache.Lock()
	img, ok := logoCache.m[name]
	logoCache.Unlock()
	if ok {
		return img
	}
	v, _, _ := logoFetch.Do(name, func() (any, error) {
		img := a.fetchLogo(context.WithoutCancel(ctx), name) // shared: one request going away must not cancel it for the rest
		if img != nil {
			logoCache.Lock()
			if len(logoCache.m) > 50 {
				logoCache.m = map[string]image.Image{}
			}
			logoCache.m[name] = img
			logoCache.Unlock()
		}
		return img, nil
	})
	img, _ = v.(image.Image)
	return img
}

func (a *App) fetchLogo(ctx context.Context, name string) image.Image {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	data, err := a.photos.Read(ctx, name)
	if err != nil {
		log.Println("qr logo:", err)
		return nil
	}
	img, err := qrmark.DecodeLogo(data)
	if err != nil {
		log.Println("qr logo:", err)
		return nil
	}
	return img
}
