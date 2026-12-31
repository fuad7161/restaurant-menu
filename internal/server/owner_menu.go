package server

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"bosho/internal/database"
	"bosho/internal/i18n"
	"bosho/internal/money"
)

func (a *App) ownerMenu(w http.ResponseWriter, r *http.Request, s *Staff) {
	// ?add=cat or ?add=dish opens that form; ?cat= preselects the dish's category.
	p := a.plan(s.R.BusinessID)
	a.render(w, r, "owner_menu", M{"Staff": s, "Page": "menu", "Cats": a.menu(s.R.ID),
		"Add": r.URL.Query().Get("add"), "AddCat": queryID(r, "cat"),
		"Plan": p, "PlanEnd": a.planDay(p.Until), "Err": clean(r.URL.Query().Get("err"), 300)})
}

func (a *App) catCreate(w http.ResponseWriter, r *http.Request, s *Staff) {
	en, names := clean(r.FormValue("name_en"), 60), formNames(r, "name_", 60, s.R.Langs())
	if en != "" || len(names) > 0 {
		err := a.inTx(func(q database.Querier) error {
			id, err := database.InsertID(q, `INSERT INTO menu_categories(restaurant_id,name_en,sort_order) VALUES(?,?,(SELECT COALESCE(MAX(sort_order),0)+1 FROM menu_categories WHERE restaurant_id=?))`,
				s.R.ID, en, s.R.ID)
			if err != nil {
				return err
			}
			return saveCatTexts(q, id, names, s.R.Langs())
		})
		if err != nil {
			serverError(w, err)
			return
		}
	}
	back(w, r, "/owner/menu")
}

func (a *App) catDelete(w http.ResponseWriter, r *http.Request, s *Staff) {
	id := pathID(r, "id")
	// Only an empty category can be removed; items in old bills keep pointing at their category.
	a.db.Exec(`DELETE FROM menu_categories WHERE id=? AND restaurant_id=? AND NOT EXISTS (SELECT 1 FROM menu_items WHERE category_id=?)`, id, s.R.ID, id)
	back(w, r, "/owner/menu")
}

// savePhoto stores an uploaded JPEG, PNG or WebP from the form field in object storage
// and returns its name ("" when no usable file was sent). Logos and payment QRs are kept as uploaded (logos may be
// transparent and are drawn into QR codes, and a payment QR must stay sharp); dish photos are resized (see storage.SaveDish).
func (a *App) savePhoto(r *http.Request, field string) string {
	f, _, err := r.FormFile(field)
	if err != nil {
		return ""
	}
	defer f.Close()
	if a.photos == nil { // no photo storage set up
		return ""
	}
	save := a.photos.SaveDish
	if field == "logo" || strings.HasPrefix(field, "qr_") {
		save = a.photos.Save
	}
	name, err := save(r.Context(), f)
	if err != nil {
		log.Println("photo upload:", err)
		return ""
	}
	return name
}

type dishForm struct {
	cat          int64
	en, descEn   string
	names, descs Names // in the restaurant's other languages
	price        int64
	prep         int
}

// named is whether the dish has a name in some language.
func (d dishForm) named() bool { return d.en != "" || len(d.names) > 0 }

// formNames reads the fields prefix+lang ("name_bn", "desc_ar") of the languages other than English.
func formNames(r *http.Request, prefix string, max int, langs []string) Names {
	n := Names{}
	for _, l := range langs {
		if v := clean(r.FormValue(prefix+l), max); v != "" && l != i18n.Default {
			n[l] = v
		}
	}
	return n
}

func itemForm(r *http.Request, langs []string) dishForm {
	var d dishForm
	d.cat, _ = strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	d.en, d.descEn = clean(r.FormValue("name_en"), 80), clean(r.FormValue("desc_en"), 300)
	d.names, d.descs = formNames(r, "name_", 80, langs), formNames(r, "desc_", 300, langs)
	d.price = money.Parse(r.FormValue("price"))
	d.prep, _ = strconv.Atoi(r.FormValue("prep_minutes"))
	if d.prep < 1 || d.prep > 240 {
		d.prep = 15
	}
	return d
}

// tagsForm keeps only known tags, in their fixed order, and at most one spice level.
func tagsForm(r *http.Request) string {
	var out []string
	spice := r.FormValue("spice")
	for _, t := range dishTags {
		if strings.HasPrefix(t, "spicy") {
			if t == spice {
				out = append(out, t)
			}
		} else if r.FormValue("tag_"+t) == "1" {
			out = append(out, t)
		}
	}
	return strings.Join(out, ",")
}

func (a *App) ownsCategory(rid, cat int64) bool {
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM menu_categories WHERE id=? AND restaurant_id=?`, cat, rid).Scan(&n)
	return n == 1
}

func (a *App) itemCreate(w http.ResponseWriter, r *http.Request, s *Staff) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	r.ParseMultipartForm(6 << 20)
	d := itemForm(r, s.R.Langs())
	if !d.named() || !a.ownsCategory(s.R.ID, d.cat) {
		back(w, r, "/owner/menu")
		return
	}
	// The plan's dish limit: checked first so a full menu doesn't upload a photo for nothing, then
	// again with the business locked, so two dishes added at once can't both take the last place.
	if p := a.plan(s.R.BusinessID); p.Full() {
		back(w, r, "/owner/menu?err="+urlQuery(dishLimitMsg(s.Lang, p, 1)))
		return
	}
	photo := a.savePhoto(r, "photo")
	var full BizPlan
	err := a.inTx(func(q database.Querier) error {
		p, err := bizPlan(q, s.R.BusinessID, true)
		if err != nil {
			return err
		}
		if p.Full() {
			full = p
			return nil
		}
		id, err := database.InsertID(q, `INSERT INTO menu_items(restaurant_id,category_id,name_en,desc_en,price,photo,prep_minutes) VALUES(?,?,?,?,?,?,?)`,
			s.R.ID, d.cat, d.en, d.descEn, d.price, photo, d.prep)
		if err != nil {
			return err
		}
		return saveItemTexts(q, id, d.names, d.descs, s.R.Langs())
	})
	if err != nil {
		serverError(w, err)
		return
	}
	if full.Full() {
		back(w, r, "/owner/menu?err="+urlQuery(dishLimitMsg(s.Lang, full, 1)))
		return
	}
	back(w, r, "/owner/menu")
}

func (a *App) itemEdit(w http.ResponseWriter, r *http.Request, s *Staff) {
	it, ok := a.item(s.R.ID, pathID(r, "id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	a.render(w, r, "owner_item", M{"Staff": s, "Page": "menu", "It": it, "Cats": a.menu(s.R.ID),
		"AllGroups": a.optionGroups(it.ID), "Saved": r.URL.Query().Get("saved") != ""})
}

func (a *App) itemUpdate(w http.ResponseWriter, r *http.Request, s *Staff) {
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	r.ParseMultipartForm(6 << 20)
	id := pathID(r, "id")
	d := itemForm(r, s.R.Langs())
	old, found := a.item(s.R.ID, id)
	if found && d.named() && a.ownsCategory(s.R.ID, d.cat) {
		if old.Price != d.price {
			a.audit(s.R.ID, s.Name, "price changed", fmt.Sprintf("%s: %s → %s", old.Name(i18n.Default), money.Format(old.Price), money.Format(d.price)))
		}
		err := a.inTx(func(q database.Querier) error {
			if err := exec(q, `UPDATE menu_items SET category_id=?,name_en=?,desc_en=?,price=?,prep_minutes=?,tags=?,featured=? WHERE id=? AND restaurant_id=?`,
				d.cat, d.en, d.descEn, d.price, d.prep, tagsForm(r), r.FormValue("featured") == "1", id, s.R.ID); err != nil {
				return err
			}
			return saveItemTexts(q, id, d.names, d.descs, s.R.Langs())
		})
		if err != nil {
			serverError(w, err)
			return
		}
		if photo := a.savePhoto(r, "photo"); photo != "" {
			a.db.Exec(`UPDATE menu_items SET photo=? WHERE id=? AND restaurant_id=?`, photo, id, s.R.ID)
		}
	}
	back(w, r, "/owner/menu")
}

func (a *App) itemDelete(w http.ResponseWriter, r *http.Request, s *Staff) {
	id := pathID(r, "id")
	if it, ok := a.item(s.R.ID, id); ok {
		a.audit(s.R.ID, s.Name, "dish deleted", fmt.Sprintf("%s (%s)", it.Name(i18n.Default), money.Format(it.Price)))
	}
	a.db.Exec(`UPDATE menu_items SET deleted=TRUE, is_available=FALSE WHERE id=? AND restaurant_id=?`, id, s.R.ID)
	a.db.Exec(`DELETE FROM cart_items WHERE menu_item_id=? AND EXISTS (SELECT 1 FROM menu_items WHERE id=? AND restaurant_id=?)`, id, id, s.R.ID)
	back(w, r, "/owner/menu")
}

func (a *App) optCreate(w http.ResponseWriter, r *http.Request, s *Staff) {
	id := pathID(r, "id")
	name := clean(r.FormValue("name"), 40)
	if _, ok := a.item(s.R.ID, id); ok && name != "" {
		// group 0 = a free extra; any other group must belong to this dish
		var group any
		if g, _ := strconv.ParseInt(r.FormValue("group_id"), 10, 64); g > 0 {
			var n int
			a.db.QueryRow(`SELECT COUNT(*) FROM option_groups WHERE id=? AND menu_item_id=?`, g, id).Scan(&n)
			if n == 1 {
				group = g
			}
		}
		a.db.Exec(`INSERT INTO item_options(menu_item_id,name,extra_price,group_id) VALUES(?,?,?,?)`, id, name, money.Parse(r.FormValue("extra")), group)
	}
	back(w, r, "/owner/items/"+strconv.FormatInt(id, 10)+"#options")
}

// groupRule turns the form's "rule" choice into minimum and maximum choices.
// one = exactly one (required), upto = up to N (optional), any = any number (optional).
func groupRule(r *http.Request) (minC, maxC int) {
	n, _ := strconv.Atoi(r.FormValue("max"))
	n = max(1, min(n, 20))
	switch r.FormValue("rule") {
	case "one":
		return 1, 1
	case "upto":
		return 0, n
	}
	return 0, 0
}

func (a *App) groupCreate(w http.ResponseWriter, r *http.Request, s *Staff) {
	id := pathID(r, "id")
	name := clean(r.FormValue("name"), 40)
	if _, ok := a.item(s.R.ID, id); ok && name != "" {
		minC, maxC := groupRule(r)
		a.db.Exec(`INSERT INTO option_groups(menu_item_id,name,min_choices,max_choices) VALUES(?,?,?,?)`, id, name, minC, maxC)
	}
	back(w, r, "/owner/items/"+strconv.FormatInt(id, 10)+"#options")
}

// groupDelete removes a group; its options stay on the dish as free extras.
func (a *App) groupDelete(w http.ResponseWriter, r *http.Request, s *Staff) {
	var itemID int64
	id := pathID(r, "id")
	a.db.QueryRow(`SELECT g.menu_item_id FROM option_groups g JOIN menu_items m ON m.id=g.menu_item_id WHERE g.id=? AND m.restaurant_id=?`, id, s.R.ID).Scan(&itemID)
	if itemID == 0 {
		http.NotFound(w, r)
		return
	}
	if err := a.inTx(func(q database.Querier) error {
		if err := exec(q, `UPDATE item_options SET group_id=NULL WHERE group_id=?`, id); err != nil {
			return err
		}
		return exec(q, `DELETE FROM option_groups WHERE id=?`, id)
	}); err != nil {
		log.Println("delete option group:", err)
	}
	back(w, r, "/owner/items/"+strconv.FormatInt(itemID, 10)+"#options")
}

func (a *App) optDelete(w http.ResponseWriter, r *http.Request, s *Staff) {
	var itemID int64
	id := pathID(r, "id")
	a.db.QueryRow(`SELECT o.menu_item_id FROM item_options o JOIN menu_items m ON m.id=o.menu_item_id WHERE o.id=? AND m.restaurant_id=?`, id, s.R.ID).Scan(&itemID)
	if itemID == 0 {
		http.NotFound(w, r)
		return
	}
	a.db.Exec(`DELETE FROM item_options WHERE id=?`, id)
	back(w, r, "/owner/items/"+strconv.FormatInt(itemID, 10)+"#options")
}
