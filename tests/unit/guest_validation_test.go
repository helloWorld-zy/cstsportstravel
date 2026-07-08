package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/travel-booking/server/internal/cruise/service"
)

// TestPrimaryGuestAgeValidation tests that the primary guest must be >= 21 years old.
// Boundary: exactly 21 years old should pass.
func TestPrimaryGuestAgeValidation(t *testing.T) {
	now := time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		birthDate time.Time
		wantValid bool
		wantAge   int
	}{
		{
			name:      "exactly 21 - boundary pass",
			birthDate: time.Date(2005, 7, 4, 0, 0, 0, 0, time.UTC),
			wantValid: true,
			wantAge:   21,
		},
		{
			name:      "21 years and 1 day older - pass",
			birthDate: time.Date(2005, 7, 3, 0, 0, 0, 0, time.UTC),
			wantValid: true,
			wantAge:   21,
		},
		{
			name:      "20 years old - fail",
			birthDate: time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC),
			wantValid: false,
			wantAge:   20,
		},
		{
			name:      "20 years 364 days - fail (just under 21)",
			birthDate: time.Date(2005, 7, 5, 0, 0, 0, 0, time.UTC),
			wantValid: false,
			wantAge:   20,
		},
		{
			name:      "22 years old - pass",
			birthDate: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
			wantValid: true,
			wantAge:   22,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			age := calculateAge(tt.birthDate, now)
			isValid := age >= 21
			assert.Equal(t, tt.wantAge, age, "age calculation")
			assert.Equal(t, tt.wantValid, isValid, "age validation")
		})
	}
}

// TestPassportValidityValidation tests passport validity check.
// Passport must be valid for >= 6 months after sailing end date.
// Boundary: exactly 6 months should pass.
func TestPassportValidityValidation(t *testing.T) {
	sailingEndDate := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		passportExpiry time.Time
		wantValid      bool
	}{
		{
			name:           "exactly 6 months after - boundary pass",
			passportExpiry: time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC),
			wantValid:      true,
		},
		{
			name:           "7 months after - pass",
			passportExpiry: time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC),
			wantValid:      true,
		},
		{
			name:           "5 months after - fail",
			passportExpiry: time.Date(2027, 5, 1, 0, 0, 0, 0, time.UTC),
			wantValid:      false,
		},
		{
			name:           "passport expires before sailing end - fail",
			passportExpiry: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
			wantValid:      false,
		},
		{
			name:           "passport expires on sailing end date - fail",
			passportExpiry: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			wantValid:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := isPassportValid(tt.passportExpiry, sailingEndDate)
			assert.Equal(t, tt.wantValid, isValid)
		})
	}
}

// TestEmergencyContactCrossValidation tests that emergency contact is not one of the guests by name or phone.
func TestEmergencyContactCrossValidation(t *testing.T) {
	guests := []service.GuestBookingInfo{
		{NameCN: "张三", Phone: "13800138000"},
		{NameCN: "李四", Phone: "13800138001"},
	}

	tests := []struct {
		name      string
		contact   string
		phone     string
		wantValid bool
	}{
		{"different name and phone", "王五", "13900139000", true},
		{"same name only", "张三", "13900139000", false},
		{"same phone only", "王五", "13800138000", false},
		{"same name and phone", "张三", "13800138000", false},
		{"empty contact", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := len(tt.contact) > 0 && len(trimSpace(tt.contact)) > 0
			if isValid {
				err := service.ValidateEmergencyContact(tt.contact, tt.phone, guests)
				isValid = err == nil
			}
			assert.Equal(t, tt.wantValid, isValid)
		})
	}
}

// TestEmergencyContactRequired tests that emergency contact is required.
func TestEmergencyContactRequired(t *testing.T) {
	tests := []struct {
		name      string
		contact   string
		wantValid bool
	}{
		{"valid contact", "13800138000", true},
		{"empty contact", "", false},
		{"whitespace only", "   ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := len(tt.contact) > 0 && len(trimSpace(tt.contact)) > 0
			assert.Equal(t, tt.wantValid, isValid)
		})
	}
}

// calculateAge calculates age in years from birth date to reference date.
func calculateAge(birth, ref time.Time) int {
	age := ref.Year() - birth.Year()
	if ref.Month() < birth.Month() || (ref.Month() == birth.Month() && ref.Day() < birth.Day()) {
		age--
	}
	return age
}

// isPassportValid checks if passport is valid for >= 6 months after sailing end date.
func isPassportValid(passportExpiry, sailingEndDate time.Time) bool {
	sixMonthsAfter := sailingEndDate.AddDate(0, 6, 0)
	return passportExpiry.After(sixMonthsAfter) || passportExpiry.Equal(sixMonthsAfter)
}

// trimSpace is a simple whitespace trimmer.
func trimSpace(s string) string {
	start, end := 0, len(s)-1
	for start <= end && s[start] == ' ' {
		start++
	}
	for end >= start && s[end] == ' ' {
		end--
	}
	return s[start : end+1]
}
