// Package service provides product search synchronization with Meilisearch.
// Sync is driven by Asynq tasks triggered on product CRUD events, targeting <5s delay.
package service

import (
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/shared/meili"
	"github.com/travel-booking/server/internal/shared/search"
	"github.com/travel-booking/server/internal/shared/utils"
)

// Asynq task type constants for Meilisearch sync operations.
const (
	TaskTypeSyncProduct     = "meili:sync_product"
	TaskTypeDeleteProduct   = "meili:delete_product"
	TaskTypeSyncSuggestions = "meili:sync_suggestions"
)

// SearchSyncService handles synchronizing product data to Meilisearch.
type SearchSyncService struct {
	meiliClient *meili.Client
	db          *gorm.DB
	asynqCli    *asynq.Client
	logger      *zap.Logger
	ts          *search.TenantSearch
}

// NewSearchSyncService creates a new SearchSyncService.
func NewSearchSyncService(meiliClient *meili.Client, db *gorm.DB, logger *zap.Logger, asynqCli ...*asynq.Client) *SearchSyncService {
	var cli *asynq.Client
	if len(asynqCli) > 0 {
		cli = asynqCli[0]
	}
	return &SearchSyncService{
		meiliClient: meiliClient,
		db:          db,
		asynqCli:    cli,
		logger:      logger,
		ts:          search.NewTenantSearch(),
	}
}

// ProductIndexRow represents a product row fetched from DB for indexing.
type ProductIndexRow struct {
	ID                   int64    `json:"id"`
	TenantID             int64    `json:"tenant_id"`
	ProductNo            string   `json:"product_no"`
	ProductName          string   `json:"product_name"`
	CategoryID           int64    `json:"category_id"`
	ProductType          string   `json:"product_type"`
	DestinationCountryID *int64   `json:"destination_country_id"`
	Continent            string   `json:"continent"`
	VisaType             string   `json:"visa_type"`
	OriginCity           string   `json:"origin_city"`
	DestinationCities    string   `json:"destination_cities"`
	DestinationTags      string   `json:"destination_tags"`
	Days                 int      `json:"days"`
	Nights               int      `json:"nights"`
	TransportMode        string   `json:"transport_mode"`
	AdultPrice           int      `json:"adult_price"`
	CoverImage           string   `json:"cover_image"`
	Summary              string   `json:"summary"`
	Status               string   `json:"status"`
	SupplierID           *int64   `json:"supplier_id"`
	OrderCount           int      `json:"order_count"`
	ViewCount            int      `json:"view_count"`
	SatisfactionRate     *float64 `json:"satisfaction_rate"`
	ProductGrade         string   `json:"product_grade"`
}

// SyncProductIndexPayload is the Asynq task payload for syncing a product.
type SyncProductIndexPayload struct {
	TenantID  int64 `json:"tenant_id"`
	ProductID int64 `json:"product_id"`
}

// SyncProduct fetches a product by ID and syncs it to the tenant's Meilisearch index.
// This is the handler for Asynq TaskTypeSyncProduct tasks.
func (s *SearchSyncService) SyncProduct(tenantID, productID int64) error {
	indexUID := s.ts.ProductIndexName(tenantID)

	var row ProductIndexRow
	err := s.db.Table("product").
		Select(`
			id, product_no, product_name, category_id, product_type,
			destination_country_id, tenant_id, origin_city, destination_cities, destination_tags,
			days, nights, transport_mode, cover_image, summary, status,
			supplier_id, commission_rate, order_count, view_count, satisfaction_rate, product_grade
		`).
		Joins("LEFT JOIN country ON country.id = product.destination_country_id").
		Where("product.id = ? AND product.tenant_id = ? AND product.status = ?", productID, tenantID, "approved").
		Scan(&row).Error
	if err != nil {
		return fmt.Errorf("fetch product %d: %w", productID, err)
	}

	if row.ID == 0 {
		// Product not found or not approved — delete from index if present
		return s.DeleteProduct(tenantID, productID)
	}

	// Fetch continent and visa_type from country table
	if row.DestinationCountryID != nil {
		var countryInfo struct {
			Continent string
			VisaType  string
		}
		if err := s.db.Table("country").
			Select("continent, visa_type").
			Where("id = ?", *row.DestinationCountryID).
			Scan(&countryInfo).Error; err == nil {
			row.Continent = countryInfo.Continent
			row.VisaType = countryInfo.VisaType
		}
	}

	// Fetch adult_price from next_departure or price_rule
	var adultPrice int
	err = s.db.Table("departure_date").
		Select("adult_price").
		Where("product_id = ? AND status = ? AND departure_date >= CURRENT_DATE", productID, "open").
		Order("departure_date ASC").
		Limit(1).
		Scan(&adultPrice).Error
	if err == nil && adultPrice > 0 {
		row.AdultPrice = adultPrice
	}

	doc := s.buildProductDocument(row)
	doc["tenant_id"] = tenantID
	if err := s.meiliClient.AddDocuments(indexUID, []map[string]interface{}{doc}); err != nil {
		return fmt.Errorf("index product %d to %s: %w", productID, indexUID, err)
	}

	s.logger.Debug("synced product to Meilisearch", zap.Int64("product_id", productID), zap.Int64("tenant_id", tenantID), zap.String("index", indexUID))
	return nil
}

// DeleteProduct removes a product from the tenant's Meilisearch index.
// This is the handler for Asynq TaskTypeDeleteProduct tasks.
func (s *SearchSyncService) DeleteProduct(tenantID, productID int64) error {
	indexUID := s.ts.ProductIndexName(tenantID)
	if err := s.meiliClient.DeleteDocument(indexUID, fmt.Sprintf("%d", productID)); err != nil {
		return fmt.Errorf("delete product %d from %s: %w", productID, indexUID, err)
	}
	s.logger.Debug("deleted product from Meilisearch", zap.Int64("product_id", productID), zap.Int64("tenant_id", tenantID), zap.String("index", indexUID))
	return nil
}

// SyncProductFromPayload parses an Asynq payload and syncs the product.
func (s *SearchSyncService) SyncProductFromPayload(payload []byte) error {
	var p SyncProductIndexPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("unmarshal sync payload: %w", err)
	}
	return s.SyncProduct(p.TenantID, p.ProductID)
}

// DeleteProductFromPayload parses an Asynq payload and deletes the product.
func (s *SearchSyncService) DeleteProductFromPayload(payload []byte) error {
	var p SyncProductIndexPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return fmt.Errorf("unmarshal delete payload: %w", err)
	}
	return s.DeleteProduct(p.TenantID, p.ProductID)
}

// EnqueueSyncProduct enqueues an Asynq task to sync a product to Meilisearch.
func (s *SearchSyncService) EnqueueSyncProduct(tenantID, productID int64) error {
	if s.asynqCli == nil {
		return nil // best-effort: no async client configured
	}
	payload := SyncProductIndexPayload{TenantID: tenantID, ProductID: productID}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sync payload: %w", err)
	}
	if _, err := s.asynqCli.Enqueue(asynq.NewTask(TaskTypeSyncProduct, data)); err != nil {
		return fmt.Errorf("enqueue sync product: %w", err)
	}
	return nil
}

// EnqueueDeleteProduct enqueues an Asynq task to delete a product from Meilisearch.
func (s *SearchSyncService) EnqueueDeleteProduct(tenantID, productID int64) error {
	if s.asynqCli == nil {
		return nil
	}
	payload := SyncProductIndexPayload{TenantID: tenantID, ProductID: productID}
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal delete payload: %w", err)
	}
	if _, err := s.asynqCli.Enqueue(asynq.NewTask(TaskTypeDeleteProduct, data)); err != nil {
		return fmt.Errorf("enqueue delete product: %w", err)
	}
	return nil
}

// SyncAllProducts performs a full re-index of all approved products, grouped by tenant.
// Used during initial setup or re-index scenarios.
func (s *SearchSyncService) SyncAllProducts() error {
	var rows []ProductIndexRow
	err := s.db.Table("product").
		Select(`
			product.id, product.tenant_id, product_no, product_name, category_id, product_type,
			destination_country_id, origin_city, destination_cities, destination_tags,
			days, nights, transport_mode, cover_image, summary, status,
			supplier_id, order_count, view_count, satisfaction_rate, product_grade,
			country.continent, country.visa_type
		`).
		Joins("LEFT JOIN country ON country.id = product.destination_country_id").
		Where("product.status = ?", "approved").
		Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("fetch all products: %w", err)
	}

	// Group by tenant index
	docsByTenant := make(map[int64][]map[string]interface{})
	for _, row := range rows {
		// Fetch adult_price for each product
		var adultPrice int
		s.db.Table("departure_date").
			Select("adult_price").
			Where("product_id = ? AND status = ? AND departure_date >= CURRENT_DATE", row.ID, "open").
			Order("departure_date ASC").
			Limit(1).
			Scan(&adultPrice)
		row.AdultPrice = adultPrice

		doc := s.buildProductDocument(row)
		doc["tenant_id"] = row.TenantID
		docsByTenant[row.TenantID] = append(docsByTenant[row.TenantID], doc)
	}

	for tenantID, docs := range docsByTenant {
		indexUID := s.ts.ProductIndexName(tenantID)
		if len(docs) > 0 {
			if err := s.meiliClient.AddDocuments(indexUID, docs); err != nil {
				return fmt.Errorf("bulk index products to %s: %w", indexUID, err)
			}
		}
	}

	s.logger.Info("full product re-index completed", zap.Int("count", len(rows)))
	return nil
}

// SyncSuggestions rebuilds the suggestion index for a tenant from product data.
// It aggregates product names and destination cities into a tenant-scoped suggestions index.
func (s *SearchSyncService) SyncSuggestions(tenantID int64) error {
	type suggestSource struct {
		ID                   int64
		ProductName          string
		OriginCity           string
		DestinationCities    string
		DestinationCountryID *int64
		OrderCount           int
		ViewCount            int
	}

	var rows []suggestSource
	err := s.db.Table("product").
		Select("id, product_name, origin_city, destination_cities, destination_country_id, order_count, view_count").
		Where("tenant_id = ? AND status = ?", tenantID, "approved").
		Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("fetch suggestion sources: %w", err)
	}

	indexUID := s.ts.SuggestionsIndexName(tenantID)

	var docs []map[string]interface{}
	seen := make(map[string]struct{})
	addDoc := func(doc map[string]interface{}) {
		text, _ := doc["text"].(string)
		typ, _ := doc["type"].(string)
		key := typ + ":" + text
		if text == "" || typ == "" {
			return
		}
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		docs = append(docs, doc)
	}

	for _, row := range rows {
		weight := row.OrderCount + row.ViewCount
		if weight <= 0 {
			weight = 1
		}
		addDoc(s.buildSuggestDocument(fmt.Sprintf("product:%d:%d", tenantID, row.ID), "product_name", row.ProductName, "", 0, weight))
		addDoc(s.buildSuggestDocument(fmt.Sprintf("origin:%d:%d", tenantID, row.ID), "origin_city", row.OriginCity, "", 0, weight))

		if row.DestinationCities != "" && row.DestinationCities != "null" {
			cities := utils.ParseStringArray(json.RawMessage(row.DestinationCities))
			for _, city := range cities {
				addDoc(s.buildSuggestDocument(fmt.Sprintf("city:%d:%d:%s", tenantID, row.ID, city), "destination_city", city, "", 0, weight))
			}
		}
	}

	if err := s.meiliClient.EnsureIndex(meili.IndexConfig{
		UID:             indexUID,
		PrimaryKey:      "id",
		SearchableAttrs: []string{"text"},
		FilterableAttrs: []string{"type"},
		SortableAttrs:   []string{"weight"},
	}); err != nil {
		return fmt.Errorf("ensure suggestions index: %w", err)
	}

	if len(docs) > 0 {
		if err := s.meiliClient.AddDocuments(indexUID, docs); err != nil {
			return fmt.Errorf("index suggestions: %w", err)
		}
	}

	s.logger.Info("synced suggestions", zap.Int64("tenant_id", tenantID), zap.Int("count", len(docs)))
	return nil
}

// buildProductDocument converts a ProductIndexRow to a Meilisearch document.
func (s *SearchSyncService) buildProductDocument(row ProductIndexRow) map[string]interface{} {
	doc := map[string]interface{}{
		"id":            row.ID,
		"product_no":    row.ProductNo,
		"product_name":  row.ProductName,
		"category_id":   row.CategoryID,
		"product_type":  row.ProductType,
		"origin_city":   row.OriginCity,
		"days":          row.Days,
		"nights":        row.Nights,
		"transport_mode": row.TransportMode,
		"adult_price":   row.AdultPrice,
		"cover_image":   row.CoverImage,
		"summary":       row.Summary,
		"status":        row.Status,
		"order_count":   row.OrderCount,
		"view_count":    row.ViewCount,
		"price_range":   priceRangeBucket(row.AdultPrice),
	}

	if row.DestinationCountryID != nil {
		doc["country_id"] = *row.DestinationCountryID
	}
	if row.Continent != "" {
		doc["continent"] = row.Continent
	}
	if row.VisaType != "" {
		doc["visa_type"] = row.VisaType
	}
	if row.SupplierID != nil {
		doc["supplier_id"] = *row.SupplierID
	}
	if row.SatisfactionRate != nil {
		doc["satisfaction_rate"] = *row.SatisfactionRate
	}
	if row.ProductGrade != "" {
		doc["product_grade"] = row.ProductGrade
	}

	// Parse JSON arrays (R157: use shared ParseStringArray helper).
	if cities := utils.ParseStringArray(json.RawMessage(row.DestinationCities)); len(cities) > 0 {
		doc["destination_cities"] = cities
	}
	if tags := utils.ParseStringArray(json.RawMessage(row.DestinationTags)); len(tags) > 0 {
		doc["destination_tags"] = tags
	}

	return doc
}

// buildSuggestDocument creates a suggestion document for the suggestions index.
func (s *SearchSyncService) buildSuggestDocument(id, suggestType, text, continent string, countryID int64, weight int) map[string]interface{} {
	doc := map[string]interface{}{
		"id":     id,
		"type":   suggestType,
		"text":   text,
		"weight": weight,
	}
	if continent != "" {
		doc["continent"] = continent
	}
	if countryID > 0 {
		doc["country_id"] = countryID
	}
	return doc
}

// priceRangeBucket maps a price in cents to a human-readable range string.
func priceRangeBucket(priceCents int) string {
	priceYuan := priceCents / 100
	switch {
	case priceYuan < 1000:
		return "0-1000"
	case priceYuan < 3000:
		return "1000-3000"
	case priceYuan < 5000:
		return "3000-5000"
	case priceYuan < 10000:
		return "5000-10000"
	default:
		return "10000+"
	}
}
