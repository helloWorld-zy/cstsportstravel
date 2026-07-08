// Package repository provides data access for the Product domain.
package repository

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"

	sharedmw "github.com/travel-booking/server/internal/shared/middleware"
	"github.com/travel-booking/server/internal/product/model"
)

// ProductFilter holds optional filter criteria for product listing.
type ProductFilter struct {
	Destination  string // destination city name
	Origin       string // departure city name
	DaysMin      *int
	DaysMax      *int
	PriceMin     *int // yuan (converted to cents in query)
	PriceMax     *int
	CategoryID   *int64
	ProductGrade string
	Keyword      string
	Status       string // default: "approved"
	// CHK011: Additional filter fields (PRD F-I-L06, F-I-L07, F-I-L09)
	AccommodationStandard string // economy/comfort/luxury/five_star
	ThemeTags             string // family/honeymoon/photography/food/shopping/adventure/red_tourism/health
	TransportMode         string // flight/train/bus
	DepartureDate         string // YYYY-MM-DD (R074)
}

// ProductSort defines sort options.
type ProductSort string

const (
	SortRecommended   ProductSort = "recommended"
	SortPriceAsc      ProductSort = "price_asc"
	SortPriceDesc     ProductSort = "price_desc"
	SortSatisfaction  ProductSort = "satisfaction"
	SortSales         ProductSort = "sales"
	SortDaysAsc       ProductSort = "days_asc"
	SortDaysDesc      ProductSort = "days_desc"
)

// ProductRepository provides data access for Product.
type ProductRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

// NewProductRepository creates a new ProductRepository.
// The optional logger is used for tenant-session diagnostics; if omitted, a no-op logger is used.
func NewProductRepository(db *gorm.DB, logger ...*zap.Logger) *ProductRepository {
	log := zap.NewNop()
	if len(logger) > 0 && logger[0] != nil {
		log = logger[0]
	}
	return &ProductRepository{db: db, logger: log}
}

// tenantDB returns a GORM DB scoped to the tenant with both RLS context (SET LOCAL)
// and explicit application-level tenant_id filtering. The caller MUST call cleanup.
func (r *ProductRepository) tenantDB(ctx context.Context, tenantID int64) (*gorm.DB, func() error, error) {
	db, cleanup, err := sharedmw.WithTenantSession(ctx, r.db, tenantID, r.logger)
	if err != nil {
		return nil, nil, fmt.Errorf("tenant session: %w", err)
	}
	return db.Where("tenant_id = ?", tenantID), cleanup, nil
}

// FindByID returns a product with all relations preloaded, scoped to a tenant.
func (r *ProductRepository) FindByID(ctx context.Context, tenantID, id int64) (*model.Product, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var product model.Product
	err = db.
		Preload("Itineraries", func(db *gorm.DB) *gorm.DB {
			return db.Order("day_no ASC")
		}).
		Preload("DepartureDates", func(db *gorm.DB) *gorm.DB {
			return db.Order("departure_date ASC")
		}).
		Preload("RefundRules").
		Preload("Category").
		Preload("DestinationCountry").
		First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByIDBasic returns a product without preloads, scoped to a tenant.
func (r *ProductRepository) FindByIDBasic(ctx context.Context, tenantID, id int64) (*model.Product, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var product model.Product
	err = db.First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindWithFilters returns a paginated product list with optional filters and sorting, scoped to a tenant.
func (r *ProductRepository) FindWithFilters(ctx context.Context, tenantID int64, filter ProductFilter, sort ProductSort, page, pageSize int) ([]model.Product, int64, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	query := db.Model(&model.Product{})

	// Default to approved products only
	status := filter.Status
	if status == "" {
		status = model.ProductStatusApproved
	}
	query = query.Where("status = ?", status)

	// Apply filters
	if filter.Destination != "" {
		query = query.Where("destination_cities::text ILIKE ?", "%"+filter.Destination+"%")
	}
	if filter.Origin != "" {
		query = query.Where("origin_city = ?", filter.Origin)
	}
	if filter.DaysMin != nil {
		query = query.Where("days >= ?", *filter.DaysMin)
	}
	if filter.DaysMax != nil {
		query = query.Where("days <= ?", *filter.DaysMax)
	}
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.ProductGrade != "" {
		query = query.Where("product_grade = ?", filter.ProductGrade)
	}
	// CHK011: Additional filter conditions
	if filter.AccommodationStandard != "" {
		query = query.Where("product_grade = ?", filter.AccommodationStandard)
	}
	if filter.TransportMode != "" {
		query = query.Where("transport_mode = ?", filter.TransportMode)
	}
	if filter.ThemeTags != "" {
		query = query.Where("destination_tags::text ILIKE ?", "%"+filter.ThemeTags+"%")
	}
	if filter.Keyword != "" {
		kw := "%" + strings.TrimSpace(filter.Keyword) + "%"
		query = query.Where("(product_name ILIKE ? OR summary ILIKE ? OR destination_cities::text ILIKE ?)", kw, kw, kw)
	}

	// R074: departure_date filter
	if filter.DepartureDate != "" {
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE DATE(departure_date) = ? AND status = 'open')", filter.DepartureDate)
	}

	// Price filter uses subquery on departure_date
	if filter.PriceMin != nil {
		minCents := *filter.PriceMin * 100
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE adult_price >= ? AND status = 'open')", minCents)
	}
	if filter.PriceMax != nil {
		maxCents := *filter.PriceMax * 100
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE adult_price <= ? AND status = 'open')", maxCents)
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	// Apply sorting
	query = applyProductSort(query, sort)

	// Paginate
	offset := (page - 1) * pageSize
	var products []model.Product
	err = query.
		Preload("Category").
		Offset(offset).
		Limit(pageSize).
		Find(&products).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}

	return products, total, nil
}

// FindBySupplierID returns a paginated product list for a supplier with optional status and keyword filters, scoped to a tenant.
func (r *ProductRepository) FindBySupplierID(ctx context.Context, tenantID, supplierID int64, status, keyword string, page, pageSize int) ([]model.Product, int64, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	query := db.Model(&model.Product{}).Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID)

	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	if keyword != "" {
		kw := "%" + strings.TrimSpace(keyword) + "%"
		query = query.Where("(product_name ILIKE ? OR summary ILIKE ?)", kw, kw)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var products []model.Product
	err = query.
		Preload("Category").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&products).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find products: %w", err)
	}

	return products, total, nil
}

// FindBySupplierIDAndID returns a product if it belongs to the supplier, scoped to a tenant.
func (r *ProductRepository) FindBySupplierIDAndID(ctx context.Context, tenantID, supplierID, id int64) (*model.Product, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var product model.Product
	err = db.Where("id = ? AND tenant_id = ? AND supplier_id = ?", id, tenantID, supplierID).
		Preload("Itineraries", func(db *gorm.DB) *gorm.DB {
			return db.Order("day_no ASC")
		}).
		Preload("DepartureDates", func(db *gorm.DB) *gorm.DB {
			return db.Order("departure_date ASC")
		}).
		Preload("RefundRules").
		Preload("Category").
		Preload("DestinationCountry").
		First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// IncrementViewCount atomically increments the view counter, scoped to a tenant.
func (r *ProductRepository) IncrementViewCount(ctx context.Context, tenantID, id int64) error {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return err
	}
	defer cleanup()

	return db.Model(&model.Product{}).Where("id = ?", id).
		Update("view_count", gorm.Expr("view_count + 1")).Error
}

// SearchSuggest returns product names and destinations matching the prefix, scoped to a tenant.
func (r *ProductRepository) SearchSuggest(ctx context.Context, tenantID int64, prefix string, limit int) ([]string, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	kw := strings.TrimSpace(prefix)
	if kw == "" {
		return nil, nil
	}
	pattern := kw + "%"

	// Search product names
	var names []string
	err = db.Model(&model.Product{}).
		Where("status = ? AND product_name ILIKE ?", model.ProductStatusApproved, pattern).
		Select("DISTINCT product_name").
		Limit(limit).
		Pluck("product_name", &names).Error
	if err != nil {
		return nil, err
	}

	// Deduplicate and limit
	seen := make(map[string]bool)
	var results []string
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			results = append(results, n)
		}
	}

	if len(results) >= limit {
		return results[:limit], nil
	}
	return results, nil
}

// FindRecommended returns top products for homepage recommendation, scoped to a tenant.
func (r *ProductRepository) FindRecommended(ctx context.Context, tenantID int64, limit int) ([]model.Product, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var products []model.Product
	err = db.
		Where("status = ?", model.ProductStatusApproved).
		Order("order_count DESC, satisfaction_rate DESC NULLS LAST").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// FindPopular returns popular products by view/order count, scoped to a tenant.
func (r *ProductRepository) FindPopular(ctx context.Context, tenantID int64, limit int) ([]model.Product, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var products []model.Product
	err = db.
		Where("status = ?", model.ProductStatusApproved).
		Order("view_count DESC, order_count DESC").
		Limit(limit).
		Find(&products).Error
	return products, err
}

// FindOutboundWithFilters returns outbound products with continent/country/visa_type filters, scoped to a tenant.
func (r *ProductRepository) FindOutboundWithFilters(ctx context.Context, tenantID int64, filter ProductFilter, continent string, countryID *int64, visaType string, sort ProductSort, page, pageSize int) ([]model.Product, int64, error) {
	db, cleanup, err := r.tenantDB(ctx, tenantID)
	if err != nil {
		return nil, 0, err
	}
	defer cleanup()

	query := db.Model(&model.Product{})

	// Filter to outbound products only
	query = query.Where("product_type = ? AND status = ?", model.ProductTypeOutbound, model.ProductStatusApproved)

	// Continent/country filter via join
	if countryID != nil {
		query = query.Where("destination_country_id = ?", *countryID)
	} else if continent != "" {
		query = query.Where("destination_country_id IN (SELECT id FROM country WHERE continent = ? AND status = 'active')", continent)
	}

	// Visa type filter via join
	if visaType != "" {
		query = query.Where("destination_country_id IN (SELECT id FROM country WHERE visa_type = ? AND status = 'active')", visaType)
	}

	// Common filters
	if filter.Origin != "" {
		query = query.Where("origin_city = ?", filter.Origin)
	}
	if filter.DaysMin != nil {
		query = query.Where("days >= ?", *filter.DaysMin)
	}
	if filter.DaysMax != nil {
		query = query.Where("days <= ?", *filter.DaysMax)
	}
	if filter.Keyword != "" {
		kw := "%" + filter.Keyword + "%"
		query = query.Where("(product_name ILIKE ? OR summary ILIKE ?)", kw, kw)
	}
	if filter.DepartureDate != "" {
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE DATE(departure_date) = ? AND status = 'open')", filter.DepartureDate)
	}
	if filter.PriceMin != nil {
		minCents := *filter.PriceMin * 100
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE adult_price >= ? AND status = 'open')", minCents)
	}
	if filter.PriceMax != nil {
		maxCents := *filter.PriceMax * 100
		query = query.Where("id IN (SELECT product_id FROM departure_date WHERE adult_price <= ? AND status = 'open')", maxCents)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count outbound products: %w", err)
	}

	query = applyProductSort(query, sort)

	offset := (page - 1) * pageSize
	var products []model.Product
	err = query.
		Preload("DestinationCountry").
		Preload("DepartureDates", func(db *gorm.DB) *gorm.DB {
			return db.Order("departure_date ASC")
		}).
		Offset(offset).
		Limit(pageSize).
		Find(&products).Error
	if err != nil {
		return nil, 0, fmt.Errorf("find outbound products: %w", err)
	}

	return products, total, nil
}

// applyProductSort applies sorting to the query.
func applyProductSort(query *gorm.DB, sort ProductSort) *gorm.DB {
	switch sort {
	case SortPriceAsc:
		return query.Joins("LEFT JOIN (SELECT product_id, MIN(adult_price) AS adult_price FROM departure_date WHERE status = 'open' GROUP BY product_id) dd_price ON dd_price.product_id = product.id").
			Order("dd_price.adult_price ASC NULLS LAST")
	case SortPriceDesc:
		return query.Joins("LEFT JOIN (SELECT product_id, MIN(adult_price) AS adult_price FROM departure_date WHERE status = 'open' GROUP BY product_id) dd_price ON dd_price.product_id = product.id").
			Order("dd_price.adult_price DESC NULLS LAST")
	case SortSatisfaction:
		return query.Order("satisfaction_rate DESC NULLS LAST")
	case SortSales:
		return query.Order("order_count DESC")
	case SortDaysAsc:
		return query.Order("days ASC")
	case SortDaysDesc:
		return query.Order("days DESC")
	default: // recommended
		return query.Order("order_count DESC, satisfaction_rate DESC NULLS LAST, created_at DESC")
	}
}
