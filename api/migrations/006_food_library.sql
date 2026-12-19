-- Food & Nutrition Knowledge Library
CREATE TABLE IF NOT EXISTS fitness.food_categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  slug text NOT NULL UNIQUE,
  description text,
  image_url text,
  icon text,
  display_order integer NOT NULL DEFAULT 0,
  is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS fitness.foods (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  category_id uuid NOT NULL REFERENCES fitness.food_categories(id) ON DELETE RESTRICT,
  name text NOT NULL,
  slug text NOT NULL UNIQUE,
  description text,
  scientific_name text,
  food_type text NOT NULL DEFAULT 'generic',
  dietary_type text NOT NULL DEFAULT 'vegetarian' CHECK (dietary_type IN ('vegan','vegetarian','non_vegetarian')),
  preparation_state text NOT NULL DEFAULT 'raw',
  image_url text,
  image_source text,
  image_attribution text,
  image_license text,
  calories numeric(8,2),
  protein numeric(8,2),
  carbohydrates numeric(8,2),
  dietary_fiber numeric(8,2),
  total_sugars numeric(8,2),
  added_sugars numeric(8,2),
  total_fat numeric(8,2),
  saturated_fat numeric(8,2),
  monounsaturated_fat numeric(8,2),
  polyunsaturated_fat numeric(8,2),
  cholesterol numeric(8,2),
  sodium numeric(8,2),
  potassium numeric(8,2),
  calcium numeric(8,2),
  iron numeric(8,2),
  magnesium numeric(8,2),
  vitamin_a numeric(10,2),
  vitamin_b1 numeric(10,3),
  vitamin_b2 numeric(10,3),
  vitamin_b6 numeric(10,3),
  vitamin_b12 numeric(10,3),
  vitamin_c numeric(10,2),
  vitamin_d numeric(10,2),
  vitamin_e numeric(10,2),
  vitamin_k numeric(10,2),
  per_unit text NOT NULL DEFAULT '100g',
  data_source text,
  source_reference text,
  data_updated_at date,
  is_verified boolean NOT NULL DEFAULT false,
  is_active boolean NOT NULL DEFAULT true,
  popularity integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS foods_category_idx ON fitness.foods (category_id, is_active);
CREATE INDEX IF NOT EXISTS foods_name_lower_idx ON fitness.foods (lower(name));
CREATE INDEX IF NOT EXISTS foods_dietary_idx ON fitness.foods (dietary_type, is_active);
CREATE INDEX IF NOT EXISTS foods_calories_idx ON fitness.foods (calories);
CREATE INDEX IF NOT EXISTS foods_protein_idx ON fitness.foods (protein DESC);
CREATE INDEX IF NOT EXISTS foods_popularity_idx ON fitness.foods (popularity DESC, created_at DESC);
CREATE INDEX IF NOT EXISTS foods_created_idx ON fitness.foods (created_at DESC);

CREATE TABLE IF NOT EXISTS fitness.food_serving_sizes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  food_id uuid NOT NULL REFERENCES fitness.foods(id) ON DELETE CASCADE,
  serving_name text NOT NULL,
  quantity numeric(8,2) NOT NULL DEFAULT 1,
  unit text NOT NULL DEFAULT 'g',
  equivalent_grams numeric(8,2),
  equivalent_ml numeric(8,2),
  is_default boolean NOT NULL DEFAULT false,
  sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS food_serving_food_idx ON fitness.food_serving_sizes (food_id);

CREATE TABLE IF NOT EXISTS fitness.food_benefits (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  food_id uuid NOT NULL REFERENCES fitness.foods(id) ON DELETE CASCADE,
  title text NOT NULL,
  description text NOT NULL,
  evidence_reference text,
  sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS food_benefits_food_idx ON fitness.food_benefits (food_id);

CREATE TABLE IF NOT EXISTS fitness.food_images (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  food_id uuid NOT NULL REFERENCES fitness.foods(id) ON DELETE CASCADE,
  image_url text NOT NULL,
  source text,
  attribution text,
  license text,
  is_primary boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS food_images_food_idx ON fitness.food_images (food_id);

ALTER TABLE fitness.food_categories ENABLE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_categories FORCE ROW LEVEL SECURITY;
ALTER TABLE fitness.foods ENABLE ROW LEVEL SECURITY;
ALTER TABLE fitness.foods FORCE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_serving_sizes ENABLE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_serving_sizes FORCE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_benefits ENABLE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_benefits FORCE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_images ENABLE ROW LEVEL SECURITY;
ALTER TABLE fitness.food_images FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS food_categories_read ON fitness.food_categories;
CREATE POLICY food_categories_read ON fitness.food_categories FOR SELECT USING (is_active = true OR platform.is_platform_admin());
DROP POLICY IF EXISTS food_categories_admin ON fitness.food_categories;
CREATE POLICY food_categories_admin ON fitness.food_categories FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

DROP POLICY IF EXISTS foods_read ON fitness.foods;
CREATE POLICY foods_read ON fitness.foods FOR SELECT USING (is_active = true OR platform.is_platform_admin());
DROP POLICY IF EXISTS foods_admin ON fitness.foods;
CREATE POLICY foods_admin ON fitness.foods FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

DROP POLICY IF EXISTS food_servings_read ON fitness.food_serving_sizes;
CREATE POLICY food_servings_read ON fitness.food_serving_sizes FOR SELECT USING (true);
DROP POLICY IF EXISTS food_servings_admin ON fitness.food_serving_sizes;
CREATE POLICY food_servings_admin ON fitness.food_serving_sizes FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

DROP POLICY IF EXISTS food_benefits_read ON fitness.food_benefits;
CREATE POLICY food_benefits_read ON fitness.food_benefits FOR SELECT USING (true);
DROP POLICY IF EXISTS food_benefits_admin ON fitness.food_benefits;
CREATE POLICY food_benefits_admin ON fitness.food_benefits FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

DROP POLICY IF EXISTS food_images_read ON fitness.food_images;
CREATE POLICY food_images_read ON fitness.food_images FOR SELECT USING (true);
DROP POLICY IF EXISTS food_images_admin ON fitness.food_images;
CREATE POLICY food_images_admin ON fitness.food_images FOR ALL USING (platform.is_platform_admin()) WITH CHECK (platform.is_platform_admin());

GRANT SELECT, INSERT, UPDATE, DELETE ON fitness.food_categories TO journeyfit_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON fitness.foods TO journeyfit_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON fitness.food_serving_sizes TO journeyfit_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON fitness.food_benefits TO journeyfit_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON fitness.food_images TO journeyfit_app;
