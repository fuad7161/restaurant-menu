-- The country a business's restaurants are in. It decides the languages their guests and staff
-- are offered (internal/i18n/country.go): English and Bangla in Bangladesh, English and Hindi in
-- India, English and Arabic in Arab countries, English elsewhere ("XX"). Every business so far
-- is in Bangladesh.
ALTER TABLE businesses ADD COLUMN country TEXT NOT NULL DEFAULT 'BD';
