package unit

import (
	"testing"
	"time"

	"github.com/travel-booking/server/internal/marketing/domain"
)

func TestAnalyticsDailySales_TableName(t *testing.T) {
	s := domain.AnalyticsDailySales{}
	if s.TableName() != "analytics_daily_sales" {
		t.Errorf("expected table name 'analytics_daily_sales', got '%s'", s.TableName())
	}
}

func TestUserRFM_TableName(t *testing.T) {
	u := domain.UserRFM{}
	if u.TableName() != "user_rfm" {
		t.Errorf("expected table name 'user_rfm', got '%s'", u.TableName())
	}
}

func TestAnalyticsDailySales_Fields(t *testing.T) {
	now := time.Now()
	destID := int64(100)
	supplierID := int64(200)
	s := domain.AnalyticsDailySales{
		TenantID:          1,
		StatDate:          now,
		ProductType:       "cruise",
		DestinationID:     &destID,
		SupplierID:        &supplierID,
		OrderCount:        42,
		GMVCents:          4200000,
		PaidGMVCents:      4000000,
		RefundAmountCents: 200000,
		RefundRate:        0.0476,
		AvgOrderCents:     100000,
	}

	if s.TenantID != 1 {
		t.Errorf("expected tenant_id 1, got %d", s.TenantID)
	}
	if s.OrderCount != 42 {
		t.Errorf("expected order_count 42, got %d", s.OrderCount)
	}
	if s.GMVCents != 4200000 {
		t.Errorf("expected gmv_cents 4200000, got %d", s.GMVCents)
	}
	if *s.DestinationID != 100 {
		t.Errorf("expected destination_id 100, got %d", *s.DestinationID)
	}
	if *s.SupplierID != 200 {
		t.Errorf("expected supplier_id 200, got %d", *s.SupplierID)
	}
}

func TestUserRFM_FieldsAndSegment(t *testing.T) {
	tests := []struct {
		name     string
		segment  string
		r, f, m  int
	}{
		{"high value", domain.RFMSegmentHighValue, 5, 5, 5},
		{"medium value", domain.RFMSegmentMediumValue, 3, 3, 3},
		{"low value", domain.RFMSegmentLowValue, 1, 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := domain.UserRFM{
				TenantID:         1,
				UserID:           100,
				RecencyDays:      12,
				Frequency90D:     5,
				MonetaryCents90D: 2500000,
				RScore:           tt.r,
				FScore:           tt.f,
				MScore:           tt.m,
				Segment:          tt.segment,
				CalculatedAt:     time.Now(),
			}

			if u.Segment != tt.segment {
				t.Errorf("expected segment '%s', got '%s'", tt.segment, u.Segment)
			}
			if u.RScore != tt.r || u.FScore != tt.f || u.MScore != tt.m {
				t.Errorf("expected scores (%d,%d,%d), got (%d,%d,%d)",
					tt.r, tt.f, tt.m, u.RScore, u.FScore, u.MScore)
			}
		})
	}
}

func TestSalesDashboardResponse_Structure(t *testing.T) {
	resp := domain.SalesDashboardResponse{
		Summary: domain.SalesSummary{
			OrderCount: 1250,
			GMVCents:   125000000,
		},
		Trend: []domain.SalesTrendPoint{
			{Date: "2026-07-01", OrderCount: 42, GMVCents: 4200000},
		},
		ByProductType: []domain.SalesByDimension{
			{Dimension: "product_type", Label: "cruise", OrderCount: 150, GMVCents: 20000000},
		},
	}

	if resp.Summary.OrderCount != 1250 {
		t.Errorf("expected 1250 orders, got %d", resp.Summary.OrderCount)
	}
	if len(resp.Trend) != 1 {
		t.Errorf("expected 1 trend point, got %d", len(resp.Trend))
	}
	if len(resp.ByProductType) != 1 {
		t.Errorf("expected 1 product type, got %d", len(resp.ByProductType))
	}
}

func TestRFMAnalysisResponse_Structure(t *testing.T) {
	resp := domain.RFMAnalysisResponse{
		Segments: []domain.RFMSegmentSummary{
			{Segment: "high_value", UserCount: 500, Percentage: 0.15},
			{Segment: "medium_value", UserCount: 1200, Percentage: 0.35},
			{Segment: "low_value", UserCount: 1700, Percentage: 0.50},
		},
		Matrix: []domain.RFMMatrixPoint{
			{RScore: 5, FScore: 5, MScore: 5, Count: 120},
		},
	}

	if len(resp.Segments) != 3 {
		t.Errorf("expected 3 segments, got %d", len(resp.Segments))
	}
	total := 0.0
	for _, s := range resp.Segments {
		total += s.Percentage
	}
	if total < 0.99 || total > 1.01 {
		t.Errorf("expected segment percentages to sum to ~1.0, got %f", total)
	}
}

func TestRetentionData_Structure(t *testing.T) {
	data := domain.RetentionData{
		CohortDate:   "2026-07-01",
		CohortSize:   100,
		Retention1D:  0.45,
		Retention7D:  0.30,
		Retention30D: 0.15,
	}

	if data.CohortSize != 100 {
		t.Errorf("expected cohort size 100, got %d", data.CohortSize)
	}
	if data.Retention1D <= data.Retention7D {
		t.Error("1-day retention should be higher than 7-day retention")
	}
	if data.Retention7D <= data.Retention30D {
		t.Error("7-day retention should be higher than 30-day retention")
	}
}
