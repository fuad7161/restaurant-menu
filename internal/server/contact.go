package server

// Bosho's own contact details, shown on the home page and wherever an owner or staff member may
// need help from Bosho (login, sign-up, forgot password, account). Guests contact the restaurant,
// not Bosho, so guest pages show the restaurant's phone instead.
var contact = struct {
	Phone    string // shown as written; also used in tel: links
	WhatsApp string // https://wa.me/ link for the same number
	Email    string
	Facebook string
}{
	Phone:    "+8801833885484",
	WhatsApp: "https://wa.me/8801833885484",
	Email:    "bosho.food@protonmail.com",
	Facebook: "https://www.facebook.com/bosho.food",
}
