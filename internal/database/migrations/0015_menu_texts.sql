-- Dish and category names in any language. English stays on the dish or category itself
-- (name_en, desc_en): it is what every language falls back to. The other languages (Bangla in
-- Bangladesh, Hindi in India, Arabic in Arab countries; the restaurant's country decides which the
-- owner is asked for) live here, one row per language. This replaces name_bn and desc_bn; the Bangla
-- names and descriptions are carried across.
CREATE TABLE menu_item_texts (
  item_id     BIGINT NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
  lang        TEXT   NOT NULL,
  name        TEXT   NOT NULL DEFAULT '',
  description TEXT   NOT NULL DEFAULT '',
  PRIMARY KEY (item_id, lang)
);
CREATE TABLE menu_category_texts (
  category_id BIGINT NOT NULL REFERENCES menu_categories(id) ON DELETE CASCADE,
  lang        TEXT   NOT NULL,
  name        TEXT   NOT NULL DEFAULT '',
  PRIMARY KEY (category_id, lang)
);
INSERT INTO menu_item_texts(item_id, lang, name, description)
  SELECT id, 'bn', name_bn, desc_bn FROM menu_items WHERE name_bn <> '' OR desc_bn <> '';
INSERT INTO menu_category_texts(category_id, lang, name)
  SELECT id, 'bn', name_bn FROM menu_categories WHERE name_bn <> '';

-- An order line keeps the dish's names as they were when it was ordered, so old bills never
-- change: English in name_en, the other languages in names ({"bn": "কাচ্চি বিরিয়ানি"}).
ALTER TABLE order_items ADD COLUMN names JSONB NOT NULL DEFAULT '{}';
UPDATE order_items SET names = jsonb_build_object('bn', name_bn) WHERE name_bn <> '';

ALTER TABLE menu_items DROP COLUMN name_bn;
ALTER TABLE menu_items DROP COLUMN desc_bn;
ALTER TABLE menu_categories DROP COLUMN name_bn;
ALTER TABLE order_items DROP COLUMN name_bn;
