# Food & Nutrition Knowledge Library

The Nutrition & Food Knowledge Center lives in the existing web app at:

- Members / owners / admins: `/app/food-library`
- Workout & machine guide (safety guards): `/app/workout-guide`
- Admin management: `/admin/food-library`

All signed-in users can read the library and the workout guide. Only platform
admins can add or change records.

## What was added

- Database migration `api/migrations/006_food_library.sql`:
  `fitness.food_categories`, `fitness.foods`, `fitness.food_serving_sizes`,
  `fitness.food_benefits`, `fitness.food_images` with indexes and RLS
  (everyone can read active records, platform admins can write).
- Migration `api/migrations/007_workout_guide.sql`: adds `safety_notes` and
  `guide_category` to `fitness.exercises` and seeds global gym machines and
  workout guides with safety guards.
- Built-in dataset `api/internal/foodlib/food_library.json` (194 foods,
  12 categories) plus an idempotent seeder that runs on API start when
  `AUTO_MIGRATE=true`, and the CLI `go run ./cmd/seedfood`.
- Read APIs for signed-in users:
  `GET /api/v1/food-library/meta`, `/food-library/highlights`,
  `/food-library/foods` (search, category, diet, tag, calorie/protein ranges,
  sort, pagination) and `/food-library/foods/{slug}` (servings, benefits,
  images, related foods).
  `GET /api/v1/workout-guide` returns exercise names, machines, instructions
  and safety guards.
- Admin APIs under `/api/v1/admin/food-library/...`: categories CRUD, foods CRUD,
  verify toggle, publish toggle, image upload (Cloudinary), serving sizes,
  missing/incomplete/unverified filters, and CSV/JSON import.
- Web UI: `web/src/features/library/FoodLibrary.tsx` with food cards, filters,
  detail modal with serving calculator, BMI calculator, workout guide, and
  the admin food library manager.

## Seed data

Run the seed against any database (it is safe to run many times):

```bash
cd api
ADMIN_DATABASE_URL="postgres://..." go run ./cmd/seedfood
```

The same seed runs automatically when the API starts with `AUTO_MIGRATE=true`.
Existing slugs are kept, so admin edits are never overwritten.

Regenerate the dataset and images (maintainer only):

```bash
node scripts/food-library/build-dataset.mjs
node scripts/food-library/fetch-images.mjs   # uses Cloudinary env or Northflank service env
```

## Data and image sources

- Whole foods: USDA FoodData Central reference values per 100 g / 100 ml.
- Indian dishes and composite foods: recipe-based estimates that are marked
  `is_verified = false` until an admin checks them. No value is made up for
  missing nutrients; unavailable fields stay empty and show "Not available".
- Images: Wikimedia Commons photos uploaded to Cloudinary. Each record stores
  the file title, author credit and licence.

## Known limits

- Nutrient values vary by variety, season, recipe and cooking method.
- Composite dish values are estimates until reviewed by an admin.
- Branded packaged products should be added only with real label data.
