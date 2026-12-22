package server

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"

	"bosho/internal/database"
	"bosho/internal/i18n"
)

// Dish and category names in several languages (migration 0015). English is on the row itself
// (name_en, desc_en) and is what every language falls back to; the other languages the owner
// typed are in menu_item_texts and menu_category_texts, read into a Names map.

// Names are a name (or a description) in the languages other than English, by language code:
// {"bn": "কাচ্চি বিরিয়ানি"}. Empty values are left out.
type Names map[string]string

// Scan reads Names from a JSON object (a jsonb column or jsonb_object_agg).
func (n *Names) Scan(v any) error {
	*n = Names{}
	var b []byte
	switch v := v.(type) {
	case nil:
		return nil
	case []byte:
		b = v
	case string:
		b = []byte(v)
	default:
		return fmt.Errorf("names: cannot read %T", v)
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, n)
}

// Value writes Names as a JSON object, for a jsonb column.
func (n Names) Value() (driver.Value, error) {
	clean := map[string]string{}
	for l, s := range n {
		if s != "" && l != i18n.Default {
			clean[l] = s
		}
	}
	b, err := json.Marshal(clean)
	return string(b), err
}

// In is the name a reader of lang sees: theirs when the owner typed one, else English, else the
// first other language that has one (a dish named only in Bangla).
func (n Names) In(lang, en string) string {
	if s := n[lang]; s != "" && lang != i18n.Default {
		return s
	}
	if en != "" {
		return en
	}
	for _, l := range i18n.Langs {
		if s := n[l]; s != "" {
			return s
		}
	}
	return ""
}

// Alt is the second name shown under the main one: English for a reader of another language, the
// first other language's for an English reader; "" when it would repeat the main name.
func (n Names) Alt(lang, en string) string {
	main := n.In(lang, en)
	if lang != i18n.Default {
		if en != main {
			return en
		}
		return ""
	}
	for _, l := range i18n.Langs {
		if s := n[l]; s != "" && s != main {
			return s
		}
	}
	return ""
}

// all is every name in lower case, for searching the menu in any language.
func (n Names) all(en string) string {
	parts := []string{strings.ToLower(en)}
	for _, l := range i18n.Langs {
		if s := n[l]; s != "" {
			parts = append(parts, strings.ToLower(s))
		}
	}
	return strings.Join(parts, " ")
}

// Name, AltName and Desc for templates: {{.Name $.Lang}}.
func (i Item) Name(lang string) string    { return i.Names.In(lang, i.NameEn) }
func (i Item) AltName(lang string) string { return i.Names.Alt(lang, i.NameEn) }
func (i Item) Desc(lang string) string    { return i.Descs.In(lang, i.DescEn) }

// Search is everything a guest may type to find the dish, in every language.
func (i Item) Search() string { return i.Names.all(i.NameEn) + " " + i.Descs.all(i.DescEn) }

// Words are all of a dish's (or category's) names in lower case, for dishart to guess a picture
// from: {{dishart .Words $c.Words}}.
func (i Item) Words() string { return i.Names.all(i.NameEn) }
func (c Cat) Words() string  { return c.Names.all(c.NameEn) }

func (c Cat) Name(lang string) string      { return c.Names.In(lang, c.NameEn) }
func (c Cat) AltName(lang string) string   { return c.Names.Alt(lang, c.NameEn) }
func (l OItem) Name(lang string) string    { return l.Names.In(lang, l.NameEn) }
func (l BillLine) Name(lang string) string { return l.Names.In(lang, l.NameEn) }

// namesJSON is the SQL for a dish's other-language names as a JSON object, for the menu_items row
// called alias ("menu_items", "m").
func namesJSON(alias string) string {
	return `COALESCE((SELECT jsonb_object_agg(x.lang,x.name) FROM menu_item_texts x WHERE x.item_id=` + alias + `.id AND x.name<>''),'{}')`
}

// descsJSON is namesJSON for the descriptions.
func descsJSON(alias string) string {
	return `COALESCE((SELECT jsonb_object_agg(x.lang,x.description) FROM menu_item_texts x WHERE x.item_id=` + alias + `.id AND x.description<>''),'{}')`
}

// catNamesJSON is namesJSON for a category (alias "menu_categories", "c").
func catNamesJSON(alias string) string {
	return `COALESCE((SELECT jsonb_object_agg(x.lang,x.name) FROM menu_category_texts x WHERE x.category_id=` + alias + `.id AND x.name<>''),'{}')`
}

// orderNameSQL is an order line's name for reports and the activity log, in English or, for a dish
// without an English name, the first other name (alias "i" is order_items).
const orderNameSQL = `COALESCE(NULLIF(i.name_en,''),(SELECT v FROM jsonb_each_text(i.names) AS e(k,v) WHERE v<>'' ORDER BY k LIMIT 1),'')`

// saveItemTexts replaces a dish's names and descriptions in langs (the restaurant's languages
// other than English): a language whose name and description are both empty loses its row.
func saveItemTexts(q database.Querier, itemID int64, names, descs Names, langs []string) error {
	for _, l := range langs {
		if l == i18n.Default {
			continue
		}
		if err := exec(q, `DELETE FROM menu_item_texts WHERE item_id=? AND lang=?`, itemID, l); err != nil {
			return err
		}
		if names[l] == "" && descs[l] == "" {
			continue
		}
		if err := exec(q, `INSERT INTO menu_item_texts(item_id,lang,name,description) VALUES(?,?,?,?)`, itemID, l, names[l], descs[l]); err != nil {
			return err
		}
	}
	return nil
}

// saveCatTexts is saveItemTexts for a category's names.
func saveCatTexts(q database.Querier, catID int64, names Names, langs []string) error {
	for _, l := range langs {
		if l == i18n.Default {
			continue
		}
		if err := exec(q, `DELETE FROM menu_category_texts WHERE category_id=? AND lang=?`, catID, l); err != nil {
			return err
		}
		if names[l] == "" {
			continue
		}
		if err := exec(q, `INSERT INTO menu_category_texts(category_id,lang,name) VALUES(?,?,?)`, catID, l, names[l]); err != nil {
			return err
		}
	}
	return nil
}

// nameHints are the example names in a dish or category name field, in that field's language.
var nameHints = map[string]map[string]string{
	"en": {"cat": "Biryani", "dish": "Kacchi Biryani", "desc": "Mutton, potato and fragrant rice"},
	"bn": {"cat": "বিরিয়ানি", "dish": "কাচ্চি বিরিয়ানি", "desc": "খাসির মাংস, আলু ও সুগন্ধি চাল"},
	"hi": {"cat": "बिरयानी", "dish": "मटन बिरयानी", "desc": "मटन, आलू और खुशबूदार चावल"},
	"ar": {"cat": "برياني", "dish": "برياني لحم", "desc": "لحم ضأن وبطاطس وأرز معطّر"},
}

// nameHint is the example for a name field: {{namehint "bn" "dish"}}.
func nameHint(lang, field string) string { return nameHints[lang][field] }

// otherLangs are a restaurant's languages other than English, the ones its owner gives dish names in.
func otherLangs(langs []string) []string {
	var out []string
	for _, l := range langs {
		if l != i18n.Default {
			out = append(out, l)
		}
	}
	return out
}

func (c cartRow) Name(lang string) string   { return c.Names.In(lang, c.NameEn) }
func (c changeRow) Name(lang string) string { return c.Names.In(lang, c.NameEn) }
