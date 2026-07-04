package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/travel-booking/server/internal/cruise/model"
)

func TestSailing_CanTransitionTo(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		target    string
		wantValid bool
	}{
		{"planned → on_sale", model.SailingStatusPlanned, model.SailingStatusOnSale, true},
		{"planned → cancelled", model.SailingStatusPlanned, model.SailingStatusCancelled, true},
		{"planned → completed", model.SailingStatusPlanned, model.SailingStatusCompleted, false},
		{"on_sale → boarding", model.SailingStatusOnSale, model.SailingStatusBoarding, true},
		{"on_sale → cancelled", model.SailingStatusOnSale, model.SailingStatusCancelled, true},
		{"on_sale → planned", model.SailingStatusOnSale, model.SailingStatusPlanned, false},
		{"boarding → completed", model.SailingStatusBoarding, model.SailingStatusCompleted, true},
		{"boarding → cancelled", model.SailingStatusBoarding, model.SailingStatusCancelled, true},
		{"boarding → on_sale", model.SailingStatusBoarding, model.SailingStatusOnSale, false},
		{"completed → any", model.SailingStatusCompleted, model.SailingStatusPlanned, false},
		{"cancelled → any", model.SailingStatusCancelled, model.SailingStatusOnSale, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &model.Sailing{Status: tt.current}
			got := s.CanTransitionTo(tt.target)
			assert.Equal(t, tt.wantValid, got)
		})
	}
}

func TestSailing_IsBookable(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		sales      string
		wantBook   bool
	}{
		{"on_sale + open", model.SailingStatusOnSale, model.SalesStatusOpen, true},
		{"on_sale + closed", model.SailingStatusOnSale, model.SalesStatusClosed, false},
		{"on_sale + waitlist", model.SailingStatusOnSale, model.SalesStatusWaitlist, false},
		{"planned + open", model.SailingStatusPlanned, model.SalesStatusOpen, false},
		{"boarding + open", model.SailingStatusBoarding, model.SalesStatusOpen, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &model.Sailing{Status: tt.status, SalesStatus: tt.sales}
			assert.Equal(t, tt.wantBook, s.IsBookable())
		})
	}
}
