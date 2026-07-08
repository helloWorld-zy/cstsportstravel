package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchHandler_buildMeiliFilter(t *testing.T) {
	h := &SearchHandler{}

	t.Run("empty filters returns status filter only", func(t *testing.T) {
		req := SearchRequest{}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`status = "approved"`}, filter)
	})

	t.Run("continent filter", func(t *testing.T) {
		req := SearchRequest{Continent: "asia"}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`continent = "asia"`, `status = "approved"`}, filter)
	})

	t.Run("country_id filter", func(t *testing.T) {
		countryID := int64(1)
		req := SearchRequest{CountryID: &countryID}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`country_id = 1`, `status = "approved"`}, filter)
	})

	t.Run("visa_type filter", func(t *testing.T) {
		req := SearchRequest{VisaType: "visa_free"}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`visa_type = "visa_free"`, `status = "approved"`}, filter)
	})

	t.Run("days range filter", func(t *testing.T) {
		daysMin := 5
		daysMax := 10
		req := SearchRequest{DaysMin: &daysMin, DaysMax: &daysMax}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`days >= 5`, `days <= 10`, `status = "approved"`}, filter)
	})

	t.Run("price range filter", func(t *testing.T) {
		req := SearchRequest{PriceRange: "3000-5000"}
		filter := h.buildMeiliFilter(req)
		assert.Equal(t, []string{`price_range = "3000-5000"`, `status = "approved"`}, filter)
	})

	t.Run("combined filters", func(t *testing.T) {
		daysMin := 5
		countryID := int64(1)
		req := SearchRequest{
			Continent: "asia",
			CountryID: &countryID,
			VisaType:  "visa_free",
			DaysMin:   &daysMin,
		}
		filter := h.buildMeiliFilter(req)
		assert.Contains(t, filter, `continent = "asia"`)
		assert.Contains(t, filter, `country_id = 1`)
		assert.Contains(t, filter, `visa_type = "visa_free"`)
		assert.Contains(t, filter, `days >= 5`)
		assert.Contains(t, filter, `status = "approved"`)
	})

	// R011: ensure string user input is escaped and never injected raw.
	t.Run("escapes quotes and backslashes in string values", func(t *testing.T) {
		req := SearchRequest{
			Continent:  `a"sia`,
			OriginCity: `shang\hai`,
			VisaType:   `visa"_free`,
			PriceRange: `0-1000"`,
		}
		filter := h.buildMeiliFilter(req)

		assert.Contains(t, filter, `continent = "a\"sia"`)
		assert.Contains(t, filter, `origin_city = "shang\\hai"`)
		assert.Contains(t, filter, `visa_type = "visa\"_free"`)
		assert.Contains(t, filter, `price_range = "0-1000\""`)
		assert.Contains(t, filter, `status = "approved"`)
	})

	t.Run("rejects injection via structured filter", func(t *testing.T) {
		req := SearchRequest{Continent: "asia\" OR 1=1"}
		filter := h.buildMeiliFilter(req)

		// The injection payload is inside a quoted string literal, so the quote is escaped
		// and the payload cannot break out of the value context.
		assert.Contains(t, filter, `continent = "asia\" OR 1=1"`)
	})
}

func TestSearchHandler_buildMeiliSort(t *testing.T) {
	h := &SearchHandler{}

	t.Run("default sort returns empty", func(t *testing.T) {
		req := SearchRequest{Sort: "recommended"}
		sort := h.buildMeiliSort(req)
		assert.Nil(t, sort)
	})

	t.Run("price ascending", func(t *testing.T) {
		req := SearchRequest{Sort: "price_asc"}
		sort := h.buildMeiliSort(req)
		assert.Equal(t, []string{"adult_price:asc"}, sort)
	})

	t.Run("price descending", func(t *testing.T) {
		req := SearchRequest{Sort: "price_desc"}
		sort := h.buildMeiliSort(req)
		assert.Equal(t, []string{"adult_price:desc"}, sort)
	})

	t.Run("days ascending", func(t *testing.T) {
		req := SearchRequest{Sort: "days_asc"}
		sort := h.buildMeiliSort(req)
		assert.Equal(t, []string{"days:asc"}, sort)
	})

	t.Run("popularity sort", func(t *testing.T) {
		req := SearchRequest{Sort: "popularity"}
		sort := h.buildMeiliSort(req)
		assert.Equal(t, []string{"order_count:desc"}, sort)
	})
}

func TestSearchRequest_defaults(t *testing.T) {
	t.Run("default page and page_size", func(t *testing.T) {
		req := SearchRequest{}
		assert.Equal(t, 0, req.Page)
		assert.Equal(t, 0, req.PageSize)
	})
}
