package event

import (
	"testing"

	"github.com/stretchr/testify/require"
	sharedevent "github.com/travel-booking/server/internal/shared/event"
)

func TestCabinAssignedHandler_SubjectConsistency(t *testing.T) {
	h := NewCabinAssignedHandler(nil, nil)
	require.Equal(t, sharedevent.SubjectCabinAssigned, h.Subject())
}
