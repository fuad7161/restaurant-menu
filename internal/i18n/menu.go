package i18n

// menuTexts are the texts of the owner's dish and category name fields, one field per language the
// restaurant offers (web/templates/owner.html), and the names of the languages in each language.
var menuTexts = map[string]map[string]string{
	"en": {
		"m_lang_en":     "English",
		"m_lang_bn":     "Bangla",
		"m_lang_hi":     "Hindi",
		"m_lang_ar":     "Arabic",
		"m_name_in":     "Name in %s",
		"m_desc_in":     "Short description in %s",
		"m_names_hint":  "Guests see the name in their language. Leave one empty and they see the English name.",
		"m_needs_name":  "Give it a name in at least one language.",
		"m_other_langs": "Names in other languages",
	},
	"bn": {
		"m_lang_en":     "ইংরেজি",
		"m_lang_bn":     "বাংলা",
		"m_lang_hi":     "হিন্দি",
		"m_lang_ar":     "আরবি",
		"m_name_in":     "%s নাম",
		"m_desc_in":     "%s ছোট বর্ণনা",
		"m_names_hint":  "অতিথিরা নিজের ভাষায় নাম দেখেন। কোনোটা খালি রাখলে ইংরেজি নাম দেখবেন।",
		"m_needs_name":  "অন্তত একটি ভাষায় নাম দিন।",
		"m_other_langs": "অন্য ভাষায় নাম",
	},
	"hi": {
		"m_lang_en":     "अंग्रेज़ी",
		"m_lang_bn":     "बांग्ला",
		"m_lang_hi":     "हिन्दी",
		"m_lang_ar":     "अरबी",
		"m_name_in":     "%s में नाम",
		"m_desc_in":     "%s में छोटा विवरण",
		"m_names_hint":  "मेहमान अपनी भाषा में नाम देखते हैं। कोई खाली छोड़ें तो उन्हें अंग्रेज़ी नाम दिखेगा।",
		"m_needs_name":  "कम से कम एक भाषा में नाम दें।",
		"m_other_langs": "दूसरी भाषाओं में नाम",
	},
	"ar": {
		"m_lang_en":     "الإنجليزية",
		"m_lang_bn":     "البنغالية",
		"m_lang_hi":     "الهندية",
		"m_lang_ar":     "العربية",
		"m_name_in":     "الاسم (%s)",
		"m_desc_in":     "وصف قصير (%s)",
		"m_names_hint":  "يرى الضيوف الاسم بلغتهم. إذا تركته فارغًا يرون الاسم الإنجليزي.",
		"m_needs_name":  "أدخل اسمًا بلغة واحدة على الأقل.",
		"m_other_langs": "الأسماء بلغات أخرى",
	},
}

func init() { addArea(menuTexts) }
