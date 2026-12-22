// Package geo finds the country of an IP address in DB-IP's free country database
// (dbip-country-lite.mmdb.gz: "IP to Country Lite" by DB-IP, https://db-ip.com, CC BY 4.0).
// The file is built into the app, so a lookup never calls an outside service. It is unpacked
// into memory (about 8 MB) the first time it is needed. Refresh it monthly with "make geoip".
package geo

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"log/slog"
	"net"
	"sync"

	"github.com/oschwald/maxminddb-golang"
)

//go:embed dbip-country-lite.mmdb.gz
var packed []byte

var (
	once sync.Once
	db   *maxminddb.Reader
)

func open() {
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err == nil {
		var raw []byte
		if raw, err = io.ReadAll(z); err == nil {
			db, err = maxminddb.FromBytes(raw)
		}
	}
	if err != nil {
		slog.Error("geo: the country database is unreadable; every visitor counts as from an unknown country", "err", err)
		db = nil
	}
}

// Country is the two-letter country code (ISO 3166-1, "BD") of an IP address, or "" when the
// address is private, unknown or not an address at all.
func Country(ip string) string {
	addr := net.ParseIP(ip)
	if addr == nil || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsUnspecified() {
		return ""
	}
	once.Do(open)
	if db == nil {
		return ""
	}
	var rec struct {
		Country struct {
			ISOCode string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := db.Lookup(addr, &rec); err != nil {
		return ""
	}
	return rec.Country.ISOCode
}
