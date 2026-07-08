package service

import (
	"fmt"
	"time"
)

// GuestBookingInfo holds passenger information for a cruise booking guest.
type GuestBookingInfo struct {
	NameCN          string    `json:"name_cn" binding:"required"`
	NamePinyin      string    `json:"name_pinyin" binding:"required"`
	Phone           string    `json:"phone"`
	PassportNumber  string    `json:"passport_number" binding:"required"`
	PassportExpiry  time.Time `json:"passport_expiry" binding:"required"`
	BirthDate       time.Time `json:"birth_date" binding:"required"`
	Nationality     string    `json:"nationality"`
	IssuePlace      string    `json:"issue_place"`
	IsPrimaryBooker bool      `json:"is_primary_booker"`
	Gender          string    `json:"gender"`
}

// ValidatePrimaryBookerAge checks that the primary booker is at least 21 years old
// as of the booking date.
func ValidatePrimaryBookerAge(birthDate, bookingDate time.Time) error {
	age := bookingDate.Year() - birthDate.Year()
	// Adjust if birthday hasn't occurred yet this year
	if bookingDate.Month() < birthDate.Month() ||
		(bookingDate.Month() == birthDate.Month() && bookingDate.Day() < birthDate.Day()) {
		age--
	}

	if age < 21 {
		return fmt.Errorf("主要预订人必须年满21岁，当前年龄: %d", age)
	}
	return nil
}

// ValidatePassportExpiry checks that the passport expiry date covers at least
// 6 months after the return date of the sailing.
func ValidatePassportExpiry(passportExpiry, returnDate time.Time) error {
	requiredExpiry := returnDate.AddDate(0, 6, 0)
	if passportExpiry.Before(requiredExpiry) {
		return fmt.Errorf("护照有效期必须覆盖航次结束后6个月，当前有效期: %s，要求: %s",
			passportExpiry.Format("2006-01-02"), requiredExpiry.Format("2006-01-02"))
	}
	return nil
}

// ValidateEmergencyContact ensures the emergency contact is not one of the
// travelling guests. Cross-checks both name and phone number.
func ValidateEmergencyContact(emergencyContactName, emergencyContactPhone string, guests []GuestBookingInfo) error {
	for _, g := range guests {
		nameMatch := g.NameCN != "" && g.NameCN == emergencyContactName
		phoneMatch := g.Phone != "" && g.Phone == emergencyContactPhone
		if nameMatch || phoneMatch {
			return fmt.Errorf("紧急联系人不能是同行出游人: %s", emergencyContactName)
		}
	}
	return nil
}
