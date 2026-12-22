package server

import (
	"html/template"
	"net/http"
	"net/url"
	"slices"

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
type LangLink struct{ Lang, Name, Href string }

// langLinks are the other languages a public page in cur offers this visitor: those of their
// country, plus cur itself so a visitor who arrived on /hi from elsewhere can still go back to
// English. hrefFor is the page in that language. The link sets the language cookie on the way, so
// the login and sign-up pages that follow are in it too. Empty when the visitor's country has
// only English and the page is English: no menu.
func (a *App) langLinks(r *http.Request, cur string, hrefFor func(lang string) string) []LangLink {
	offer := a.visitorLangs(r)
	if !slices.Contains(offer, cur) {
		offer = append(offer, cur)
	}
	var out []LangLink
	for _, l := range i18n.Langs { // registry order
		if l == cur || !slices.Contains(offer, l) {
			continue
		}
		out = append(out, LangLink{l, i18n.Name(l), "/lang?l=" + l + "&next=" + url.QueryEscape(hrefFor(l))})
	}
	return out
}
