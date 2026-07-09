package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/travel-booking/server/internal/product/model"
)

func TestCountryRepository_FindAll(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)
	seedCountry(t, db, 1, "泰国", "Thailand", model.ContinentAsia, model.VisaTypeOnArrival)
	seedCountry(t, db, 1, "法国", "France", model.ContinentEurope, model.VisaTypeRequired)

	countries, err := repo.FindAll(1, "")
	require.NoError(t, err)
	assert.Len(t, countries, 3)

	asian, err := repo.FindAll(1, model.ContinentAsia)
	require.NoError(t, err)
	assert.Len(t, asian, 2)
}

func TestCountryRepository_FindByVisaType(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	seedCountry(t, db, 1, "新加坡", "Singapore", model.ContinentAsia, model.VisaTypeFreeOnArrival)
	seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)

	countries, err := repo.FindByVisaType(1, model.VisaTypeFreeOnArrival)
	require.NoError(t, err)
	require.Len(t, countries, 1)
	assert.Equal(t, "新加坡", countries[0].NameCN)
}

func TestCountryRepository_FindByID(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	c := seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)

	found, err := repo.FindByID(1, c.ID)
	require.NoError(t, err)
	assert.Equal(t, c.NameCN, found.NameCN)
}

func TestCountryRepository_ContinentTree(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)
	seedCountry(t, db, 1, "泰国", "Thailand", model.ContinentAsia, model.VisaTypeOnArrival)
	seedCountry(t, db, 1, "法国", "France", model.ContinentEurope, model.VisaTypeRequired)

	tree, err := repo.ContinentTree(1)
	require.NoError(t, err)
	assert.Len(t, tree, 2)
	assert.Len(t, tree[model.ContinentAsia], 2)
	assert.Len(t, tree[model.ContinentEurope], 1)
}

func TestCountryRepository_FindByIDsWithPreload(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	c := seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)

	countries, err := repo.FindByIDsWithPreload(1, []int64{c.ID})
	require.NoError(t, err)
	require.Len(t, countries, 1)
	assert.Equal(t, c.NameCN, countries[0].NameCN)
}

func TestCountryRepository_StatusFilter(t *testing.T) {
	db := setupProductTestDB(t)
	repo := NewCountryRepository(db)

	active := seedCountry(t, db, 1, "日本", "Japan", model.ContinentAsia, model.VisaTypeRequired)

	inactive := &model.Country{
		TenantID:               1,
		NameCN:                 "泰国",
		NameEN:                 "Thailand",
		Continent:              model.ContinentAsia,
		VisaType:               model.VisaTypeOnArrival,
		PassportValidityMonths: 6,
		Status:                 model.CountryStatusInactive,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}
	require.NoError(t, db.Create(inactive).Error)

	countries, err := repo.FindAll(1, "")
	require.NoError(t, err)
	assert.Len(t, countries, 1)
	assert.Equal(t, active.NameCN, countries[0].NameCN)
}
