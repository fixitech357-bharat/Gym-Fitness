// Package foodlib holds the built-in food library dataset and an idempotent
// seeder that loads it into PostgreSQL.
package foodlib

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed food_library.json
var SeedJSON []byte

type seedFile struct {
	Categories []seedCategory `json:"categories"`
	Foods      []seedFood     `json:"foods"`
}

type seedCategory struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	Icon         string `json:"icon"`
	ImageURL     string `json:"image_url"`
	DisplayOrder int    `json:"display_order"`
}

type seedServing struct {
	ServingName     string   `json:"serving_name"`
	Quantity        float64  `json:"quantity"`
	Unit            string   `json:"unit"`
	EquivalentGrams *float64 `json:"equivalent_grams"`
	EquivalentML    *float64 `json:"equivalent_ml"`
	IsDefault       bool     `json:"is_default"`
}

type seedBenefit struct {
	Title             string `json:"title"`
	Description       string `json:"description"`
	EvidenceReference string `json:"evidence_reference"`
}

type seedFood struct {
	CategorySlug       string        `json:"category_slug"`
	Name               string        `json:"name"`
	Slug               string        `json:"slug"`
	Description        string        `json:"description"`
	ScientificName     *string       `json:"scientific_name"`
	FoodType           string        `json:"food_type"`
	DietaryType        string        `json:"dietary_type"`
	PreparationState   string        `json:"preparation_state"`
	PerUnit            string        `json:"per_unit"`
	ImageURL           *string       `json:"image_url"`
	ImageSource        *string       `json:"image_source"`
	ImageAttribution   *string       `json:"image_attribution"`
	ImageLicense       *string       `json:"image_license"`
	Calories           *float64      `json:"calories"`
	Protein            *float64      `json:"protein"`
	Carbohydrates      *float64      `json:"carbohydrates"`
	DietaryFiber       *float64      `json:"dietary_fiber"`
	TotalSugars        *float64      `json:"total_sugars"`
	AddedSugars        *float64      `json:"added_sugars"`
	TotalFat           *float64      `json:"total_fat"`
	SaturatedFat       *float64      `json:"saturated_fat"`
	MonounsaturatedFat *float64      `json:"monounsaturated_fat"`
	PolyunsaturatedFat *float64      `json:"polyunsaturated_fat"`
	Cholesterol        *float64      `json:"cholesterol"`
	Sodium             *float64      `json:"sodium"`
	Potassium          *float64      `json:"potassium"`
	Calcium            *float64      `json:"calcium"`
	Iron               *float64      `json:"iron"`
	Magnesium          *float64      `json:"magnesium"`
	VitaminA           *float64      `json:"vitamin_a"`
	VitaminB1          *float64      `json:"vitamin_b1"`
	VitaminB2          *float64      `json:"vitamin_b2"`
	VitaminB6          *float64      `json:"vitamin_b6"`
	VitaminB12         *float64      `json:"vitamin_b12"`
	VitaminC           *float64      `json:"vitamin_c"`
	VitaminD           *float64      `json:"vitamin_d"`
	VitaminE           *float64      `json:"vitamin_e"`
	VitaminK           *float64      `json:"vitamin_k"`
	DataSource         string        `json:"data_source"`
	SourceReference    string        `json:"source_reference"`
	DataUpdatedAt      string        `json:"data_updated_at"`
	IsVerified         bool          `json:"is_verified"`
	IsActive           bool          `json:"is_active"`
	Popularity         int           `json:"popularity"`
	Servings           []seedServing `json:"serving_sizes"`
	Benefits           []seedBenefit `json:"benefits"`
}

// Seed loads the embedded dataset. It is idempotent: existing food slugs are
// left untouched so administrator edits are preserved.
func Seed(ctx context.Context, pool *pgxpool.Pool) (categories int, foods int, err error) {
	var file seedFile
	if err := json.Unmarshal(SeedJSON, &file); err != nil {
		return 0, 0, fmt.Errorf("parse food library: %w", err)
	}
	catIDs := map[string]string{}
	for _, c := range file.Categories {
		order := c.DisplayOrder
		var id string
		err := pool.QueryRow(ctx, `INSERT INTO fitness.food_categories (name, slug, description, icon, image_url, display_order)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (slug) DO UPDATE SET name = fitness.food_categories.name
			RETURNING id::text`, c.Name, c.Slug, c.Description, c.Icon, nullIfEmpty(c.ImageURL), order).Scan(&id)
		if err != nil {
			return 0, 0, fmt.Errorf("seed category %s: %w", c.Slug, err)
		}
		catIDs[c.Slug] = id
		categories++
	}
	for _, f := range file.Foods {
		cid, ok := catIDs[f.CategorySlug]
		if !ok {
			return 0, 0, fmt.Errorf("food %s has unknown category %s", f.Slug, f.CategorySlug)
		}
		var foodID string
		var inserted bool
		err := pool.QueryRow(ctx, `INSERT INTO fitness.foods (
			category_id, name, slug, description, scientific_name, food_type, dietary_type, preparation_state, per_unit,
			image_url, image_source, image_attribution, image_license,
			calories, protein, carbohydrates, dietary_fiber, total_sugars, added_sugars, total_fat, saturated_fat,
			monounsaturated_fat, polyunsaturated_fat, cholesterol, sodium, potassium, calcium, iron, magnesium,
			vitamin_a, vitamin_b1, vitamin_b2, vitamin_b6, vitamin_b12, vitamin_c, vitamin_d, vitamin_e, vitamin_k,
			data_source, source_reference, data_updated_at, is_verified, is_active, popularity)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,
			$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41::date,$42,$43,$44)
			ON CONFLICT (slug) DO UPDATE SET slug = fitness.foods.slug
			RETURNING id::text, (xmax = 0)`, cid, f.Name, f.Slug, f.Description, f.ScientificName, valOr(f.FoodType, "generic"), valOr(f.DietaryType, "vegetarian"), valOr(f.PreparationState, "raw"), valOr(f.PerUnit, "100g"),
			f.ImageURL, f.ImageSource, f.ImageAttribution, f.ImageLicense,
			f.Calories, f.Protein, f.Carbohydrates, f.DietaryFiber, f.TotalSugars, f.AddedSugars, f.TotalFat, f.SaturatedFat,
			f.MonounsaturatedFat, f.PolyunsaturatedFat, f.Cholesterol, f.Sodium, f.Potassium, f.Calcium, f.Iron, f.Magnesium,
			f.VitaminA, f.VitaminB1, f.VitaminB2, f.VitaminB6, f.VitaminB12, f.VitaminC, f.VitaminD, f.VitaminE, f.VitaminK,
			valOr(f.DataSource, "USDA FoodData Central"), f.SourceReference, valOr(f.DataUpdatedAt, "2026-01-01"), f.IsVerified, f.IsActive, f.Popularity).Scan(&foodID, &inserted)
		if err != nil {
			return 0, 0, fmt.Errorf("seed food %s: %w", f.Slug, err)
		}
		if !inserted {
			continue
		}
		foods++
		for i, s := range f.Servings {
			_, err := pool.Exec(ctx, `INSERT INTO fitness.food_serving_sizes (food_id, serving_name, quantity, unit, equivalent_grams, equivalent_ml, is_default, sort_order)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, foodID, s.ServingName, s.Quantity, valOr(s.Unit, "g"), s.EquivalentGrams, s.EquivalentML, s.IsDefault, i)
			if err != nil {
				return 0, 0, fmt.Errorf("seed servings %s: %w", f.Slug, err)
			}
		}
		for i, b := range f.Benefits {
			_, err := pool.Exec(ctx, `INSERT INTO fitness.food_benefits (food_id, title, description, evidence_reference, sort_order) VALUES ($1,$2,$3,$4,$5)`,
				foodID, b.Title, b.Description, b.EvidenceReference, i)
			if err != nil {
				return 0, 0, fmt.Errorf("seed benefits %s: %w", f.Slug, err)
			}
		}
		if f.ImageURL != nil && *f.ImageURL != "" {
			_, err := pool.Exec(ctx, `INSERT INTO fitness.food_images (food_id, image_url, source, attribution, license, is_primary) VALUES ($1,$2,$3,$4,$5,true)`,
				foodID, *f.ImageURL, f.ImageSource, f.ImageAttribution, f.ImageLicense)
			if err != nil {
				return 0, 0, fmt.Errorf("seed image %s: %w", f.Slug, err)
			}
		}
	}
	return categories, foods, nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func valOr(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
