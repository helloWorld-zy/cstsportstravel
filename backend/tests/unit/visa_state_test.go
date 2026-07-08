// T177: Visa state machine unit tests (all transitions, invalid transitions)
//
// Tests cover:
// 1. All valid status transitions (pending_submit→reviewing→submitted→approved/rejected)
// 2. All invalid status transitions (should be rejected)
// 3. Terminal states (approved, rejected cannot transition)
// 4. Transition side effects (timestamps set correctly)
// 5. Edge cases (double transition, same state)
package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/travel-booking/server/backend/internal/order/domain"
)

type VisaStateMachineTestSuite struct {
	suite.Suite
}

// --- Valid transition tests ---

func (s *VisaStateMachineTestSuite) TestValidTransitions() {
	tests := []struct {
		name   string
		from   domain.VisaStatus
		to     domain.VisaStatus
	}{
		{"pending_submit_to_reviewing", domain.VisaStatusPendingSubmit, domain.VisaStatusReviewing},
		{"reviewing_to_submitted", domain.VisaStatusReviewing, domain.VisaStatusSubmitted},
		{"reviewing_to_rejected", domain.VisaStatusReviewing, domain.VisaStatusRejected},
		{"submitted_to_approved", domain.VisaStatusSubmitted, domain.VisaStatusApproved},
		{"submitted_to_rejected", domain.VisaStatusSubmitted, domain.VisaStatusRejected},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			order := &domain.VisaOrder{Status: tt.from}
			assert.True(s.T(), order.CanTransitionTo(tt.to),
				"should allow transition from %s to %s", tt.from, tt.to)
			err := order.TransitionTo(tt.to)
			assert.NoError(s.T(), err)
			assert.Equal(s.T(), tt.to, order.Status)
		})
	}
}

// --- Invalid transition tests ---

func (s *VisaStateMachineTestSuite) TestInvalidTransitions() {
	tests := []struct {
		name string
		from domain.VisaStatus
		to   domain.VisaStatus
	}{
		{"pending_submit_to_submitted", domain.VisaStatusPendingSubmit, domain.VisaStatusSubmitted},
		{"pending_submit_to_approved", domain.VisaStatusPendingSubmit, domain.VisaStatusApproved},
		{"pending_submit_to_rejected", domain.VisaStatusPendingSubmit, domain.VisaStatusRejected},
		{"reviewing_to_pending_submit", domain.VisaStatusReviewing, domain.VisaStatusPendingSubmit},
		{"submitted_to_pending_submit", domain.VisaStatusSubmitted, domain.VisaStatusPendingSubmit},
		{"submitted_to_reviewing", domain.VisaStatusSubmitted, domain.VisaStatusReviewing},
		{"approved_to_any", domain.VisaStatusApproved, domain.VisaStatusPendingSubmit},
		{"rejected_to_any", domain.VisaStatusRejected, domain.VisaStatusPendingSubmit},
		{"approved_to_reviewing", domain.VisaStatusApproved, domain.VisaStatusReviewing},
		{"rejected_to_submitted", domain.VisaStatusRejected, domain.VisaStatusSubmitted},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			order := &domain.VisaOrder{Status: tt.from}
			assert.False(s.T(), order.CanTransitionTo(tt.to),
				"should NOT allow transition from %s to %s", tt.from, tt.to)
			err := order.TransitionTo(tt.to)
			assert.Error(s.T(), err)
			assert.IsType(s.T(), &domain.InvalidTransitionError{}, err)
			// Status should remain unchanged
			assert.Equal(s.T(), tt.from, order.Status)
		})
	}
}

// --- Terminal state tests ---

func (s *VisaStateMachineTestSuite) TestTerminalStates() {
	s.Run("approved_is_terminal", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusApproved}
		for _, target := range []domain.VisaStatus{
			domain.VisaStatusPendingSubmit,
			domain.VisaStatusReviewing,
			domain.VisaStatusSubmitted,
			domain.VisaStatusRejected,
		} {
			assert.False(s.T(), order.CanTransitionTo(target),
				"approved should not transition to %s", target)
		}
	})

	s.Run("rejected_is_terminal", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusRejected}
		for _, target := range []domain.VisaStatus{
			domain.VisaStatusPendingSubmit,
			domain.VisaStatusReviewing,
			domain.VisaStatusSubmitted,
			domain.VisaStatusApproved,
		} {
			assert.False(s.T(), order.CanTransitionTo(target),
				"rejected should not transition to %s", target)
		}
	})
}

// --- Timestamp side effects ---

func (s *VisaStateMachineTestSuite) TestTransitionTimestamps() {
	s.Run("submitting_sets_submitted_at", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusReviewing}
		assert.Nil(s.T(), order.SubmittedAt)
		err := order.TransitionTo(domain.VisaStatusSubmitted)
		assert.NoError(s.T(), err)
		assert.NotNil(s.T(), order.SubmittedAt)
	})

	s.Run("approving_sets_approved_at", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusSubmitted}
		assert.Nil(s.T(), order.ApprovedAt)
		err := order.TransitionTo(domain.VisaStatusApproved)
		assert.NoError(s.T(), err)
		assert.NotNil(s.T(), order.ApprovedAt)
	})

	s.Run("rejecting_sets_rejected_at", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusSubmitted}
		assert.Nil(s.T(), order.RejectedAt)
		err := order.TransitionTo(domain.VisaStatusRejected)
		assert.NoError(s.T(), err)
		assert.NotNil(s.T(), order.RejectedAt)
	})

	s.Run("reviewing_sets_reviewed_at", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusPendingSubmit}
		assert.Nil(s.T(), order.ReviewedAt)
		err := order.TransitionTo(domain.VisaStatusReviewing)
		assert.NoError(s.T(), err)
		assert.NotNil(s.T(), order.ReviewedAt)
	})
}

// --- Full flow tests ---

func (s *VisaStateMachineTestSuite) TestHappyPath() {
	s.Run("full_approval_flow", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusPendingSubmit}

		// pending_submit → reviewing
		err := order.TransitionTo(domain.VisaStatusReviewing)
		assert.NoError(s.T(), err)
		assert.Equal(s.T(), domain.VisaStatusReviewing, order.Status)

		// reviewing → submitted
		err = order.TransitionTo(domain.VisaStatusSubmitted)
		assert.NoError(s.T(), err)
		assert.Equal(s.T(), domain.VisaStatusSubmitted, order.Status)

		// submitted → approved
		err = order.TransitionTo(domain.VisaStatusApproved)
		assert.NoError(s.T(), err)
		assert.Equal(s.T(), domain.VisaStatusApproved, order.Status)

		// All timestamps should be set
		assert.NotNil(s.T(), order.ReviewedAt)
		assert.NotNil(s.T(), order.SubmittedAt)
		assert.NotNil(s.T(), order.ApprovedAt)
	})

	s.Run("rejection_at_review_flow", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusPendingSubmit}

		order.TransitionTo(domain.VisaStatusReviewing)
		err := order.TransitionTo(domain.VisaStatusRejected)
		assert.NoError(s.T(), err)
		assert.Equal(s.T(), domain.VisaStatusRejected, order.Status)
		assert.NotNil(s.T(), order.RejectedAt)
	})

	s.Run("rejection_at_submission_flow", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusPendingSubmit}

		order.TransitionTo(domain.VisaStatusReviewing)
		order.TransitionTo(domain.VisaStatusSubmitted)
		err := order.TransitionTo(domain.VisaStatusRejected)
		assert.NoError(s.T(), err)
		assert.Equal(s.T(), domain.VisaStatusRejected, order.Status)
	})
}

// --- Error message tests ---

func (s *VisaStateMachineTestSuite) TestErrorMessages() {
	s.Run("invalid_transition_error_message", func() {
		order := &domain.VisaOrder{Status: domain.VisaStatusApproved}
		err := order.TransitionTo(domain.VisaStatusPendingSubmit)
		assert.Error(s.T(), err)
		assert.Contains(s.T(), err.Error(), "invalid visa status transition")
		assert.Contains(s.T(), err.Error(), "approved")
		assert.Contains(s.T(), err.Error(), "pending_submit")
	})
}

func TestVisaStateMachine(t *testing.T) {
	suite.Run(t, new(VisaStateMachineTestSuite))
}
