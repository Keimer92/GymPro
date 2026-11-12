package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"gympro/internal/apperr"
	"gympro/internal/models"

	"github.com/google/uuid"
)

type ProductService struct {
	db     *sql.DB
	client *http.Client
}

func NewProductService(database *sql.DB) *ProductService {
	return &ProductService{db: database, client: &http.Client{}}
}

const productColumns = `id, name, description, price, cost, stock, min_stock, barcode, category, image_url,
            CAST(created_at AS TEXT) as created_at, CAST(updated_at AS TEXT) as updated_at,
            CAST(deleted_at AS TEXT) as deleted_at, 'pending' as sync_status`

func scanProduct(row interface{ Scan(...any) error }) (models.Product, error) {
	var (
		p    models.Product
		desc sql.NullString
		cost sql.NullFloat64
		minS sql.NullInt64
		bc   sql.NullString
		cat  sql.NullString
		img  sql.NullString
	)
	err := row.Scan(&p.ID, &p.Name, &desc, &p.Price, &cost, &p.Stock, &minS, &bc, &cat, &img,
		&p.CreatedAt, &p.UpdatedAt, &p.DeletedAt, &p.SyncStatus)
	p.Description, p.Cost, p.MinStock = str(desc), f64p(cost), i64p(minS)
	p.Barcode, p.Category, p.ImageURL = str(bc), str(cat), str(img)
	return p, err
}

func (s *ProductService) GetProducts() ([]models.Product, error) {
	rows, err := s.db.Query("SELECT " + productColumns + " FROM products WHERE deleted_at IS NULL")
	if err != nil {
		return nil, apperr.Database(err)
	}
	defer rows.Close()

	out := []models.Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, apperr.Database(err)
		}
		out = append(out, p)
	}
	return out, apperr.Database(rows.Err())
}

func (s *ProductService) GetProductsPaginated(page, pageSize *int64, search, category *string) (models.PaginatedProducts, error) {
	p := int64(1)
	if page != nil {
		p = *page
	}
	if p < 1 {
		p = 1
	}
	ps := int64(50)
	if pageSize != nil {
		ps = *pageSize
	}
	if ps < 10 {
		ps = 10
	}
	if ps > 200 {
		ps = 200
	}
	offset := (p - 1) * ps

	var pattern *string
	if search != nil {
		pattern = ptr("%" + *search + "%")
	}
	hasCategory := category != nil && *category != "all"

	filter := ""
	var args []any
	if pattern != nil {
		filter += " AND (name LIKE ? OR barcode LIKE ? OR description LIKE ?)"
		args = append(args, *pattern, *pattern, *pattern)
	}
	if hasCategory {
		filter += " AND category = ?"
		args = append(args, *category)
	}

	total, err := scanCount(s.db, "SELECT COUNT(*) FROM products WHERE deleted_at IS NULL"+filter, args...)
	if err != nil {
		return models.PaginatedProducts{}, apperr.Database(err)
	}

	rows, err := s.db.Query(
		"SELECT "+productColumns+" FROM products WHERE deleted_at IS NULL"+filter+" ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(append([]any{}, args...), ps, offset)...,
	)
	if err != nil {
		return models.PaginatedProducts{}, apperr.Database(err)
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		item, err := scanProduct(rows)
		if err != nil {
			return models.PaginatedProducts{}, apperr.Database(err)
		}
		products = append(products, item)
	}
	if err := rows.Err(); err != nil {
		return models.PaginatedProducts{}, apperr.Database(err)
	}

	return models.PaginatedProducts{
		Products:   products,
		Total:      total,
		Page:       p,
		PageSize:   ps,
		TotalPages: ceilDiv(total, ps),
	}, nil
}

func (s *ProductService) CreateProduct(product models.CreateProductDto) (models.Product, error) {
	minStock := int64(5)
	if product.MinStock != nil {
		minStock = *product.MinStock
	}

	created, err := scanProduct(s.db.QueryRow(`
        INSERT INTO products (id, name, description, price, cost, stock, min_stock, barcode, category, image_url, sync_status)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending')
        RETURNING `+productColumns,
		uuid.NewString(), product.Name, nullStr(product.Description), product.Price,
		nullF64(product.Cost), product.Stock, minStock, nullStr(product.Barcode),
		nullStr(product.Category), nullStr(product.ImageURL),
	))
	if err != nil {
		return models.Product{}, apperr.Database(err)
	}
	return created, nil
}

func (s *ProductService) UpdateProduct(id string, product models.UpdateProductDto) (models.Product, error) {
	existing, err := scanProduct(s.db.QueryRow(
		"SELECT "+productColumns+" FROM products WHERE id = ?", id))
	if err != nil {
		return models.Product{}, apperr.Database(err)
	}

	name := derefOr(product.Name, existing.Name)
	description := firstNonNullStr(product.Description, existing.Description)
	price := derefOrF(product.Price, existing.Price)
	cost := firstNonNullF(product.Cost, existing.Cost)
	stock := existing.Stock
	if product.Stock != nil {
		stock = *product.Stock
	}
	minStock := firstNonNullI(product.MinStock, existing.MinStock)
	barcode := firstNonNullStr(product.Barcode, existing.Barcode)
	category := firstNonNullStr(product.Category, existing.Category)
	imageURL := firstNonNullStr(product.ImageURL, existing.ImageURL)

	updated, err := scanProduct(s.db.QueryRow(`
        UPDATE products
        SET name = ?, description = ?, price = ?, cost = ?, stock = ?, min_stock = ?,
            barcode = ?, category = ?, image_url = ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending'
        WHERE id = ?
        RETURNING `+productColumns,
		name, nullStr(description), price, nullF64(cost), stock, nullI64(minStock),
		nullStr(barcode), nullStr(category), nullStr(imageURL), id,
	))
	if err != nil {
		return models.Product{}, apperr.Database(err)
	}
	return updated, nil
}

func (s *ProductService) DeleteProduct(id string) error {
	_, err := s.db.Exec(
		"UPDATE products SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?", id)
	return apperr.Database(err)
}

func (s *ProductService) UpdateProductStock(id string, amount int64, operation string) error {
	op := "-"
	if operation == "add" {
		op = "+"
	}
	_, err := s.db.Exec(
		"UPDATE products SET stock = stock "+op+" ?, updated_at = CURRENT_TIMESTAMP, sync_status = 'pending' WHERE id = ?",
		amount, id)
	return apperr.Database(err)
}

const openFoodFactsUA = "GymManagementApp - Windows - Version 1.0"

func (s *ProductService) fetchJSON(rawURL string, params url.Values) (map[string]any, error) {
	full := rawURL
	if len(params) > 0 {
		full += "?" + params.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, full, nil)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	req.Header.Set("User-Agent", openFoodFactsUA)

	res, err := s.client.Do(req)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, nil
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, apperr.InternalText(err.Error())
	}

	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, apperr.InternalText(err.Error())
	}
	return out, nil
}

func (s *ProductService) SearchProductImage(query string) ([]string, error) {
	params := url.Values{}
	params.Set("search_terms", query)
	params.Set("search_simple", "1")
	params.Set("action", "process")
	params.Set("json", "1")

	jsonBody, err := s.fetchJSON("https://world.openfoodfacts.org/cgi/search.pl", params)
	if err != nil {
		return nil, err
	}
	if jsonBody == nil {
		return []string{}, nil
	}

	images := []string{}
	raw, _ := jsonBody["products"].([]any)
	for i, v := range raw {
		if i >= 8 {
			break
		}
		product, ok := v.(map[string]any)
		if !ok {
			continue
		}
		imageURL := firstNonEmptyStr(product, "image_front_url", "image_url")
		if imageURL == "" {
			continue
		}
		seen := false
		for _, existing := range images {
			if existing == imageURL {
				seen = true
				break
			}
		}
		if !seen {
			images = append(images, imageURL)
		}
	}
	return images, nil
}

type ExternalProductInfo struct {
	Name     *string `json:"name"`
	ImageURL *string `json:"image_url"`
}

func (s *ProductService) GetProductInfoByBarcode(barcode string) (*ExternalProductInfo, error) {
	jsonBody, err := s.fetchJSON(
		"https://world.openfoodfacts.org/api/v0/product/"+url.PathEscape(barcode)+".json", nil)
	if err != nil {
		return nil, err
	}
	if jsonBody == nil {
		return nil, nil
	}

	product, ok := jsonBody["product"].(map[string]any)
	if !ok {
		return nil, nil
	}

	brands := cleanOFFString(product, "brands")
	name := cleanOFFString(product, "product_name")
	if name == "" {
		name = cleanOFFString(product, "product_name_es")
	}
	if name == "" {
		name = cleanOFFString(product, "product_name_en")
	}

	var words []string
	seen := map[string]bool{}
	for _, component := range []string{brands, name} {
		for _, word := range strings.Fields(component) {
			lower := strings.ToLower(word)
			if seen[lower] {
				continue
			}
			words = append(words, capitalizeFirst(word))
			seen[lower] = true
		}
	}

	var finalName *string
	if joined := strings.Join(words, " "); joined != "" {
		finalName = ptr(joined)
	}

	imageURL := firstNonEmptyStr(product, "image_front_url", "image_url")
	var imageURLPtr *string
	if imageURL != "" {
		imageURLPtr = ptr(imageURL)
	}

	return &ExternalProductInfo{Name: finalName, ImageURL: imageURLPtr}, nil
}

func firstNonEmptyStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func cleanOFFString(m map[string]any, key string) string {
	v, ok := m[key].(string)
	if !ok {
		return ""
	}
	return strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(v)
}

func capitalizeFirst(word string) string {
	runes := []rune(word)
	if len(runes) == 0 {
		return ""
	}
	return strings.ToUpper(string(runes[0])) + strings.ToLower(string(runes[1:]))
}

func firstNonNullF(vals ...*float64) *float64 {
	for _, v := range vals {
		if v != nil {
			return v
		}
	}
	return nil
}

func firstNonNullI(vals ...*int64) *int64 {
	for _, v := range vals {
		if v != nil {
			return v
		}
	}
	return nil
}

func scanCount(database *sql.DB, query string, args ...any) (int64, error) {
	var total int64
	err := database.QueryRow(query, args...).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("%w", err)
	}
	return total, nil
}
