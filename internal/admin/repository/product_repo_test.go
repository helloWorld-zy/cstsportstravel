package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	productmodel "github.com/travel-booking/server/internal/product/model"
)

func setupAdminProductRepoTestDB(t *testing.T) (*gorm.DB, *AdminProductRepository) {
	dsn := "file::memory:?cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
CREATE TABLE category (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tenant_id INTEGER NOT NULL DEFAULT 1,
	code TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL,
	parent_id INTEGER,
	icon_url TEXT,
	sort_order INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'active',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX uk_category_code ON category (code) WHERE code <> '';
`).Error)
	return db, NewAdminProductRepository(db)
}

func TestAdminProductRepository_FindCategoryCodeByID(t *testing.T) {
	db, repo := setupAdminProductRepoTestDB(t)

	cat := productmodel.Category{
		Code:      "DOM",
		Name:      "国内游",
		SortOrder: 1,
		Status:    "active",
		CreatedAt: time.Now(),
	}
	require.NoError(t, db.Create(&cat).Error)

	code, err := repo.FindCategoryCodeByID(cat.ID)
	require.NoError(t, err)
	require.Equal(t, "DOM", code)

	code, err = repo.FindCategoryCodeByID(9999)
	require.NoError(t, err)
	require.Empty(t, code)
}
