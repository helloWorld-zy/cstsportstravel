package repository

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
)

func setupPromotionLinkRepoTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:promotion-link-repo-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	schema := `
CREATE TABLE promotion_link (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    short_link TEXT NOT NULL UNIQUE,
    qr_code_url TEXT,
    click_pv INTEGER NOT NULL DEFAULT 0,
    click_uv INTEGER NOT NULL DEFAULT 0,
    order_count INTEGER NOT NULL DEFAULT 0,
    order_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func newPromotionLink(t *testing.T, db *gorm.DB, tenantID, distributorID, productID int64, shortLink string) *domain.PromotionLink {
	link := &domain.PromotionLink{
		TenantID:      tenantID,
		DistributorID: distributorID,
		ProductID:     productID,
		ShortLink:     shortLink,
		Status:        domain.PromotionLinkStatusActive,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, db.Create(link).Error)
	return link
}

func TestPromotionLinkRepository_CreateAndFindByID(t *testing.T) {
	db := setupPromotionLinkRepoTestDB(t)
	repo := NewPromotionLinkRepository(db)

	link := newPromotionLink(t, db, 1, 10, 100, "abc123")

	found, err := repo.FindByID(1, link.ID)
	require.NoError(t, err)
	assert.Equal(t, link.ShortLink, found.ShortLink)
}

func TestPromotionLinkRepository_FindByShortLink_TenantIsolation(t *testing.T) {
	db := setupPromotionLinkRepoTestDB(t)
	repo := NewPromotionLinkRepository(db)

	newPromotionLink(t, db, 1, 10, 100, "abc123")
	newPromotionLink(t, db, 2, 20, 100, "xyz789")

	// N008: short-link lookups must be scoped by tenant.
	found, err := repo.FindByShortLink(1, "abc123")
	require.NoError(t, err)
	assert.Equal(t, int64(1), found.TenantID)
	assert.Equal(t, int64(10), found.DistributorID)

	_, err = repo.FindByShortLink(2, "abc123")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)

	_, err = repo.FindByShortLink(1, "notfound")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestPromotionLinkRepository_FindByDistributorAndProduct(t *testing.T) {
	db := setupPromotionLinkRepoTestDB(t)
	repo := NewPromotionLinkRepository(db)

	link := newPromotionLink(t, db, 1, 10, 100, "abc123")

	found, err := repo.FindByDistributorAndProduct(1, 10, 100)
	require.NoError(t, err)
	assert.Equal(t, link.ID, found.ID)
}

func TestPromotionLinkRepository_FindByDistributorID_TenantIsolation(t *testing.T) {
	db := setupPromotionLinkRepoTestDB(t)
	repo := NewPromotionLinkRepository(db)

	newPromotionLink(t, db, 1, 10, 100, "abc123")
	newPromotionLink(t, db, 1, 10, 101, "def456")
	newPromotionLink(t, db, 2, 10, 100, "ghi789")

	links, total, err := repo.FindByDistributorID(1, 10, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, links, 2)
}

func TestPromotionLinkRepository_IncrementOrderStats(t *testing.T) {
	db := setupPromotionLinkRepoTestDB(t)
	repo := NewPromotionLinkRepository(db)

	link := newPromotionLink(t, db, 1, 10, 100, "abc123")

	require.NoError(t, repo.IncrementOrderStats(1, link.ID, 12345))

	updated, err := repo.FindByID(1, link.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), updated.OrderCount)
	assert.Equal(t, int64(12345), updated.OrderAmount)
}
