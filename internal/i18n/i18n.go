// Package i18n holds the texts of the guest screens and the staff service screens.
// Guest screens and the staff service screens (sidebar, kitchen, counter, take order, sold out,
// account) are in English (the default), Bangla, Hindi and Arabic; guests and staff each pick
// their own language. Arabic is written right to left. The owner pages are English only.
package i18n

import "net/http"

// Langs are the languages a guest or a staff member can pick, in the order the language menu
// lists them. English comes first: it is the default.
var Langs = []string{"en", "bn", "hi", "ar"}

// names are the languages' own names, shown in the language menu.
var names = map[string]string{"en": "English", "bn": "বাংলা", "hi": "हिन्दी", "ar": "العربية"}

// Supported reports whether l is one of Langs.
func Supported(l string) bool {
	_, ok := names[l]
	return ok
}

// Name is a language's name in that language: "हिन्दी" for "hi".
func Name(l string) string { return names[l] }

// Dir is the writing direction of a language, for the HTML dir attribute: "rtl" for Arabic,
// "ltr" for the others.
func Dir(l string) string {
	if l == "ar" {
		return "rtl"
	}
	return "ltr"
}

// Lang is the guest's language: the "lang" cookie when it names a supported language, English otherwise.
func Lang(r *http.Request) string { return cookieLang(r, "lang") }

// StaffLang is a staff member's language: the "staff_lang" cookie when it names a supported
// language, English otherwise.
func StaffLang(r *http.Request) string { return cookieLang(r, "staff_lang") }

func cookieLang(r *http.Request, name string) string {
	if c, err := r.Cookie(name); err == nil && Supported(c.Value) {
		return c.Value
	}
	return "en"
}

// T is the text for key in lang. A text missing in Hindi or Arabic falls back to English (the
// tests make sure none is missing), and an unknown key is returned as it is.
func T(lang, key string) string {
	s, ok := texts[key]
	if !ok {
		return key
	}
	switch lang {
	case "bn":
		return s[1]
	case "hi":
		if t, ok := hiTexts[key]; ok {
			return t
		}
	case "ar":
		if t, ok := arTexts[key]; ok {
			return t
		}
	}
	return s[0]
}

// Pick chooses between a name the owner typed in Bangla and in English (dishes, categories):
// the Bangla one for a Bangla reader, the English one for everyone else, falling back to
// whichever exists.
func Pick(lang, bn, en string) string {
	if lang == "bn" && bn != "" || en == "" {
		return bn
	}
	return en
}

// key: {English, Bangla}. Hindi is in hi.go, Arabic in ar.go, with the same keys.
var texts = map[string][2]string{
	"table":            {"Table", "টেবিল"},
	"offsite_title":    {"Connect to the restaurant Wi-Fi", "রেস্টুরেন্টের ওয়াই-ফাইতে যুক্ত হোন"},
	"offsite_body":     {"Orders can be placed only from inside the restaurant. Join the restaurant Wi-Fi (ask the staff for the password), then try again.", "শুধু রেস্টুরেন্টের ভেতর থেকে অর্ডার করা যায়। রেস্টুরেন্টের ওয়াই-ফাইতে যুক্ত হোন (পাসওয়ার্ড স্টাফের কাছে চেয়ে নিন), তারপর আবার চেষ্টা করুন।"},
	"try_again":        {"Try again", "আবার চেষ্টা করুন"},
	"group":            {"Group", "গ্রুপ"},
	"closed_now":       {"The restaurant is not taking orders right now.", "রেস্টুরেন্ট এখন অর্ডার নিচ্ছে না।"},
	"temp_closed":      {"Temporarily closed. We are not taking orders for now.", "সাময়িকভাবে বন্ধ। এখন অর্ডার নেওয়া হচ্ছে না।"},
	"not_ready_yet":    {"Not taking orders yet. The restaurant is still being set up.", "এখনো অর্ডার নেওয়া শুরু হয়নি। রেস্টুরেন্টটি সাজানো হচ্ছে।"},
	"min":              {"min", "মিনিট"},
	"sold_out":         {"Sold out", "শেষ হয়ে গেছে"},
	"add":              {"Add", "যোগ করুন"},
	"added":            {"Added", "যোগ হয়েছে"},
	"yes_add":          {"Yes, add", "হ্যাঁ, যোগ করুন"},
	"no":               {"No", "না"},
	"wants_join":       {"wants to join your order", "আপনাদের অর্ডারে যোগ দিতে চান"},
	"allow":            {"Allow", "অনুমতি দিন"},
	"decline":          {"Decline", "না"},
	"menu":             {"Menu", "মেনু"},
	"cart":             {"Cart", "কার্ট"},
	"orders":           {"Orders", "অর্ডার"},
	"review_order":     {"Review your order", "অর্ডার মিলিয়ে নিন"},
	"cart_empty":       {"The cart is empty.", "কার্ট খালি।"},
	"note_ph":          {"Note: less spicy, no onion…", "নোট: ঝাল কম, পেঁয়াজ ছাড়া…"},
	"subtotal":         {"Subtotal", "উপমোট"},
	"place_order":      {"Place order", "অর্ডার দিন"},
	"paid":             {"Paid", "পরিশোধিত"},
	"thanks":           {"Thank you for dining with us.", "আমাদের সাথে খাওয়ার জন্য ধন্যবাদ।"},
	"no_orders":        {"No orders yet. Pick something from the menu.", "এখনো কোনো অর্ডার নেই। মেনু থেকে বেছে নিন।"},
	"order":            {"Order", "অর্ডার"},
	"addon":            {"add-on", "অতিরিক্ত"},
	"st_placed":        {"Received", "গৃহীত"},
	"st_cooking":       {"Cooking", "রান্না হচ্ছে"},
	"st_ready":         {"Ready", "প্রস্তুত"},
	"st_served":        {"Served", "পরিবেশিত"},
	"st_rejected":      {"Rejected", "বাতিল করা হয়েছে"},
	"st_cancelled":     {"Cancelled", "বাতিল"},
	"wait_accept":      {"Waiting for the restaurant to accept.", "রেস্টুরেন্টের গ্রহণের অপেক্ষায়।"},
	"ready_in":         {"Ready in about", "প্রস্তুত হবে আনুমানিক"},
	"any_moment":       {"Ready any moment now", "যেকোনো মুহূর্তে প্রস্তুত হবে"},
	"change_requested": {"Change requested, waiting for staff…", "পরিবর্তনের অনুরোধ পাঠানো হয়েছে…"},
	"change_declined":  {"Staff could not change this item.", "এই আইটেম পরিবর্তন করা যায়নি।"},
	"change_approved":  {"Changed as you asked.", "আপনার অনুরোধ অনুযায়ী পরিবর্তন হয়েছে।"},
	"remove_one":       {"−1", "−১"},
	"cancel_item":      {"Cancel", "বাতিল"},
	"ask_remove_one":   {"Ask −1", "−১ অনুরোধ"},
	"ask_cancel":       {"Ask to cancel", "বাতিলের অনুরোধ"},
	"confirm_cancel":   {"Cancel this item?", "এই আইটেম বাতিল করবেন?"},
	"bill":             {"Bill", "বিল"},
	"service_charge":   {"Service charge", "সার্ভিস চার্জ"},
	"vat":              {"VAT", "ভ্যাট"},
	"total":            {"Total", "মোট"},
	"request_bill":     {"Request bill", "বিল চান"},
	"bill_requested":   {"Bill requested. Pay the waiter or at the counter.", "বিল চাওয়া হয়েছে। ওয়েটার বা কাউন্টারে পরিশোধ করুন।"},
	"keep_ordering":    {"Order more instead", "আরও অর্ডার করব"},
	"call_waiter":      {"Call waiter", "ওয়েটার ডাকুন"},
	"water":            {"Water", "পানি"},
	"tissue":           {"Tissue", "টিস্যু"},
	"waiter_coming":    {"The staff have been notified.", "স্টাফকে জানানো হয়েছে।"},
	"rate_visit":       {"How was it?", "কেমন লাগল?"},
	"overall":          {"Overall", "সামগ্রিক"},
	"comment_ph":       {"Tell us more (optional)", "আরও কিছু বলুন (ঐচ্ছিক)"},
	"send_review":      {"Send review", "রিভিউ পাঠান"},
	"thanks_review":    {"Thanks for your review!", "রিভিউয়ের জন্য ধন্যবাদ!"},
	"new_order":        {"Start a new order", "নতুন অর্ডার শুরু করুন"},
	"welcome":          {"Welcome! Order from your phone.", "স্বাগতম! ফোন থেকেই অর্ডার করুন।"},
	"your_name":        {"Your name", "আপনার নাম"},
	"start_order":      {"Start ordering", "অর্ডার শুরু করুন"},
	"table_has_order":  {"This table already has an order. What would you like to do?", "এই টেবিলে আগে থেকেই অর্ডার চলছে। আপনি কী করতে চান?"},
	"join_group":       {"Join the order of", "যোগ দিন — অর্ডার:"},
	"start_separate":   {"Start a separate order", "আলাদা অর্ডার শুরু করুন"},
	"continue":         {"Continue", "এগিয়ে যান"},
	"waiting_approval": {"Waiting for someone at the table to allow you…", "টেবিলের কারও অনুমতির অপেক্ষায়…"},
	"join_declined":    {"Your request was not accepted.", "আপনার অনুরোধ গ্রহণ করা হয়নি।"},
	"not_ordering":     {"Ordering is closed for this bill.", "এই বিলে আর অর্ডার নেওয়া হচ্ছে না।"},
	"dup_warn":         {"%s already added %d × %s. Add another?", "%s আগেই %d × %s যোগ করেছেন। আরেকটি যোগ করবেন?"},
	"err_soldout":      {"%s is sold out. Please remove it.", "%s শেষ হয়ে গেছে। অনুগ্রহ করে বাদ দিন।"},
	"err_wait":         {"Please wait a few seconds before ordering again.", "আবার অর্ডার দেওয়ার আগে কয়েক সেকেন্ড অপেক্ষা করুন।"},
	"added_by":         {"added by", "যোগ করেছেন"},
	"each":             {"each", "প্রতিটি"},

	"less": {"One less", "একটি কম"},
	"more": {"One more", "একটি বেশি"},

	// menu and dish sheet
	"search_ph":       {"Search the menu", "মেনুতে খুঁজুন"},
	"no_match":        {"No dishes match your search.", "এই নামে কোনো খাবার পাওয়া যায়নি।"},
	"featured":        {"Recommended", "আমাদের পছন্দ"},
	"price_note_both": {"Prices do not include VAT (%s%%) and service charge (%s%%).", "দামের সাথে ভ্যাট (%s%%) ও সার্ভিস চার্জ (%s%%) যোগ হবে।"},
	"price_note_vat":  {"Prices do not include VAT (%s%%).", "দামের সাথে ভ্যাট (%s%%) যোগ হবে।"},
	"price_note_svc":  {"Prices do not include service charge (%s%%).", "দামের সাথে সার্ভিস চার্জ (%s%%) যোগ হবে।"},
	"choose":          {"Choose", "বেছে নিন"},
	"details_of":      {"Details of %s", "%s-এর বিস্তারিত"},
	"close":           {"Close", "বন্ধ করুন"},
	"extras":          {"Extras", "অতিরিক্ত"},
	"required":        {"Required", "আবশ্যক"},
	"optional":        {"Optional", "ঐচ্ছিক"},
	"choose_one":      {"choose 1", "১টি বেছে নিন"},
	"choose_upto":     {"up to %d", "সর্বোচ্চ %dটি"},
	"choose_atleast":  {"at least %d", "কমপক্ষে %dটি"},
	"err_choose":      {"Please choose: %s", "অনুগ্রহ করে বেছে নিন: %s"},
	"err_toomany":     {"Choose at most %d in %s.", "%[2]s থেকে সর্বোচ্চ %[1]dটি বেছে নিন।"},
	"quantity":        {"Quantity", "পরিমাণ"},
	"note_label":      {"Note for the kitchen (optional)", "রান্নাঘরের জন্য নোট (ঐচ্ছিক)"},
	"added_toast":     {"Added %d × %s", "%d × %s যোগ হয়েছে"},
	"removed_toast":   {"Removed %s", "%s বাদ দেওয়া হয়েছে"},
	"undo":            {"Undo", "ফিরিয়ে আনুন"},
	"tag_popular":     {"Popular", "জনপ্রিয়"},
	"tag_chef":        {"Chef's pick", "শেফের পছন্দ"},
	"tag_new":         {"New", "নতুন"},
	"tag_veg":         {"Vegetarian", "নিরামিষ"},
	"tag_spicy1":      {"Mild", "হালকা ঝাল"},
	"tag_spicy2":      {"Spicy", "ঝাল"},
	"tag_spicy3":      {"Very spicy", "খুব ঝাল"},
	"hours":           {"Open %s – %s", "খোলা %s – %s"},
	"last_order_at":   {"The kitchen takes last orders at %s.", "রান্নাঘর শেষ অর্ডার নেবে %s-এ।"},

	// cart and placing the order
	"est_total":        {"Estimated total", "আনুমানিক মোট"},
	"ordering_as":      {"Ordering as", "অর্ডার করছেন"},
	"change_name":      {"Change name", "নাম বদলান"},
	"save":             {"Save", "সংরক্ষণ করুন"},
	"confirm_send":     {"Send %d items to the kitchen?", "%dটি আইটেম রান্নাঘরে পাঠাবেন?"},
	"confirm_send_one": {"Send 1 item to the kitchen?", "১টি আইটেম রান্নাঘরে পাঠাবেন?"},
	"send":             {"Send", "পাঠান"},
	"goes_well":        {"Goes well with", "এর সাথে ভালো লাগে"},
	"order_sent":       {"Order #%d is sent to the kitchen.", "অর্ডার #%d রান্নাঘরে পাঠানো হয়েছে।"},

	// order status and bill
	"progress":      {"Cooking progress", "রান্নার অগ্রগতি"},
	"ready_toast":   {"Your food is ready!", "আপনার খাবার প্রস্তুত!"},
	"called_at":     {"Called at %s · staff notified", "%s-এ ডাকা হয়েছে · স্টাফকে জানানো হয়েছে"},
	"call_water":    {"Water", "পানি"},
	"call_tissue":   {"Tissue", "টিস্যু"},
	"call_done":     {"Staff answered", "স্টাফ সাড়া দিয়েছেন"},
	"receipt":       {"Download receipt", "রসিদ ডাউনলোড করুন"},
	"receipt_title": {"Receipt", "রসিদ"},
	"print_save":    {"Print or save as PDF", "প্রিন্ট বা PDF হিসেবে রাখুন"},
	"paid_by":       {"Paid by", "পরিশোধের মাধ্যম"},
	"back":          {"Back", "ফিরে যান"},
	"m_cash":        {"Cash", "ক্যাশ"},
	"m_bkash":       {"bKash", "বিকাশ"},
	"m_nagad":       {"Nagad", "নগদ"},
	"m_card":        {"Card", "কার্ড"},

	// feedback, dialogs and the connection banner (guest and staff)
	"offline":     {"No internet. Reconnecting…", "ইন্টারনেট নেই। আবার যুক্ত হচ্ছে…"},
	"send_failed": {"Could not send. Check the internet and try again.", "পাঠানো যায়নি। ইন্টারনেট দেখে আবার চেষ্টা করুন।"},
	"error":       {"Something went wrong. Please try again.", "কিছু একটা সমস্যা হয়েছে। আবার চেষ্টা করুন।"},
	"dlg_yes":     {"Yes", "হ্যাঁ"},
	"dlg_no":      {"No", "না"},
	"dlg_ok":      {"OK", "ঠিক আছে"},
	"dlg_cancel":  {"Cancel", "বাতিল"},

	// staff service screens
	"s_service":            {"Service", "সার্ভিস"},
	"s_kitchen":            {"Kitchen", "রান্নাঘর"},
	"s_counter":            {"Counter", "কাউন্টার"},
	"s_take_order":         {"Take order", "অর্ডার নিন"},
	"s_sold_out":           {"Sold out", "শেষ হয়ে গেছে"},
	"s_owner":              {"Owner", "মালিক"},
	"s_dashboard":          {"Dashboard", "ড্যাশবোর্ড"},
	"s_menu":               {"Menu", "মেনু"},
	"s_tables_qr":          {"Tables & QR", "টেবিল ও QR"},
	"s_staff":              {"Staff", "স্টাফ"},
	"s_profile":            {"Profile", "প্রোফাইল"},
	"s_settings":           {"Settings", "সেটিংস"},
	"s_logout":             {"Log out", "লগ আউট"},
	"s_open_menu":          {"Open menu", "মেনু খুলুন"},
	"s_close_menu":         {"Close menu", "মেনু বন্ধ করুন"},
	"s_main_menu":          {"Main menu", "প্রধান মেনু"},
	"language":             {"Language", "ভাষা"},
	"role_owner":           {"owner", "মালিক"},
	"role_manager":         {"manager", "ম্যানেজার"},
	"s_manager":            {"Manager", "ম্যানেজার"},
	"role_kitchen":         {"kitchen", "রান্নাঘর"},
	"role_waiter":          {"waiter", "ওয়েটার"},
	"role_cashier":         {"cashier", "ক্যাশিয়ার"},
	"s_sound_on":           {"🔔 Turn on sound", "🔔 সাউন্ড চালু করুন"},
	"s_sound_is_on":        {"🔔 Sound is on", "🔔 সাউন্ড চালু আছে"},
	"s_branch_closed_warn": {"The owner has closed this branch for now. Guests cannot order.", "মালিক এই শাখা আপাতত বন্ধ রেখেছেন। কাস্টমাররা অর্ডার করতে পারবেন না।"},
	"s_closed_warn":        {"The restaurant is marked closed. Guests cannot order. Change it in Settings.", "রেস্টুরেন্ট বন্ধ দেখানো আছে। কাস্টমাররা অর্ডার করতে পারবেন না। সেটিংসে বদলান।"},
	"s_wake_note":          {"Keep this screen on: set the tablet's screen timeout to “never” while it shows orders.", "স্ক্রিন চালু রাখুন: অর্ডার দেখানোর সময় ট্যাবলেটের স্ক্রিন টাইমআউট “কখনো না” করে দিন।"},
	"s_table_group":        {"Table %s · Group %s", "টেবিল %s · গ্রুপ %s"},
	"s_asks_for":           {"asks for", "চাইছেন"},
	"s_reason_waiter":      {"a waiter", "ওয়েটার"},
	"s_reason_water":       {"water", "পানি"},
	"s_reason_tissue":      {"tissue", "টিস্যু"},
	"s_done":               {"Done", "হয়ে গেছে"},
	"s_wants_reduce":       {"wants %s reduced from %d to %d", "%s %d থেকে কমিয়ে %d করতে চান"},
	"s_wants_cancel":       {"wants to cancel %d × %s", "%d × %s বাতিল করতে চান"},
	"s_approve":            {"Approve", "মেনে নিন"},
	"s_decline":            {"Decline", "না"},
	"s_new":                {"New", "নতুন"},
	"s_cooking":            {"Cooking", "রান্না হচ্ছে"},
	"s_ready_serve":        {"Ready to serve", "পরিবেশনের জন্য প্রস্তুত"},
	"s_no_new":             {"No new orders.", "নতুন অর্ডার নেই।"},
	"s_no_cooking":         {"Nothing cooking.", "কিছু রান্না হচ্ছে না।"},
	"s_no_ready":           {"Nothing waiting.", "কিছু অপেক্ষায় নেই।"},
	"s_addon":              {"add-on", "অতিরিক্ত"},
	"s_minutes":            {"minutes", "মিনিট"},
	"s_accept":             {"Accept", "গ্রহণ করুন"},
	"s_reject":             {"Reject", "বাতিল করুন"},
	"s_reject_ask":         {"Reason for the guest (for example: biryani finished)", "কাস্টমারকে কারণ জানান (যেমন: বিরিয়ানি শেষ)"},
	"s_due_in":             {"due in %d min", "%d মিনিটে হওয়ার কথা"},
	"s_late_by":            {"late by %d min", "%d মিনিট দেরি"},
	"s_waiting":            {"waiting %d min", "%d মিনিট ধরে অপেক্ষায়"},
	"s_mark_ready":         {"Mark ready", "প্রস্তুত"},
	"s_mark_served":        {"Mark served", "পরিবেশিত"},
	"s_marked_ready":       {"Table %s: marked ready", "টেবিল %s: প্রস্তুত করা হয়েছে"},
	"s_marked_served":      {"Table %s: marked served", "টেবিল %s: পরিবেশিত করা হয়েছে"},
	"s_undone":             {"Undone", "ফিরিয়ে আনা হয়েছে"},
	"s_undo_late":          {"Too late to undo.", "এখন আর ফেরানো যাবে না।"},
	"s_stock_title":        {"Sold out today", "আজ যা শেষ"},
	"s_stock_help":         {"Switch off anything the kitchen cannot make right now. Guests see it greyed out.", "রান্নাঘর এখন যা বানাতে পারবে না তা বন্ধ করুন। কাস্টমাররা সেটি ধূসর দেখবেন।"},
	"s_mark_sold_out":      {"Mark sold out", "শেষ হয়ে গেছে"},
	"s_make_available":     {"Make available", "আবার চালু করুন"},
	"s_no_bills":           {"No open bills right now.", "এখন কোনো খোলা বিল নেই।"},
	"s_no_bills_help":      {"Bills appear here as soon as a group orders.", "কোনো গ্রুপ অর্ডার দিলেই বিল এখানে দেখা যাবে।"},
	"s_table":              {"Table %s", "টেবিল %s"},
	"s_group":              {"Group %s", "গ্রুপ %s"},
	"s_wants_bill":         {"Wants the bill", "বিল চাইছেন"},
	"s_no_guests":          {"No guests listed", "কোনো কাস্টমারের নাম নেই"},
	"s_opened":             {"Opened %s", "খোলা হয়েছে %s"},
	"s_back_counter":       {"← Counter", "← কাউন্টার"},
	"s_order_no":           {"Order #%d", "অর্ডার #%d"},
	"s_remove":             {"Remove", "বাদ দিন"},
	"s_remove_ask":         {"Why is this item removed from the bill?", "এই আইটেম বিল থেকে কেন বাদ দিচ্ছেন?"},
	"s_take_payment":       {"Take payment", "পেমেন্ট নিন"},
	"s_mark_paid":          {"Mark %s as paid", "%s পরিশোধিত"},
	"s_close_unpaid":       {"Close without payment", "পেমেন্ট ছাড়া বন্ধ করুন"},
	"s_close_ask":          {"Close this group without payment? Unserved orders are cancelled.", "পেমেন্ট ছাড়া এই গ্রুপ বন্ধ করবেন? যে অর্ডার পরিবেশন হয়নি তা বাতিল হবে।"},
	"discount":             {"Discount", "ছাড়"},
	"bin":                  {"BIN", "বিআইএন"},
	"invoice_no":           {"Invoice #%s", "ইনভয়েস #%s"},
	"s_disc_help":          {"Comes off the subtotal; service charge and VAT are worked out on the rest. Recorded in the activity log.", "উপমোট থেকে বাদ যায়; বাকি অংশে সার্ভিস চার্জ ও ভ্যাট হিসাব হয়। কার্যক্রমের তালিকায় লেখা থাকে।"},
	"s_disc_percent":       {"Percent", "শতাংশ"},
	"s_disc_amount":        {"Taka", "টাকা"},
	"s_disc_value":         {"Amount", "পরিমাণ"},
	"s_disc_reason":        {"Reason", "কারণ"},
	"s_disc_reason_ph":     {"Regular guest, food was late …", "নিয়মিত কাস্টমার, খাবার দেরিতে …"},
	"s_disc_apply":         {"Apply discount", "ছাড় দিন"},
	"s_disc_remove":        {"Remove discount", "ছাড় বাতিল করুন"},
	"s_disc_by":            {"Given by %s: %s", "দিয়েছেন %s: %s"},
	"s_disc_bad":           {"Enter a percent from 1 to 100, or a taka amount.", "১ থেকে ১০০ শতাংশ, অথবা টাকার পরিমাণ লিখুন।"},
	"s_disc_need_why":      {"Write why the discount is given.", "ছাড়ের কারণ লিখুন।"},
	"s_print_bill":         {"Print bill", "বিল প্রিন্ট করুন"},
	"s_print":              {"Print", "প্রিন্ট"},
	"s_not_paid":           {"Not paid yet", "এখনও পরিশোধ হয়নি"},
	"s_tables_title":       {"Take an order for a table", "টেবিলের জন্য অর্ডার নিন"},
	"s_tables_help":        {"For guests who do not scan. You order from the same menu and it joins the same kitchen queue, already accepted.", "যে কাস্টমাররা স্ক্যান করেন না তাঁদের জন্য। একই মেনু থেকে অর্ডার দিন; এটি গ্রহণ করা অবস্থায় রান্নাঘরের একই সারিতে যাবে।"},
	"s_groups_n":           {"%d groups", "%dটি গ্রুপ"},
	"s_group_one":          {"1 group", "১টি গ্রুপ"},
	"s_free":               {"Free", "খালি"},
	"s_new_group":          {"+ New group", "+ নতুন গ্রুপ"},
	"s_just_now":           {"just now", "এইমাত্র"},
	"s_min_ago":            {"%d min ago", "%d মিনিট আগে"},
	"s_h_ago":              {"%dh %dm ago", "%d ঘণ্টা %d মিনিট আগে"},
	"st_open":              {"Open", "খোলা"},
	"st_bill_requested":    {"Bill requested", "বিল চাওয়া হয়েছে"},
	"privacy":              {"We keep only the name you type here, to show who added what. No phone number, no account.", "আমরা শুধু এখানে লেখা নামটি রাখি, কে কী যোগ করেছেন তা দেখাতে। ফোন নম্বর বা অ্যাকাউন্ট লাগে না।"},
	"google_review":        {"Glad you liked it! Would you also rate us on Google?", "ভালো লেগেছে জেনে খুশি হলাম! গুগলেও আমাদের রেটিং দেবেন?"},
	"google_review_btn":    {"Rate us on Google", "গুগলে রেটিং দিন"},
	"too_many":             {"Too many taps. Please wait a minute.", "অনেক বেশি চাপা হয়েছে। এক মিনিট অপেক্ষা করুন।"},
	"s_account":            {"My account", "আমার অ্যাকাউন্ট"},
	"s_call":               {"Call", "কল করুন"},
	"s_account_sub":        {"Your login, your password and the devices you use.", "আপনার লগইন, পাসওয়ার্ড আর যেসব ডিভাইসে আপনি লগ ইন করেন।"},
	"s_reports":            {"Reports", "রিপোর্ট"},
	"s_activity":           {"Activity log", "কার্যকলাপ"},
	"s_branches":           {"Branches", "শাখা"},
	"s_business":           {"Business", "ব্যবসা"},
	"s_all_branches":       {"All branches", "সব শাখা"},
	"s_working_in":         {"Working in", "যে শাখায় কাজ করছেন"},
	"s_closing":            {"Closing report", "দিনশেষের হিসাব"},
	"s_pw_change":          {"Change password", "পাসওয়ার্ড বদলান"},
	"s_pw_current":         {"Current password", "বর্তমান পাসওয়ার্ড"},
	"s_pw_new":             {"New password (8 or more characters)", "নতুন পাসওয়ার্ড (৮ বা তার বেশি অক্ষর)"},
	"s_pw_note":            {"Your other phones and tablets are logged out; this one stays logged in.", "আপনার অন্য ফোন ও ট্যাবলেট থেকে লগ আউট হবে; এটিতে লগ ইন থাকবে।"},
	"s_pw_done":            {"Password changed.", "পাসওয়ার্ড বদলানো হয়েছে।"},
	"s_pw_wrong":           {"The current password is wrong.", "বর্তমান পাসওয়ার্ড ভুল।"},
	"s_pw_short":           {"The new password needs at least 8 characters.", "নতুন পাসওয়ার্ডে কমপক্ষে ৮টি অক্ষর লাগবে।"},
	"s_pw_by_owner":        {"Your password is set by the owner. If you forget it, ask the owner.", "আপনার পাসওয়ার্ড মালিক ঠিক করেন। ভুলে গেলে মালিককে জিজ্ঞেস করুন।"},
	"s_email":              {"Email", "ইমেইল"},
	"s_email_help":         {"Bosho sends a link to this email if you forget your password.", "পাসওয়ার্ড ভুলে গেলে Bosho এই ইমেইলে একটি লিংক পাঠায়।"},
	"s_email_ok":           {"Confirmed", "নিশ্চিত করা হয়েছে"},
	"s_email_wait_ok":      {"Not confirmed yet. Open the link we emailed you.", "এখনো নিশ্চিত হয়নি। ইমেইলে পাঠানো লিংকটি খুলুন।"},
	"s_email_none":         {"No email yet. Add one so you can reset your password if you forget it.", "এখনো ইমেইল নেই। পাসওয়ার্ড ভুলে গেলে রিসেট করতে একটি ইমেইল দিন।"},
	"s_email_resend":       {"Send the link again", "লিংকটি আবার পাঠান"},
	"s_email_save":         {"Save email", "ইমেইল সংরক্ষণ করুন"},
	"s_email_pw_note":      {"Enter your password to change your email.", "ইমেইল বদলাতে আপনার পাসওয়ার্ড দিন।"},
	"s_email_sent":         {"We sent a confirmation link to your email.", "আপনার ইমেইলে একটি নিশ্চিতকরণ লিংক পাঠানো হয়েছে।"},
	"s_email_bad":          {"That doesn't look like an email address.", "এটি সঠিক ইমেইল ঠিকানা মনে হচ্ছে না।"},
	"s_email_taken":        {"That email is already used by another account.", "এই ইমেইল অন্য একটি অ্যাকাউন্টে ব্যবহৃত হচ্ছে।"},
	"s_email_wait":         {"Wait a minute before asking for another link (at most 5 a day).", "আরেকটি লিংক চাওয়ার আগে এক মিনিট অপেক্ষা করুন (দিনে সর্বোচ্চ ৫টি)।"},
	"s_google_ok":          {"You can also log in with the Google account that uses this email.", "এই ইমেইলের Google অ্যাকাউন্ট দিয়েও লগ ইন করতে পারেন।"},
	"s_email_need_pw":      {"To change your email, first set a password below.", "ইমেইল বদলাতে আগে নিচে একটি পাসওয়ার্ড সেট করুন।"},
	"s_pw_set":             {"Set a password", "পাসওয়ার্ড সেট করুন"},
	"s_pw_set_note":        {"You signed up with Google. A password lets you also log in with your phone number.", "আপনি Google দিয়ে সাইন আপ করেছেন। পাসওয়ার্ড থাকলে ফোন নম্বর দিয়েও লগ ইন করতে পারবেন।"},
	"s_email_fail":         {"The email could not be sent. Try again in a few minutes.", "ইমেইল পাঠানো যায়নি। কয়েক মিনিট পরে আবার চেষ্টা করুন।"},
	"s_logout_all":         {"Log out on all devices", "সব ডিভাইস থেকে লগ আউট"},
	"s_logout_all_help":    {"Use this if a phone was lost or someone else knows your password.", "ফোন হারালে বা অন্য কেউ পাসওয়ার্ড জানলে এটি ব্যবহার করুন।"},
	"s_logout_all_ask":     {"Log out on every phone and tablet, including this one?", "এটিসহ সব ফোন ও ট্যাবলেট থেকে লগ আউট করবেন?"},
	"s_help":               {"Help from Bosho", "বসো থেকে সাহায্য"},
	"s_help_text":          {"Questions, problems or a forgotten owner password? Call, WhatsApp or email us.", "কোনো প্রশ্ন, সমস্যা বা মালিকের পাসওয়ার্ড ভুলে গেছেন? কল, হোয়াটসঅ্যাপ বা ইমেইল করুন।"},
	"st_paid":              {"Paid", "পরিশোধিত"},
	"st_closed":            {"Closed", "বন্ধ"},
}
