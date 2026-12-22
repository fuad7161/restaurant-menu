package server

import (
	"context"
	"embed"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"

	"bosho/internal/database"
)

// demoPhotoFiles holds the sample dishes' photos (public domain, see demophotos/CREDITS.md).
//
//go:embed demophotos/*.jpg
var demoPhotoFiles embed.FS

// The sample shops (DEMO=1). Every owner logs in with the password demo1234.
type demoItem struct {
	bn, en         string
	price          int64 // poisha
	prep           int   // minutes
	descBn, descEn string
	tags           string // as menu_items.tags: chef, new, veg, spicy1..3
	featured       bool
	photo          string // file in demophotos, without .jpg; empty = the bundled drawing
	opts           []Opt
}

type demoCat struct {
	bn, en string
	items  []demoItem
}

type demoShop struct {
	name, slug     string
	color, tagline string
	vat, service   int
	owner          string // the owner's phone
	tables         string // QR tokens are this prefix plus 1..4
	cats           []demoCat
}

var demoKitchen = demoShop{
	name: "Demo Kitchen", slug: "demo", color: "#8f1d21", vat: 5, service: 10,
	owner: "01700000000", tables: "demo-table-",
	cats: []demoCat{
		{"বিরিয়ানি", "Biryani", []demoItem{
			{bn: "কাচ্চি বিরিয়ানি", en: "Kacchi Biryani", price: 32000, prep: 15, photo: "kacchi-biryani",
				opts: []Opt{{Name: "Extra meat", Extra: 12000}, {Name: "Less spicy"}}},
			{bn: "চিকেন বিরিয়ানি", en: "Chicken Biryani", price: 22000, prep: 12, photo: "chicken-biryani"},
			{bn: "তেহারি", en: "Tehari", price: 18000, prep: 10, photo: "tehari"}}},
		{"কাবাব", "Kebab", []demoItem{
			{bn: "শিক কাবাব", en: "Seekh Kebab", price: 16000, prep: 20, photo: "seekh-kebab"},
			{bn: "চিকেন টিক্কা", en: "Chicken Tikka", price: 19000, prep: 20, photo: "chicken-tikka"}}},
		{"পানীয়", "Drinks", []demoItem{
			{bn: "বোরহানি", en: "Borhani", price: 6000, prep: 3},
			{bn: "লাচ্ছি", en: "Lassi", price: 8000, prep: 5, photo: "lassi", opts: []Opt{{Name: "Large", Extra: 3000}}},
			{bn: "পানি", en: "Water", price: 2000, prep: 1, photo: "water"}}},
		{"মিষ্টি", "Dessert", []demoItem{
			{bn: "ফিরনি", en: "Firni", price: 7000, prep: 3}}},
	},
}

var demoCafe = demoShop{
	name: "Demo Café", slug: "demo-cafe", color: "#6f4e37", tagline: "Coffee, cakes and a quiet corner", vat: 5,
	owner: "01700000010", tables: "demo-cafe-",
	cats: []demoCat{
		{"কফি", "Coffee", []demoItem{
			{bn: "এসপ্রেসো", en: "Espresso", price: 18000, prep: 3, photo: "espresso",
				descBn: "ঘন, কড়া এক শট কফি।", descEn: "A short, strong shot of coffee."},
			{bn: "আমেরিকানো", en: "Americano", price: 22000, prep: 4, photo: "americano",
				descBn: "গরম পানিতে মেশানো এসপ্রেসো।", descEn: "Espresso topped up with hot water.",
				opts: []Opt{{Name: "Extra shot", Extra: 5000}}},
			{bn: "ক্যাপুচিনো", en: "Cappuccino", price: 26000, prep: 5, photo: "cappuccino", featured: true,
				descBn: "এসপ্রেসো, গরম দুধ আর ঘন ফেনা।", descEn: "Espresso with steamed milk and thick foam.",
				opts: []Opt{{Name: "Large", Extra: 6000}, {Name: "Extra shot", Extra: 5000}}},
			{bn: "ক্যাফে লাতে", en: "Café Latte", price: 28000, prep: 5, photo: "latte",
				descBn: "নরম, দুধে ভরা কফি।", descEn: "A smooth, milky coffee.",
				opts: []Opt{{Name: "Large", Extra: 6000}, {Name: "Vanilla syrup", Extra: 4000}}}}},
		{"ঠান্ডা ও চকলেট", "Cold & Chocolate", []demoItem{
			{bn: "আইসড কফি", en: "Iced Coffee", price: 30000, prep: 5, photo: "iced-coffee", featured: true, tags: "new",
				descBn: "বরফ, দুধ আর ঠান্ডা কফি।", descEn: "Cold coffee with milk over ice."},
			{bn: "হট চকলেট", en: "Hot Chocolate", price: 28000, prep: 5, photo: "hot-chocolate",
				descBn: "মার্শমেলো দেওয়া ঘন হট চকলেট।", descEn: "Rich hot chocolate with marshmallows."}}},
		{"বেকারি ও ডেজার্ট", "Bakery & Desserts", []demoItem{
			{bn: "বাটার ক্রোয়াসাঁ", en: "Butter Croissant", price: 22000, prep: 3, photo: "croissant", tags: "veg",
				descBn: "মচমচে, মাখনের ক্রোয়াসাঁ। জ্যামের সাথে।", descEn: "Flaky butter croissant, served with jam."},
			{bn: "চকলেট ব্রাউনি", en: "Chocolate Brownie", price: 20000, prep: 2, photo: "brownie", tags: "veg",
				descBn: "আখরোট দেওয়া নরম ব্রাউনি।", descEn: "Fudgy brownie with walnuts."},
			{bn: "বেরি চিজকেক", en: "Berry Cheesecake", price: 35000, prep: 2, photo: "cheesecake", tags: "chef",
				descBn: "ক্রিমি চিজকেক, উপরে বেরি।", descEn: "Creamy cheesecake topped with berries."},
			{bn: "চকলেট চিপ কুকিজ (৩টি)", en: "Chocolate Chip Cookies (3)", price: 18000, prep: 2, photo: "cookies", tags: "veg",
				descBn: "আজকের বানানো তিনটি কুকি।", descEn: "Three cookies, baked today."}}},
	},
}

var demoFastFood = demoShop{
	name: "Demo Burger House", slug: "demo-fastfood", color: "#d62828", tagline: "Burgers, fried chicken and shakes", vat: 5,
	owner: "01700000020", tables: "demo-fastfood-",
	cats: []demoCat{
		{"বার্গার", "Burgers", []demoItem{
			{bn: "ক্লাসিক বিফ বার্গার", en: "Classic Beef Burger", price: 35000, prep: 12, photo: "beef-burger", featured: true, tags: "chef",
				descBn: "গরুর মাংসের প্যাটি, পেঁয়াজ, লেটুস আর আমাদের সস।", descEn: "Beef patty, onion, lettuce and our house sauce.",
				opts: []Opt{{Name: "Extra cheese", Extra: 5000}, {Name: "Double patty", Extra: 15000}}},
			{bn: "ক্রিসপি চিকেন বার্গার", en: "Crispy Chicken Burger", price: 28000, prep: 10, photo: "chicken-burger",
				descBn: "মচমচে ভাজা মুরগি, টমেটো আর লেটুস।", descEn: "Crispy fried chicken, tomato and lettuce.",
				opts: []Opt{{Name: "Extra cheese", Extra: 5000}}}}},
		{"চিকেন", "Chicken", []demoItem{
			{bn: "ফ্রাইড চিকেন (২ পিস)", en: "Fried Chicken (2 pcs)", price: 26000, prep: 12, photo: "fried-chicken",
				descBn: "মশলা মাখানো মচমচে ভাজা মুরগি।", descEn: "Spiced, crispy fried chicken."},
			{bn: "স্পাইসি চিকেন উইংস (৬ পিস)", en: "Spicy Chicken Wings (6 pcs)", price: 32000, prep: 15, photo: "chicken-wings", tags: "spicy2",
				descBn: "ঝাল সসে মাখানো উইংস।", descEn: "Wings tossed in a hot sauce."}}},
		{"পিৎজা ও র‍্যাপ", "Pizza & Wraps", []demoItem{
			{bn: "পেপারনি পিৎজা (১০ ইঞ্চি)", en: "Pepperoni Pizza (10 in)", price: 75000, prep: 18, photo: "pizza", featured: true,
				descBn: "বিফ পেপারনি, অলিভ আর মোজারেলা।", descEn: "Beef pepperoni, olives and mozzarella."},
			{bn: "চিকেন শর্মা", en: "Chicken Shawarma", price: 22000, prep: 8, photo: "shawarma",
				descBn: "রুটিতে মোড়ানো মুরগি আর গার্লিক সস।", descEn: "Chicken and garlic sauce rolled in flatbread."}}},
		{"সাইড ও পানীয়", "Sides & Drinks", []demoItem{
			{bn: "ফ্রেঞ্চ ফ্রাই", en: "French Fries", price: 15000, prep: 6, photo: "fries", tags: "veg",
				opts: []Opt{{Name: "Large", Extra: 6000}}},
			{bn: "ক্যারামেল মিল্কশেক", en: "Caramel Milkshake", price: 25000, prep: 5, photo: "milkshake",
				descBn: "ক্যারামেল আর ক্রিম দেওয়া ঘন মিল্কশেক।", descEn: "Thick shake with caramel and cream."},
			{bn: "কোল্ড ড্রিংক", en: "Soft Drink", price: 6000, prep: 1, photo: "soft-drink"}}},
	},
}

// seedDemo creates the sample restaurant when the database is empty.
func (a *App) seedDemo() {
	var n int
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants`).Scan(&n)
	if n > 0 {
		return
	}
	a.seedShop(demoKitchen)
}

// seedDemoShops adds the sample coffee shop and fast food shop to a demo database (one that has the
// sample restaurant), each the first time it is missing.
func (a *App) seedDemoShops() {
	var demo int
	a.db.QueryRow(`SELECT COUNT(*) FROM restaurants WHERE slug='demo'`).Scan(&demo)
	if demo == 0 {
		return
	}
	for _, s := range []demoShop{demoCafe, demoFastFood} {
		var n int
		a.db.QueryRow(`SELECT COUNT(*) FROM restaurants WHERE slug=?`, s.slug).Scan(&n)
		if n == 0 {
			a.seedShop(s)
		}
	}
}

// seedShop creates one sample business: its branch, owner, four tables and menu (without photos;
// see seedDemoPhotos).
func (a *App) seedShop(s demoShop) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("demo1234"), bcrypt.DefaultCost)
	err := a.inTx(func(q database.Querier) error {
		bid, err := database.InsertID(q, `INSERT INTO businesses(name,brand_color,tagline,created_at) VALUES(?,?,?,?)`, s.name, s.color, s.tagline, now())
		if err != nil {
			return err
		}
		rid, err := database.InsertID(q, `INSERT INTO restaurants(business_id,name,slug,vat_percent,service_percent,created_at) VALUES(?,?,?,?,?,?)`,
			bid, s.name, s.slug, s.vat, s.service, now())
		if err != nil {
			return err
		}
		if err := exec(q, `INSERT INTO staff_users(restaurant_id,name,phone,password_hash,role) VALUES(?,'Demo Owner',?,?,'owner')`, rid, s.owner, string(hash)); err != nil {
			return err
		}
		for _, l := range []string{"1", "2", "3", "4"} {
			if err := exec(q, `INSERT INTO tables(restaurant_id,label,qr_token) VALUES(?,?,?)`, rid, l, s.tables+l); err != nil {
				return err
			}
		}
		for i, c := range s.cats {
			cid, err := database.InsertID(q, `INSERT INTO menu_categories(restaurant_id,name_en,sort_order) VALUES(?,?,?)`, rid, c.en, i)
			if err != nil {
				return err
			}
			if err := saveCatTexts(q, cid, Names{"bn": c.bn}, []string{"bn"}); err != nil {
				return err
			}
			for _, m := range c.items {
				mid, err := database.InsertID(q, `INSERT INTO menu_items(restaurant_id,category_id,name_en,desc_en,price,prep_minutes,tags,featured)
					VALUES(?,?,?,?,?,?,?,?)`, rid, cid, m.en, m.descEn, m.price, m.prep, m.tags, m.featured)
				if err != nil {
					return err
				}
				if err := saveItemTexts(q, mid, Names{"bn": m.bn}, Names{"bn": m.descBn}, []string{"bn"}); err != nil {
					return err
				}
				for _, o := range m.opts {
					if err := exec(q, `INSERT INTO item_options(menu_item_id,name,extra_price) VALUES(?,?,?)`, mid, o.Name, o.Extra); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("demo data (%s): %v", s.name, err)
	}
}

// seedDemoPhotos uploads the sample dishes' photos to the photo store and links them, for every
// branch of the sample businesses. Only dishes without a photo get one, so it does nothing once
// done; if the store can't be reached it stops, and the next start tries again.
func (a *App) seedDemoPhotos() {
	if a.photos == nil {
		return
	}
	const dishes = `FROM menu_items WHERE name_en=? AND photo='' AND NOT deleted
		AND restaurant_id IN (SELECT id FROM restaurants WHERE business_id=(SELECT business_id FROM restaurants WHERE slug=?))`
	for _, s := range []demoShop{demoKitchen, demoCafe, demoFastFood} {
		for _, c := range s.cats {
			for _, m := range c.items {
				var n int
				if m.photo == "" || a.db.QueryRow(`SELECT COUNT(*) `+dishes, m.en, s.slug).Scan(&n) != nil || n == 0 {
					continue
				}
				f, err := demoPhotoFiles.Open("demophotos/" + m.photo + ".jpg")
				if err != nil {
					log.Println("demo photo:", err)
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				name, err := a.photos.SaveDish(ctx, f)
				cancel()
				f.Close()
				if err != nil {
					log.Println("demo photos: photo store not reachable, trying again at the next start:", err)
					return
				}
				a.db.Exec(`UPDATE menu_items SET photo=? WHERE id IN (SELECT id `+dishes+`)`, name, m.en, s.slug)
			}
		}
	}
}

// seedDemoBranches makes the demo a business with two branches: the first is named Dhanmondi, and
// a second, Gulshan, gets a copy of its menu and settings, two tables and a cashier (01700000004).
func (a *App) seedDemoBranches() {
	var first, bid int64
	var n int
	a.db.QueryRow(`SELECT id,business_id,(SELECT COUNT(*) FROM restaurants) FROM restaurants WHERE slug='demo'`).Scan(&first, &bid, &n)
	if first == 0 || n > 1 {
		return
	}
	a.db.Exec(`UPDATE restaurants SET branch_name='Dhanmondi',branch_code='DHN' WHERE id=?`, first)
	err := a.inTx(func(q database.Querier) error {
		rid, err := database.InsertID(q, `INSERT INTO restaurants(business_id,name,branch_name,branch_code,slug,vat_percent,service_percent,sort_order,created_at)
			VALUES(?,'Demo Kitchen','Gulshan','GUL','demo-gulshan',5,10,1,?)`, bid, now())
		if err != nil {
			return err
		}
		for _, l := range []string{"1", "2"} {
			if err := exec(q, `INSERT INTO tables(restaurant_id,label,qr_token) VALUES(?,?,?)`, rid, l, "demo-gulshan-"+l); err != nil {
				return err
			}
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte("demo1234"), bcrypt.DefaultCost)
		if err := exec(q, `INSERT INTO staff_users(restaurant_id,name,phone,password_hash,password_enc,role) VALUES(?,'Gulshan Cashier','01700000004',?,?,'cashier')`,
			rid, string(hash), a.sealPassword("demo1234")); err != nil {
			return err
		}
		return copyMenuTo(q, first, rid)
	})
	if err != nil {
		log.Println("demo branches:", err)
	}
}
