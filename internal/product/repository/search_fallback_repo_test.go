package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/product/model"
)

func TestSearchFilter_defaults(t *testing.T) {
	t.Run("default page and page_size", func(t *testing.T) {
		filter := SearchFilter{}
		assert.Equal(t, 0, filter.Page)
		assert.Equal(t, 0, filter.PageSize)
	})
}

func TestSearchFilter_fields(t *testing.T) {
	t.Run("populates all filter fields", func(t *testing.T) {
		countryID := int64(1)
		daysMin := 5
		daysMax := 10
		filter := SearchFilter{
			Keyword:    "日本",
			Continent:  "asia",
			CountryID:  &countryID,
			VisaType:   "visa_free",
			OriginCity: "上海",
			DaysMin:    &daysMin,
			DaysMax:    &daysMax,
			PriceRange: "3000-5000",
			Sort:       "price_asc",
			Page:       2,
			PageSize:   10,
		}

		assert.Equal(t, "日本", filter.Keyword)
		assert.Equal(t, "asia", filter.Continent)
		assert.Equal(t, int64(1), *filter.CountryID)
		assert.Equal(t, "visa_free", filter.VisaType)
		assert.Equal(t, "上海", filter.OriginCity)
		assert.Equal(t, 5, *filter.DaysMin)
		assert.Equal(t, 10, *filter.DaysMax)
		assert.Equal(t, "3000-5000", filter.PriceRange)
		assert.Equal(t, "price_asc", filter.Sort)
		assert.Equal(t, 2, filter.Page)
		assert.Equal(t, 10, filter.PageSize)
	})
}

func TestSearchFallbackRepo_Search_PriceSort(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewSearchFallbackRepo(db, zap.NewNop())

	p1 := seedProduct(t, db, 1, "高端游", model.ProductStatusApproved, cat.ID)
	p2 := seedProduct(t, db, 1, "经济游", model.ProductStatusApproved, cat.ID)
	seedDeparture(t, db, p1.ID, "2025-07-15", 500000)
	seedDeparture(t, db, p2.ID, "2025-07-15", 100000)

	items, total, err := repo.Search(context.Background(), SearchFilter{Sort: "price_asc", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, items, 2)
	assert.Equal(t, int64(p2.ID), items[0]["id"])
	assert.Equal(t, 100000, items[0]["adult_price"])
	assert.Equal(t, int64(p1.ID), items[1]["id"])
	assert.Equal(t, 500000, items[1]["adult_price"])

	desc, _, err := repo.Search(context.Background(), SearchFilter{Sort: "price_desc", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Len(t, desc, 2)
	assert.Equal(t, int64(p1.ID), desc[0]["id"])
	assert.Equal(t, int64(p2.ID), desc[1]["id"])
}

func TestSearchFallbackRepo_Search_DefaultSort(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewSearchFallbackRepo(db, zap.NewNop())

	p1 := seedProduct(t, db, 1, "旧产品", model.ProductStatusApproved, cat.ID)
	p2 := seedProduct(t, db, 1, "新产品", model.ProductStatusApproved, cat.ID)
	require.NoError(t, db.Exec("UPDATE product SET created_at = ? WHERE id = ?", time.Now().Add(-24*time.Hour), p1.ID).Error)
	require.NoError(t, db.Exec("UPDATE product SET created_at = ? WHERE id = ?", time.Now(), p2.ID).Error)
	seedDeparture(t, db, p1.ID, "2025-07-15", 100000)
	seedDeparture(t, db, p2.ID, "2025-07-15", 200000)

	items, _, err := repo.Search(context.Background(), SearchFilter{Sort: "", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, int64(p2.ID), items[0]["id"])
	assert.Equal(t, int64(p1.ID), items[1]["id"])
}

func TestSearchFallbackRepo_Search_PopularitySort(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewSearchFallbackRepo(db, zap.NewNop())

	p1 := seedProduct(t, db, 1, "热门游", model.ProductStatusApproved, cat.ID)
	p2 := seedProduct(t, db, 1, "冷门游", model.ProductStatusApproved, cat.ID)
	require.NoError(t, db.Exec("UPDATE product SET order_count = ? WHERE id = ?", 100, p1.ID).Error)
	require.NoError(t, db.Exec("UPDATE product SET order_count = ? WHERE id = ?", 10, p2.ID).Error)
	seedDeparture(t, db, p1.ID, "2025-07-15", 100000)
	seedDeparture(t, db, p2.ID, "2025-07-15", 200000)

	items, _, err := repo.Search(context.Background(), SearchFilter{Sort: "popularity", Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, int64(p1.ID), items[0]["id"])
	assert.Equal(t, int64(p2.ID), items[1]["id"])
}