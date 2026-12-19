-- Meal quantity/weight, unit, photo and wider meal type list for the food gallery.
ALTER TABLE fitness.nutrition_logs ADD COLUMN IF NOT EXISTS quantity numeric(8,2);
ALTER TABLE fitness.nutrition_logs ADD COLUMN IF NOT EXISTS unit text;
ALTER TABLE fitness.nutrition_logs ADD COLUMN IF NOT EXISTS photo_url text;

ALTER TABLE fitness.nutrition_logs DROP CONSTRAINT IF EXISTS nutrition_logs_meal_type_check;
ALTER TABLE fitness.nutrition_logs ADD CONSTRAINT nutrition_logs_meal_type_check
  CHECK (meal_type IN ('breakfast','lunch','dinner','snack','meal','pre_workout','post_workout'));

CREATE INDEX IF NOT EXISTS nutrition_logs_photo_idx ON fitness.nutrition_logs (user_id, log_date DESC) WHERE photo_url IS NOT NULL;
