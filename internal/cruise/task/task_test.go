package task

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/travel-booking/server/internal/cruise/service"
)

func TestAsynqTaskTypes(t *testing.T) {
	require.Equal(t, service.AsynqTaskReleaseInventory, AsynqTaskType())
	require.Equal(t, "cruise:checkin-reminder", AsynqTaskCheckinReminder)
}
