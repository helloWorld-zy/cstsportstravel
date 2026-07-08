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

func TestSearchFallbackRepo_Search_DefaultPagination(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewSearchFallbackRepo(db, zap.NewNop())

	p := seedProduct(t, db, 1, "测试产品", model.ProductStatusApproved, cat.ID)
	p.OriginCity = "上海"
	require.NoError(t, db.Save(p).Error)
	seedDeparture(t, db, p.ID, "2025-07-15", 100000)

	items, total, err := repo.Search(context.Background(), SearchFilter{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	assert.Equal(t, int64(p.ID), items[0]["id"])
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

func TestSearchFallbackRepo_Search_FilterByOriginCity(t *testing.T) {
	db := setupProductTestDB(t)
	cat := seedCategory(t, db)
	repo := NewSearchFallbackRepo(db, zap.NewNop())

	p1 := seedProduct(t, db, 1, "云南五日游", model.ProductStatusApproved, cat.ID)
	p1.OriginCity = "上海"
	require.NoError(t, db.Save(p1).Error)
	p2 := seedProduct(t, db, 1, "海南三亚游", model.ProductStatusApproved, cat.ID)
	p2.OriginCity = "北京"
	require.NoError(t, db.Save(p2).Error)
	seedDeparture(t, db, p1.ID, "2025-07-15", 100000)
	seedDeparture(t, db, p2.ID, "2025-07-15", 200000)

	items, total, err := repo.Search(context.Background(), SearchFilter{OriginCity: "上海", Page: 1, PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	require.Len(t, items, 1)
	assert.Equal(t, int64(p1.ID), items[0]["id"])
}
