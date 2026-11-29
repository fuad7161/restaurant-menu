package server

import (
	"io/fs"
	"net/http"
	"regexp"
	"sync"

	"bosho/internal/qrmark"
)

// The browser-tab icon: a restaurant with a logo gets its logo in a circle (on its staff pages and
// its guests' pages); everything else, and any logo that cannot be read, gets Bosho's red ব
// (static/img/favicon.ico and favicon-64.png). See the "icons" template.

const tabIconSize = 64

// uploadName matches the names storage.Save gives (random hex, maybe "-l"/"-s", an image type).
var uploadName = regexp.MustCompile(`^[0-9a-f]{8,64}(-[ls])?\.(jpg|png|webp)$`)

// tabIcons keeps each logo's icon: a new logo gets a new file name, so an entry never goes stale.
var tabIcons = struct {
	sync.Mutex
	m map[string][]byte
}{m: map[string][]byte{}}

// logoIcon serves GET /icon/{name}: the logo upload {name} as a round 64 px PNG.
func (a *App) logoIcon(static fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		tabIcons.Lock()
		png, ok := tabIcons.m[name]
		tabIcons.Unlock()
		if !ok && uploadName.MatchString(name) {
			if logo := a.qrLogo(r.Context(), name); logo != nil {
				if b, err := qrmark.RoundIcon(logo, tabIconSize); err == nil {
					png, ok = b, true
					tabIcons.Lock()
					if len(tabIcons.m) > 200 {
						tabIcons.m = map[string][]byte{}
					}
					tabIcons.m[name] = png
					tabIcons.Unlock()
				}
			}
		}
		if !ok { // not a logo, or it cannot be read just now: the ব icon, and ask again next time
			w.Header().Set("Cache-Control", "no-store")
			http.ServeFileFS(w, r, static, "img/favicon-64.png")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // the name changes with the logo
		w.Write(png)
	}
}
