// Package domain defines the core domain models for the order system.
package domain

import "time"

// VisaStatus represents the status of a visa order.
type VisaStatus string

const (
	VisaStatusPendingSubmit VisaStatus = "pending_submit" // 待提交
	VisaStatusReviewing     VisaStatus = "reviewing"      // 审核中
	VisaStatusSubmitted     VisaStatus = "submitted"      // 已送签
	VisaStatusApproved      VisaStatus = "approved"       // 已出签
	VisaStatusRejected      VisaStatus = "rejected"       // 拒签
)

// VisaOrder represents a visa application order.
type VisaOrder struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	OrderID         uint       `json:"orderId" gorm:"index;not null"`
	OrderNo         string     `json:"orderNo" gorm:"size:32;not null"`
	UserID          uint       `json:"userId" gorm:"index;not null"`
	VisaType        string     `json:"visaType" gorm:"size:20;not null"`
	DestinationCountry string  `json:"destinationCountry" gorm:"size:50;not null"`
	Status          VisaStatus `json:"status" gorm:"size:20;not null;default:'pending_submit'"`
	SubmitDeadline  *time.Time `json:"submitDeadline"`
	SubmittedAt     *time.Time `json:"submittedAt"`
	ReviewedAt      *time.Time `json:"reviewedAt"`
	ApprovedAt      *time.Time `json:"approvedAt"`
	RejectedAt      *time.Time `json:"rejectedAt"`
	RejectReason    string     `json:"rejectReason" gorm:"size:500"`
	TrackingNumber  string     `json:"trackingNumber" gorm:"size:50"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

// ValidTransitions defines the allowed status transitions for visa orders.
// Key: current status -> Value: list of allowed next statuses.
var ValidTransitions = map[VisaStatus][]VisaStatus{
	VisaStatusPendingSubmit: {VisaStatusReviewing},
	VisaStatusReviewing:     {VisaStatusSubmitted, VisaStatusRejected},
	VisaStatusSubmitted:     {VisaStatusApproved, VisaStatusRejected},
	VisaStatusApproved:      {}, // terminal state
	VisaStatusRejected:      {}, // terminal state
}

// CanTransitionTo checks if the visa order can transition from its current status to the target status.
func (v *VisaOrder) CanTransitionTo(target VisaStatus) bool {
	allowed, exists := ValidTransitions[v.Status]
	if !exists {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

// TransitionTo performs the status transition if valid, returning an error if invalid.
func (v *VisaOrder) TransitionTo(target VisaStatus) error {
	if !v.CanTransitionTo(target) {
		return &InvalidTransitionError{From: v.Status, To: target}
	}
	now := time.Now()
	v.Status = target
	switch target {
	case VisaStatusSubmitted:
		v.SubmittedAt = &now
	case VisaStatusReviewing:
		v.ReviewedAt = &now
	case VisaStatusApproved:
		v.ApprovedAt = &now
	case VisaStatusRejected:
		v.RejectedAt = &now
	}
	return nil
}

// InvalidTransitionError is returned when a visa status transition is not allowed.
type InvalidTransitionError struct {
	From VisaStatus
	To   VisaStatus
}

func (e *InvalidTransitionError) Error() string {
	return "invalid visa status transition: " + string(e.From) + " -> " + string(e.To)
}
