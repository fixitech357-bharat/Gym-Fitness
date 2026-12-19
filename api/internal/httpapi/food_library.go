package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// ---------- food library read APIs (all signed-in users) ----------

const foodSelectCols = `f.id::text, f.category_id::text, c.name, c.slug, f.name, f.slug, COALESCE(f.description,''), COALESCE(f.scientific_name,''),
	f.food_type, f.dietary_type, f.preparation_state, f.per_unit,
	COALESCE(f.image_url,''), COALESCE(f.image_source,''), COALESCE(f.image_attribution,''), COALESCE(f.image_license,''),
	f.calories::float8, f.protein::float8, f.carbohydrates::float8, f.dietary_fiber::float8, f.total_sugars::float8, f.added_sugars::float8,
	f.total_fat::float8, f.saturated_fat::float8, f.monounsaturated_fat::float8, f.polyunsaturated_fat::float8, f.cholesterol::float8,
	f.sodium::float8, f.potassium::float8, f.calcium::float8, f.iron::float8, f.magnesium::float8,
	f.vitamin_a::float8, f.vitamin_b1::float8, f.vitamin_b2::float8, f.vitamin_b6::float8, f.vitamin_b12::float8,
	f.vitamin_c::float8, f.vitamin_d::float8, f.vitamin_e::float8, f.vitamin_k::float8,
	COALESCE(f.data_source,''), COALESCE(f.source_reference,''), COALESCE(to_char(f.data_updated_at,'YYYY-MM-DD'),''),
	f.is_verified, f.is_active, f.popularity, f.created_at, f.updated_at`

type foodRow struct {
	ID                 string
	CategoryID         string
	CategoryName       string
	CategorySlug       string
	Name               string
	Slug               string
	Description        string
	ScientificName     string
	FoodType           string
	DietaryType        string
	PreparationState   string
	PerUnit            string
	ImageURL           string
	ImageSource        string
	ImageAttribution   string
	ImageLicense       string
	Calories           *float64
	Protein            *float64
	Carbohydrates      *float64
	DietaryFiber       *float64
	TotalSugars        *float64
	AddedSugars        *float64
	TotalFat           *float64
	SaturatedFat       *float64
	MonounsaturatedFat *float64
	PolyunsaturatedFat *float64
	Cholesterol        *float64
	Sodium             *float64
	Potassium          *float64
	Calcium            *float64
	Iron               *float64
	Magnesium          *float64
	VitaminA           *float64
	VitaminB1          *float64
	VitaminB2          *float64
	VitaminB6          *float64
	VitaminB12         *float64
	VitaminC           *float64
	VitaminD           *float64
	VitaminE           *float64
	VitaminK           *float64
	DataSource         string
	SourceReference    string
	DataUpdatedAt      string
	IsVerified         bool
	IsActive           bool
	Popularity         int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (r *foodRow) scan(s interface{ Scan(...any) error }) error {
	return s.Scan(&r.ID, &r.CategoryID, &r.CategoryName, &r.CategorySlug, &r.Name, &r.Slug, &r.Description, &r.ScientificName,
		&r.FoodType, &r.DietaryType, &r.PreparationState, &r.PerUnit,
		&r.ImageURL, &r.ImageSource, &r.ImageAttribution, &r.ImageLicense,
		&r.Calories, &r.Protein, &r.Carbohydrates, &r.DietaryFiber, &r.TotalSugars, &r.AddedSugars,
		&r.TotalFat, &r.SaturatedFat, &r.MonounsaturatedFat, &r.PolyunsaturatedFat, &r.Cholesterol,
		&r.Sodium, &r.Potassium, &r.Calcium, &r.Iron, &r.Magnesium,
		&r.VitaminA, &r.VitaminB1, &r.VitaminB2, &r.VitaminB6, &r.VitaminB12,
		&r.VitaminC, &r.VitaminD, &r.VitaminE, &r.VitaminK,
		&r.DataSource, &r.SourceReference, &r.DataUpdatedAt,
		&r.IsVerified, &r.IsActive, &r.Popularity, &r.CreatedAt, &r.UpdatedAt)
}

func (r *foodRow) cardJSON() map[string]any {
	return map[string]any{
		"id": r.ID, "name": r.Name, "slug": r.Slug, "category_name": r.CategoryName, "category_slug": r.CategorySlug,
		"description": r.Description, "image_url": r.ImageURL, "image_attribution": r.ImageAttribution,
		"calories": r.Calories, "protein": r.Protein, "carbohydrates": r.Carbohydrates, "dietary_fiber": r.DietaryFiber,
		"total_fat": r.TotalFat, "dietary_type": r.DietaryType, "food_type": r.FoodType, "preparation_state": r.PreparationState,
		"per_unit": r.PerUnit, "is_verified": r.IsVerified, "popularity": r.Popularity, "created_at": r.CreatedAt,
	}
}

func (r *foodRow) fullJSON() map[string]any {
	m := r.cardJSON()
	m["category_id"] = r.CategoryID
	m["scientific_name"] = r.ScientificName
	m["image_source"] = r.ImageSource
	m["image_license"] = r.ImageLicense
	m["added_sugars"] = r.AddedSugars
	m["total_sugars"] = r.TotalSugars
	m["saturated_fat"] = r.SaturatedFat
	m["monounsaturated_fat"] = r.MonounsaturatedFat
	m["polyunsaturated_fat"] = r.PolyunsaturatedFat
	m["cholesterol"] = r.Cholesterol
	m["sodium"] = r.Sodium
	m["potassium"] = r.Potassium
	m["calcium"] = r.Calcium
	m["iron"] = r.Iron
	m["magnesium"] = r.Magnesium
	m["vitamin_a"] = r.VitaminA
	m["vitamin_b1"] = r.VitaminB1
	m["vitamin_b2"] = r.VitaminB2
	m["vitamin_b6"] = r.VitaminB6
	m["vitamin_b12"] = r.VitaminB12
	m["vitamin_c"] = r.VitaminC
	m["vitamin_d"] = r.VitaminD
	m["vitamin_e"] = r.VitaminE
	m["vitamin_k"] = r.VitaminK
	m["data_source"] = r.DataSource
	m["source_reference"] = r.SourceReference
	m["data_updated_at"] = r.DataUpdatedAt
	m["is_active"] = r.IsActive
	m["updated_at"] = r.UpdatedAt
	return m
}

func (s *Server) handleFoodLibraryMeta(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Admin.Query(r.Context(), `SELECT c.id::text, c.name, c.slug, COALESCE(c.description,''), COALESCE(c.icon,''), COALESCE(c.image_url,''),
		c.display_order, COUNT(f.id) FILTER (WHERE f.is_active)::int
		FROM fitness.food_categories c LEFT JOIN fitness.foods f ON f.category_id = c.id
		WHERE c.is_active = true GROUP BY c.id ORDER BY c.display_order, c.name`)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	cats := []map[string]any{}
	for rows.Next() {
		var id, name, slug, desc, icon, img string
		var order, count int
		if err := rows.Scan(&id, &name, &slug, &desc, &icon, &img, &order, &count); err != nil {
			writeErr(w, err)
			return
		}
		cats = append(cats, map[string]any{"id": id, "name": name, "slug": slug, "description": desc, "icon": icon, "image_url": img, "display_order": order, "food_count": count})
	}
	var total, verified, withImage int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*)::int,
		COUNT(*) FILTER (WHERE is_verified)::int,
		COUNT(*) FILTER (WHERE COALESCE(image_url,'') <> '')::int
		FROM fitness.foods WHERE is_active = true`).Scan(&total, &verified, &withImage)
	writeJSON(w, 200, map[string]any{
		"title": "Nutrition & Food Knowledge Center", "categories": cats,
		"stats": map[string]any{"foods": total, "verified": verified, "with_image": withImage, "categories": len(cats)},
		"tags": []map[string]any{
			{"key": "high_protein", "label": "High protein", "hint": "10 g or more protein per 100 g"},
			{"key": "low_calorie", "label": "Low calorie", "hint": "100 kcal or less per 100 g"},
			{"key": "high_fibre", "label": "High fibre", "hint": "4 g or more fibre per 100 g"},
			{"key": "high_calcium", "label": "High calcium", "hint": "150 mg or more calcium per 100 g"},
			{"key": "high_iron", "label": "High iron", "hint": "2 mg or more iron per 100 g"},
			{"key": "high_vitamin_c", "label": "High vitamin C", "hint": "20 mg or more vitamin C per 100 g"},
		},
	})
}

func foodTagClause(tag string) string {
	switch tag {
	case "high_protein":
		return "f.protein >= 10"
	case "low_calorie":
		return "f.calories <= 100"
	case "high_fibre":
		return "f.dietary_fiber >= 4"
	case "high_calcium":
		return "f.calcium >= 150"
	case "high_iron":
		return "f.iron >= 2"
	case "high_vitamin_c":
		return "f.vitamin_c >= 20"
	}
	return ""
}

func (s *Server) handleFoodLibraryList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"f.is_active = true", "c.is_active = true"}
	args := []any{}
	add := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		p := add("%" + search + "%")
		where = append(where, fmt.Sprintf("(f.name ILIKE %s OR COALESCE(f.scientific_name,'') ILIKE %s OR COALESCE(f.description,'') ILIKE %s)", p, p, p))
	}
	if cat := strings.TrimSpace(q.Get("category")); cat != "" {
		where = append(where, "c.slug = "+add(cat))
	}
	switch strings.ToLower(strings.TrimSpace(q.Get("diet"))) {
	case "veg", "vegetarian":
		where = append(where, "f.dietary_type IN ('vegetarian','vegan')")
	case "vegan":
		where = append(where, "f.dietary_type = 'vegan'")
	case "nonveg", "non-veg", "non_vegetarian", "non-vegetarian":
		where = append(where, "f.dietary_type = 'non_vegetarian'")
	}
	if tag := strings.TrimSpace(q.Get("tag")); tag != "" {
		if clause := foodTagClause(tag); clause != "" {
			where = append(where, clause)
		}
	}
	if v := strings.TrimSpace(q.Get("min_cal")); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			where = append(where, fmt.Sprintf("f.calories >= %s", add(n)))
		}
	}
	if v := strings.TrimSpace(q.Get("max_cal")); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			where = append(where, fmt.Sprintf("f.calories <= %s", add(n)))
		}
	}
	if v := strings.TrimSpace(q.Get("min_protein")); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			where = append(where, fmt.Sprintf("f.protein >= %s", add(n)))
		}
	}
	if v := strings.TrimSpace(q.Get("max_protein")); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			where = append(where, fmt.Sprintf("f.protein <= %s", add(n)))
		}
	}
	orderBy := "f.name ASC"
	switch strings.ToLower(strings.TrimSpace(q.Get("sort"))) {
	case "calories", "calories_asc":
		orderBy = "f.calories ASC NULLS LAST, f.name ASC"
	case "protein", "protein_desc":
		orderBy = "f.protein DESC NULLS LAST, f.name ASC"
	case "popularity", "popular":
		orderBy = "f.popularity DESC, f.name ASC"
	case "recent", "newest":
		orderBy = "f.created_at DESC, f.name ASC"
	case "name", "name_asc":
		orderBy = "f.name ASC"
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 {
		limit = 24
	}
	if limit > 60 {
		limit = 60
	}
	whereSQL := strings.Join(where, " AND ")
	baseFrom := ` FROM fitness.foods f JOIN fitness.food_categories c ON c.id = f.category_id WHERE ` + whereSQL
	var total int
	if err := s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*)::int`+baseFrom, args...).Scan(&total); err != nil {
		writeErr(w, err)
		return
	}
	offset := (page - 1) * limit
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.Admin.Query(r.Context(), `SELECT `+foodSelectCols+baseFrom+fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", orderBy, len(args)+1, len(args)+2), listArgs...)
	if err != nil {
		writeErr(w, err)
		return
	}
	defer rows.Close()
	foods := []map[string]any{}
	for rows.Next() {
		var f foodRow
		if err := f.scan(rows); err != nil {
			writeErr(w, err)
			return
		}
		foods = append(foods, f.cardJSON())
	}
	totalPages := (total + limit - 1) / limit
	writeJSON(w, 200, map[string]any{"foods": foods, "total": total, "page": page, "limit": limit, "total_pages": totalPages})
}

func (s *Server) handleFoodLibraryDetail(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	var f foodRow
	err := f.scan(s.db.Admin.QueryRow(r.Context(), `SELECT `+foodSelectCols+` FROM fitness.foods f JOIN fitness.food_categories c ON c.id = f.category_id WHERE f.slug = $1 AND f.is_active = true`, slug))
	if err != nil {
		if err == pgx.ErrNoRows {
			writeErr(w, fail(404, "Food not found."))
			return
		}
		writeErr(w, err)
		return
	}
	out := f.fullJSON()
	out["category"] = map[string]any{"name": f.CategoryName, "slug": f.CategorySlug}
	servings := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id::text, serving_name, quantity::float8, unit, equivalent_grams::float8, equivalent_ml::float8, is_default
		FROM fitness.food_serving_sizes WHERE food_id=$1 ORDER BY is_default DESC, sort_order, equivalent_grams NULLS LAST`, f.ID)
	if err == nil {
		for rows.Next() {
			var id, name, unit string
			var qty, grams, ml *float64
			var isDef bool
			if rows.Scan(&id, &name, &qty, &unit, &grams, &ml, &isDef) == nil {
				servings = append(servings, map[string]any{"id": id, "serving_name": name, "quantity": qty, "unit": unit, "equivalent_grams": grams, "equivalent_ml": ml, "is_default": isDef})
			}
		}
		rows.Close()
	}
	out["serving_sizes"] = servings
	benefits := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT title, description, COALESCE(evidence_reference,'') FROM fitness.food_benefits WHERE food_id=$1 ORDER BY sort_order`, f.ID)
	if err == nil {
		for rows.Next() {
			var title, desc, ref string
			if rows.Scan(&title, &desc, &ref) == nil {
				benefits = append(benefits, map[string]any{"title": title, "description": desc, "evidence_reference": ref})
			}
		}
		rows.Close()
	}
	out["benefits"] = benefits
	images := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT image_url, COALESCE(source,''), COALESCE(attribution,''), COALESCE(license,''), is_primary FROM fitness.food_images WHERE food_id=$1 ORDER BY is_primary DESC, created_at`, f.ID)
	if err == nil {
		for rows.Next() {
			var url, src, attr, lic string
			var primary bool
			if rows.Scan(&url, &src, &attr, &lic, &primary) == nil {
				images = append(images, map[string]any{"image_url": url, "source": src, "attribution": attr, "license": lic, "is_primary": primary})
			}
		}
		rows.Close()
	}
	out["images"] = images
	related := []map[string]any{}
	rows, err = s.db.Admin.Query(r.Context(), `SELECT `+foodSelectCols+` FROM fitness.foods f JOIN fitness.food_categories c ON c.id = f.category_id
		WHERE f.category_id=$1 AND f.id<>$2 AND f.is_active=true ORDER BY f.popularity DESC LIMIT 6`, f.CategoryID, f.ID)
	if err == nil {
		for rows.Next() {
			var rel foodRow
			if rel.scan(rows) == nil {
				related = append(related, rel.cardJSON())
			}
		}
		rows.Close()
	}
	out["related"] = related
	writeJSON(w, 200, map[string]any{"food": out})
}

func (s *Server) handleFoodLibraryHighlights(w http.ResponseWriter, r *http.Request) {
	fetch := func(where, order string, limit int) []map[string]any {
		list := []map[string]any{}
		rows, err := s.db.Admin.Query(r.Context(), `SELECT `+foodSelectCols+` FROM fitness.foods f JOIN fitness.food_categories c ON c.id = f.category_id
			WHERE f.is_active=true AND c.is_active=true `+where+` ORDER BY `+order+` LIMIT `+strconv.Itoa(limit))
		if err != nil {
			return list
		}
		defer rows.Close()
		for rows.Next() {
			var f foodRow
			if f.scan(rows) == nil {
				list = append(list, f.cardJSON())
			}
		}
		return list
	}
	articles := []map[string]any{}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT id::text, title, slug, category, COALESCE(excerpt,''), COALESCE(author_name,''), read_minutes, is_premium, COALESCE(cover_image,'')
		FROM fitness.content_articles WHERE is_published=true AND (category ILIKE '%nutrition%' OR title ILIKE '%nutrition%' OR title ILIKE '%protein%' OR title ILIKE '%BMI%') ORDER BY created_at DESC LIMIT 4`)
	if err == nil {
		for rows.Next() {
			var id, title, slug, cat, excerpt, author, cover string
			var mins int
			var prem bool
			if rows.Scan(&id, &title, &slug, &cat, &excerpt, &author, &mins, &prem, &cover) == nil {
				articles = append(articles, map[string]any{"id": id, "title": title, "slug": slug, "category": cat, "excerpt": excerpt, "author_name": author, "read_minutes": mins, "is_premium": prem, "cover_image": cover})
			}
		}
		rows.Close()
	}
	writeJSON(w, 200, map[string]any{
		"recent":      fetch("", "f.created_at DESC, f.popularity DESC", 6),
		"popular":     fetch("", "f.popularity DESC, f.name ASC", 8),
		"recommended": fetch("AND (f.protein >= 10 OR f.dietary_fiber >= 4 OR f.vitamin_c >= 30)", "f.popularity DESC", 6),
		"articles":    articles,
	})
}

// ---------- admin food library management ----------

func (s *Server) handleAdminFoodLibraryItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	if search := strings.TrimSpace(q.Get("q")); search != "" {
		args = append(args, "%"+search+"%")
		i := strconv.Itoa(len(args))
		where = append(where, fmt.Sprintf("(f.name ILIKE $%s OR f.slug ILIKE $%s)", i, i))
	}
	if cat := strings.TrimSpace(q.Get("category")); cat != "" {
		args = append(args, cat)
		where = append(where, fmt.Sprintf("c.slug = $%d", len(args)))
	}
	switch strings.TrimSpace(q.Get("flag")) {
	case "missing_image":
		where = append(where, "COALESCE(f.image_url,'') = ''")
	case "incomplete":
		where = append(where, "(f.calories IS NULL OR f.protein IS NULL OR f.carbohydrates IS NULL OR f.total_fat IS NULL OR COALESCE(f.image_url,'') = '')")
	case "unverified":
		where = append(where, "f.is_verified = false")
	case "inactive":
		where = append(where, "f.is_active = false")
	}
	rows, err := s.db.Admin.Query(r.Context(), `SELECT `+foodSelectCols+` FROM fitness.foods f JOIN fitness.food_categories c ON c.id=f.category_id WHERE `+strings.Join(where, " AND ")+` ORDER BY c.display_order, f.name LIMIT 500`, args...)
	if err != nil {
		writeErr(w, err)
		return
	}
	foods := []map[string]any{}
	for rows.Next() {
		var f foodRow
		if err := f.scan(rows); err != nil {
			rows.Close()
			writeErr(w, err)
			return
		}
		foods = append(foods, f.fullJSON())
	}
	rows.Close()
	cats := []map[string]any{}
	crows, err := s.db.Admin.Query(r.Context(), `SELECT c.id::text, c.name, c.slug, COALESCE(c.description,''), COALESCE(c.icon,''), c.display_order, c.is_active,
		(SELECT COUNT(*) FROM fitness.foods f WHERE f.category_id=c.id)::int FROM fitness.food_categories c ORDER BY c.display_order, c.name`)
	if err == nil {
		for crows.Next() {
			var id, name, slug, desc, icon string
			var order, count int
			var active bool
			if crows.Scan(&id, &name, &slug, &desc, &icon, &order, &active, &count) == nil {
				cats = append(cats, map[string]any{"id": id, "name": name, "slug": slug, "description": desc, "icon": icon, "display_order": order, "is_active": active, "food_count": count})
			}
		}
		crows.Close()
	}
	var total, missingImage, incomplete, unverified int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*)::int,
		COUNT(*) FILTER (WHERE COALESCE(image_url,'')='')::int,
		COUNT(*) FILTER (WHERE calories IS NULL OR protein IS NULL OR carbohydrates IS NULL OR total_fat IS NULL OR COALESCE(image_url,'')='')::int,
		COUNT(*) FILTER (WHERE is_verified=false)::int FROM fitness.foods`).Scan(&total, &missingImage, &incomplete, &unverified)
	writeJSON(w, 200, map[string]any{"foods": foods, "categories": cats,
		"stats": map[string]any{"total": total, "missing_images": missingImage, "incomplete": incomplete, "unverified": unverified}})
}

func slugifyFood(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "&", "and")
	re := regexp.MustCompile(`[^a-z0-9]+`)
	s = re.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func (s *Server) handleAdminFoodCategoryCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name         string `json:"name"`
		Slug         string `json:"slug"`
		Description  string `json:"description"`
		Icon         string `json:"icon"`
		ImageURL     string `json:"image_url"`
		DisplayOrder int    `json:"display_order"`
		IsActive     *bool  `json:"is_active"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 80 {
		writeErr(w, fail(400, "Category name must be 2 to 80 characters."))
		return
	}
	slug := slugifyFood(valOr(req.Slug, name))
	if slug == "" {
		writeErr(w, fail(400, "Enter a valid category slug."))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	var id string
	err := s.db.Admin.QueryRow(r.Context(), `INSERT INTO fitness.food_categories (name, slug, description, icon, image_url, display_order, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id::text`, name, slug, nullStr(req.Description), nullStr(req.Icon), nullStr(req.ImageURL), req.DisplayOrder, active).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			writeErr(w, fail(409, "A category with this slug already exists."))
			return
		}
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "slug": slug})
}

func (s *Server) handleAdminFoodCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		Name         *string `json:"name"`
		Description  *string `json:"description"`
		Icon         *string `json:"icon"`
		ImageURL     *string `json:"image_url"`
		DisplayOrder *int    `json:"display_order"`
		IsActive     *bool   `json:"is_active"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	if req.Name != nil && (len(strings.TrimSpace(*req.Name)) < 2 || len(*req.Name) > 80) {
		writeErr(w, fail(400, "Category name must be 2 to 80 characters."))
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `UPDATE fitness.food_categories SET
		name = COALESCE(NULLIF($2::text,''), name), description = COALESCE($3, description), icon = COALESCE($4, icon),
		image_url = COALESCE($5, image_url), display_order = COALESCE($6, display_order), is_active = COALESCE($7, is_active), updated_at=now()
		WHERE id=$1`, id, trimPtr(req.Name), req.Description, req.Icon, req.ImageURL, req.DisplayOrder, req.IsActive)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Category not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAdminFoodCategoryDelete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var count int
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT COUNT(*)::int FROM fitness.foods WHERE category_id=$1`, id).Scan(&count)
	if count > 0 {
		writeErr(w, fail(400, fmt.Sprintf("Move or delete the %d foods in this category first.", count)))
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `DELETE FROM fitness.food_categories WHERE id=$1`, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Category not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// editable food fields: json key -> database column and type (text, num, bool, int)
var foodFieldCols = map[string]struct {
	col string
	typ string
}{
	"name": {"name", "text"}, "category_id": {"category_id", "uuid"}, "description": {"description", "text"},
	"scientific_name": {"scientific_name", "text"}, "food_type": {"food_type", "text"}, "dietary_type": {"dietary_type", "text"},
	"preparation_state": {"preparation_state", "text"}, "per_unit": {"per_unit", "text"},
	"image_url": {"image_url", "text"}, "image_source": {"image_source", "text"}, "image_attribution": {"image_attribution", "text"}, "image_license": {"image_license", "text"},
	"calories": {"calories", "num"}, "protein": {"protein", "num"}, "carbohydrates": {"carbohydrates", "num"}, "dietary_fiber": {"dietary_fiber", "num"},
	"total_sugars": {"total_sugars", "num"}, "added_sugars": {"added_sugars", "num"}, "total_fat": {"total_fat", "num"}, "saturated_fat": {"saturated_fat", "num"},
	"monounsaturated_fat": {"monounsaturated_fat", "num"}, "polyunsaturated_fat": {"polyunsaturated_fat", "num"}, "cholesterol": {"cholesterol", "num"},
	"sodium": {"sodium", "num"}, "potassium": {"potassium", "num"}, "calcium": {"calcium", "num"}, "iron": {"iron", "num"}, "magnesium": {"magnesium", "num"},
	"vitamin_a": {"vitamin_a", "num"}, "vitamin_b1": {"vitamin_b1", "num"}, "vitamin_b2": {"vitamin_b2", "num"}, "vitamin_b6": {"vitamin_b6", "num"},
	"vitamin_b12": {"vitamin_b12", "num"}, "vitamin_c": {"vitamin_c", "num"}, "vitamin_d": {"vitamin_d", "num"}, "vitamin_e": {"vitamin_e", "num"}, "vitamin_k": {"vitamin_k", "num"},
	"data_source": {"data_source", "text"}, "source_reference": {"source_reference", "text"}, "data_updated_at": {"data_updated_at", "date"},
	"is_verified": {"is_verified", "bool"}, "is_active": {"is_active", "bool"}, "popularity": {"popularity", "int"},
}

func coerceFoodValue(typ string, raw any) (any, error) {
	if raw == nil {
		return nil, nil
	}
	switch typ {
	case "text", "uuid":
		s := strings.TrimSpace(fmt.Sprintf("%v", raw))
		if s == "" {
			return nil, nil
		}
		return s, nil
	case "date":
		s := strings.TrimSpace(fmt.Sprintf("%v", raw))
		if s == "" {
			return nil, nil
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return nil, fmt.Errorf("invalid date %q", s)
		}
		return s, nil
	case "num":
		switch v := raw.(type) {
		case float64:
			if v < 0 {
				return nil, fmt.Errorf("values cannot be negative")
			}
			return v, nil
		case json.Number:
			f, err := v.Float64()
			if err != nil || f < 0 {
				return nil, fmt.Errorf("invalid number")
			}
			return f, nil
		case string:
			s := strings.TrimSpace(v)
			if s == "" {
				return nil, nil
			}
			f, err := strconv.ParseFloat(s, 64)
			if err != nil || f < 0 {
				return nil, fmt.Errorf("invalid number %q", v)
			}
			return f, nil
		}
		return nil, fmt.Errorf("invalid number")
	case "bool":
		switch v := raw.(type) {
		case bool:
			return v, nil
		case string:
			return v == "true" || v == "1" || v == "yes", nil
		}
		return false, nil
	case "int":
		switch v := raw.(type) {
		case float64:
			return int(v), nil
		case json.Number:
			i, err := v.Int64()
			return int(i), err
		case string:
			i, err := strconv.Atoi(strings.TrimSpace(v))
			return i, err
		}
		return 0, nil
	}
	return raw, nil
}

func decodeFoodMap(r *http.Request) (map[string]any, error) {
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	dec.UseNumber()
	m := map[string]any{}
	if err := dec.Decode(&m); err != nil {
		return nil, fail(400, "Invalid request body")
	}
	return m, nil
}

func (s *Server) resolveCategoryID(r *http.Request, m map[string]any) (string, error) {
	if v, ok := m["category_id"]; ok && v != nil && strings.TrimSpace(fmt.Sprintf("%v", v)) != "" {
		var id string
		err := s.db.Admin.QueryRow(r.Context(), `SELECT id::text FROM fitness.food_categories WHERE id=$1`, fmt.Sprintf("%v", v)).Scan(&id)
		if err != nil {
			return "", fail(400, "Category not found.")
		}
		return id, nil
	}
	slug := strings.TrimSpace(fmt.Sprintf("%v", m["category_slug"]))
	if slug == "" || slug == "<nil>" {
		return "", fail(400, "Choose a food category.")
	}
	var id string
	err := s.db.Admin.QueryRow(r.Context(), `SELECT id::text FROM fitness.food_categories WHERE slug=$1`, slug).Scan(&id)
	if err != nil {
		return "", fail(400, "Category not found: "+slug)
	}
	return id, nil
}

func (s *Server) insertFood(r *http.Request, m map[string]any, updateExisting bool) (string, error) {
	name := strings.TrimSpace(fmt.Sprintf("%v", m["name"]))
	if len(name) < 2 || len(name) > 120 {
		return "", fail(400, "Food name must be 2 to 120 characters.")
	}
	catID, err := s.resolveCategoryID(r, m)
	if err != nil {
		return "", err
	}
	slug := slugifyFood(fmt.Sprintf("%v", m["slug"]))
	if slug == "" || slug == "<nil>" {
		slug = slugifyFood(name)
	}
	if slug == "" {
		return "", fail(400, "Could not build a slug from the food name.")
	}
	cols := []string{"category_id", "name", "slug"}
	vals := []any{catID, name, slug}
	ph := []string{"$1", "$2", "$3"}
	for key, meta := range foodFieldCols {
		if key == "name" || key == "category_id" {
			continue
		}
		raw, ok := m[key]
		if !ok {
			continue
		}
		v, err := coerceFoodValue(meta.typ, raw)
		if err != nil {
			return "", fail(400, key+": "+err.Error())
		}
		if key == "dietary_type" {
			if v != nil && v != "vegan" && v != "vegetarian" && v != "non_vegetarian" {
				return "", fail(400, "dietary_type must be vegan, vegetarian or non_vegetarian.")
			}
		}
		cols = append(cols, meta.col)
		vals = append(vals, v)
		ph = append(ph, "$"+strconv.Itoa(len(vals)))
	}
	var id string
	if updateExisting {
		set := []string{}
		for i := 1; i < len(cols); i++ {
			set = append(set, fmt.Sprintf("%s = EXCLUDED.%s", cols[i], cols[i]))
		}
		err = s.db.Admin.QueryRow(r.Context(), `INSERT INTO fitness.foods (`+strings.Join(cols, ",")+`) VALUES (`+strings.Join(ph, ",")+`)
			ON CONFLICT (slug) DO UPDATE SET `+strings.Join(set, ", ")+`, updated_at=now() RETURNING id::text`, vals...).Scan(&id)
		if err != nil {
			return "", err
		}
	} else {
		err = s.db.Admin.QueryRow(r.Context(), `INSERT INTO fitness.foods (`+strings.Join(cols, ",")+`) VALUES (`+strings.Join(ph, ",")+`) RETURNING id::text`, vals...).Scan(&id)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				return "", fail(409, "A food with this slug already exists.")
			}
			return "", err
		}
	}
	if sv, ok := m["serving_sizes"].([]any); ok && len(sv) > 0 {
		for i, raw := range sv {
			sm, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			name := strings.TrimSpace(fmt.Sprintf("%v", sm["serving_name"]))
			if name == "" {
				continue
			}
			qty, _ := coerceFoodValue("num", sm["quantity"])
			grams, _ := coerceFoodValue("num", sm["equivalent_grams"])
			ml, _ := coerceFoodValue("num", sm["equivalent_ml"])
			isDef, _ := coerceFoodValue("bool", sm["is_default"])
			if qty == nil {
				qty = 1.0
			}
			_, _ = s.db.Admin.Exec(r.Context(), `INSERT INTO fitness.food_serving_sizes (food_id, serving_name, quantity, unit, equivalent_grams, equivalent_ml, is_default, sort_order)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, id, name, qty, valOr(strings.TrimSpace(fmt.Sprintf("%v", sm["unit"])), "g"), grams, ml, isDef, i)
		}
	}
	return id, nil
}

func (s *Server) handleAdminFoodCreate(w http.ResponseWriter, r *http.Request) {
	m, err := decodeFoodMap(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	id, err := s.insertFood(r, m, false)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

func (s *Server) handleAdminFoodUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	m, err := decodeFoodMap(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	set := []string{}
	args := []any{id}
	for key, raw := range m {
		if key == "slug" {
			slug := slugifyFood(fmt.Sprintf("%v", raw))
			if slug != "" {
				args = append(args, slug)
				set = append(set, fmt.Sprintf("slug=$%d", len(args)))
			}
			continue
		}
		if key == "category_slug" || key == "category_id" {
			continue
		}
		meta, ok := foodFieldCols[key]
		if !ok {
			continue
		}
		v, cerr := coerceFoodValue(meta.typ, raw)
		if cerr != nil {
			writeErr(w, fail(400, key+": "+cerr.Error()))
			return
		}
		if key == "dietary_type" && v != nil && v != "vegan" && v != "vegetarian" && v != "non_vegetarian" {
			writeErr(w, fail(400, "dietary_type must be vegan, vegetarian or non_vegetarian."))
			return
		}
		if key == "name" && v == nil {
			writeErr(w, fail(400, "Food name cannot be empty."))
			return
		}
		args = append(args, v)
		set = append(set, fmt.Sprintf("%s=$%d", meta.col, len(args)))
	}
	if _, ok := m["category_id"]; ok {
		cid, cerr := s.resolveCategoryID(r, m)
		if cerr != nil {
			writeErr(w, cerr)
			return
		}
		args = append(args, cid)
		set = append(set, fmt.Sprintf("category_id=$%d", len(args)))
	}
	if len(set) == 0 {
		writeErr(w, fail(400, "No fields to update."))
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `UPDATE fitness.foods SET `+strings.Join(set, ", ")+`, updated_at=now() WHERE id=$1`, args...)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			writeErr(w, fail(409, "A food with this slug already exists."))
			return
		}
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Food not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAdminFoodDelete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `DELETE FROM fitness.foods WHERE id=$1`, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Food not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAdminFoodVerify(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		IsVerified bool `json:"is_verified"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `UPDATE fitness.foods SET is_verified=$2, updated_at=now() WHERE id=$1`, id, req.IsVerified)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Food not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "is_verified": req.IsVerified})
}

func (s *Server) handleAdminFoodImage(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		writeErr(w, fail(400, "Upload a PNG, JPG or WebP file up to 5 MB."))
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		file, _, err = r.FormFile("photo")
	}
	if err != nil {
		writeErr(w, fail(400, "Choose an image file."))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 5<<20+1))
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(data) == 0 || len(data) > 5<<20 {
		writeErr(w, fail(400, "Image must be between 1 byte and 5 MB."))
		return
	}
	ext := ""
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/webp":
		ext = ".webp"
	default:
		writeErr(w, fail(400, "Only PNG, JPG and WebP images are allowed."))
		return
	}
	var url string
	if s.cfg.CloudinaryConfigured() {
		cdnURL, cerr := s.uploadToCloudinary(r.Context(), data, "foods")
		if cerr != nil {
			log.Printf("cloudinary food image upload failed: %v", cerr)
			writeErr(w, fail(502, "Could not upload the image to image storage. Please try again."))
			return
		}
		url = cdnURL
	} else {
		dir := filepath.Join(s.cfg.UploadDir, "foods")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			writeErr(w, err)
			return
		}
		filename := id.String() + "-" + randomHex(6) + ext
		if err := os.WriteFile(filepath.Join(dir, filename), data, 0o644); err != nil {
			writeErr(w, err)
			return
		}
		url = "/api/backend/uploads/foods/" + filename
	}
	if _, err := s.db.Admin.Exec(r.Context(), `UPDATE fitness.foods SET image_url=$2, image_source='Uploaded by admin', updated_at=now() WHERE id=$1`, id, url); err != nil {
		writeErr(w, err)
		return
	}
	_, _ = s.db.Admin.Exec(r.Context(), `UPDATE fitness.food_images SET is_primary=false WHERE food_id=$1`, id)
	_, _ = s.db.Admin.Exec(r.Context(), `INSERT INTO fitness.food_images (food_id, image_url, source, attribution, license, is_primary) VALUES ($1,$2,'Uploaded by admin','JourneyFitDaily','Internal upload',true)`, id, url)
	writeJSON(w, 200, map[string]any{"image_url": url})
}

func (s *Server) handleAdminFoodServingAdd(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	var req struct {
		ServingName     string   `json:"serving_name"`
		Quantity        *float64 `json:"quantity"`
		Unit            string   `json:"unit"`
		EquivalentGrams *float64 `json:"equivalent_grams"`
		EquivalentML    *float64 `json:"equivalent_ml"`
		IsDefault       bool     `json:"is_default"`
	}
	if err := decodeBody(w, r, &req); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(req.ServingName)
	if name == "" || len(name) > 80 {
		writeErr(w, fail(400, "Serving name is required (max 80 characters)."))
		return
	}
	if req.EquivalentGrams == nil && req.EquivalentML == nil {
		writeErr(w, fail(400, "Enter equivalent grams or millilitres for this serving."))
		return
	}
	if (req.EquivalentGrams != nil && *req.EquivalentGrams <= 0) || (req.EquivalentML != nil && *req.EquivalentML <= 0) {
		writeErr(w, fail(400, "Serving weight must be greater than zero."))
		return
	}
	qty := 1.0
	if req.Quantity != nil && *req.Quantity > 0 {
		qty = *req.Quantity
	}
	var exists bool
	_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.foods WHERE id=$1)`, id).Scan(&exists)
	if !exists {
		writeErr(w, fail(404, "Food not found."))
		return
	}
	var sid string
	err = s.db.Admin.QueryRow(r.Context(), `INSERT INTO fitness.food_serving_sizes (food_id, serving_name, quantity, unit, equivalent_grams, equivalent_ml, is_default)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id::text`, id, name, qty, valOr(strings.TrimSpace(req.Unit), "serving"), req.EquivalentGrams, req.EquivalentML, req.IsDefault).Scan(&sid)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"id": sid})
}

func (s *Server) handleAdminFoodServingDelete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUID(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	tag, err := s.db.Admin.Exec(r.Context(), `DELETE FROM fitness.food_serving_sizes WHERE id=$1`, id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, fail(404, "Serving size not found."))
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleAdminFoodImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Format string           `json:"format"`
		CSV    string           `json:"csv"`
		Items  []map[string]any `json:"items"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&req); err != nil {
		writeErr(w, fail(400, "Invalid import body."))
		return
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		if req.CSV != "" {
			format = "csv"
		} else {
			format = "json"
		}
	}
	items := req.Items
	if format == "csv" {
		cr := csv.NewReader(strings.NewReader(req.CSV))
		cr.FieldsPerRecord = -1
		records, err := cr.ReadAll()
		if err != nil {
			writeErr(w, fail(400, "Could not read CSV: "+err.Error()))
			return
		}
		if len(records) < 2 {
			writeErr(w, fail(400, "CSV needs a header row and at least one food row."))
			return
		}
		headers := make([]string, len(records[0]))
		for i, h := range records[0] {
			headers[i] = strings.ToLower(strings.TrimSpace(h))
		}
		for _, rec := range records[1:] {
			m := map[string]any{}
			for i, v := range rec {
				if i < len(headers) && headers[i] != "" {
					m[headers[i]] = strings.TrimSpace(v)
				}
			}
			items = append(items, m)
		}
	}
	if len(items) == 0 {
		writeErr(w, fail(400, "Add at least one food record to import."))
		return
	}
	if len(items) > 500 {
		writeErr(w, fail(400, "Import up to 500 rows at a time."))
		return
	}
	created, updated, failed := 0, 0, []string{}
	for i, item := range items {
		slug := slugifyFood(fmt.Sprintf("%v", item["slug"]))
		name := strings.TrimSpace(fmt.Sprintf("%v", item["name"]))
		if slug == "" {
			slug = slugifyFood(name)
		}
		if slug == "" {
			failed = append(failed, fmt.Sprintf("row %d: missing name", i+1))
			continue
		}
		item["slug"] = slug
		var exists bool
		_ = s.db.Admin.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM fitness.foods WHERE slug=$1)`, slug).Scan(&exists)
		// CSV rows usually use a category slug header; JSON may use category_slug.
		if _, ok := item["category_slug"]; !ok {
			if c, ok := item["category"]; ok {
				item["category_slug"] = c
			}
		}
		_, err := s.insertFood(r, item, exists)
		if err != nil {
			msg := err.Error()
			failed = append(failed, fmt.Sprintf("row %d (%s): %s", i+1, name, msg))
			continue
		}
		if exists {
			updated++
		} else {
			created++
		}
	}
	writeJSON(w, 200, map[string]any{"created": created, "updated": updated, "failed": failed})
}

func trimPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	return &v
}
