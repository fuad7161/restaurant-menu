package server

import (
	"html/template"
	"net/http"
	"net/url"

	"bosho/internal/i18n"
)

// The public pages' languages. The home page exists in every language of the registry: / is
// English, /bn, /hi and /ar the others; they link to each other with hreflang and are all in the
// sitemap. Which of them the language menu offers depends on the visitor's country, but every
// page is always there for everyone: search engines crawl from the US and must reach them all.

// homePath is the home page in a language: "/" for English, "/bn" for Bangla.
func homePath(lang string) string {
	if lang == i18n.Default || !i18n.Supported(lang) {
		return "/"
	}
	return "/" + lang
}

// homeTexts are the home page texts of every language with English filled in for any key a
// language lacks (seo_test.go checks that none does).
var homeTexts = func() map[string]map[string]template.HTML {
	out := map[string]map[string]template.HTML{}
	for _, l := range i18n.Langs {
		m := map[string]template.HTML{}
		for k, v := range homeText["en"] {
			m[k] = v
		}
		for k, v := range homeText[l] {
			m[k] = v
		}
		out[l] = m
	}
	return out
}()

// homeT is the home page's text in lang (English for an unknown language).
func homeT(lang string) map[string]template.HTML {
	if m, ok := homeTexts[lang]; ok {
		return m
	}
	return homeTexts["en"]
}

// homeFAQIn is the home page's questions and answers in lang, English when it has none.
func homeFAQIn(lang string) []faqItem {
	if f, ok := homeFAQ[lang]; ok {
		return f
	}
	return homeFAQ["en"]
}

// Alt is one language version of a page, for <link rel="alternate" hreflang> and the sitemap.
type Alt struct{ Lang, Href string }

// homeAlts are the home page in every language, as absolute addresses.
func homeAlts(base string) []Alt {
	var out []Alt
	for _, l := range i18n.Langs {
		out = append(out, Alt{l, base + homePath(l)})
	}
	return out
}

// LangLink is one entry of a public page's language menu.
// LangLink is one language in the public pages' language switch: Short is what a phone shows
// ("EN", "বাং"), Cur marks the page's own language.
type LangLink struct {
	Lang, Name, Short, Href string
	Cur                     bool
}

// langShort are the languages' short labels for the switch on narrow screens.
var langShort = map[string]string{"en": "EN", "bn": "বাং", "hi": "हिं", "ar": "ع"}

// langLinks is the language switch of the public pages (home and blog): every language, in
// registry order, whatever the visitor's country, so anyone can read Bosho's public pages in any of
// them. The page's own language is marked Cur. hrefFor is the page in that language; a link sets
// the language cookie on the way, so the login and sign-up pages that follow are in it when the
// visitor's country offers it. (Pages after login keep the restaurant country's languages.)
func (a *App) langLinks(r *http.Request, cur string, hrefFor func(lang string) string) []LangLink {
	var out []LangLink
	for _, l := range i18n.Langs {
		out = append(out, LangLink{Lang: l, Name: i18n.Name(l), Short: langShort[l], Cur: l == cur,
			Href: "/lang?l=" + l + "&next=" + url.QueryEscape(hrefFor(l))})
	}
	return out
}
