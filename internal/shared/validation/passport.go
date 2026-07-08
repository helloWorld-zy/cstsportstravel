package validation

import (
	"fmt"
	"time"
)

func PassportExpiryValid(passportExpiry, returnDate time.Time, requiredMonths int) error {
	if requiredMonths <= 0 {
		requiredMonths = 6
	}
	minValidity := returnDate.AddDate(0, requiredMonths, 0)
	if passportExpiry.Before(minValidity) {
		return fmt.Errorf("护照有效期不足：到期日 %s 不满足回程日期 %s 后 %d 个月的要求（至少需到 %s）",
			passportExpiry.Format("2006-01-02"),
			returnDate.Format("2006-01-02"),
			requiredMonths,
			minValidity.Format("2006-01-02"))
	}
	return nil
}
