// Package task handles Asynq scheduled tasks for the analytics module.
package task

import (
	"testing"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
)

func TestMarketingTaskTypes(t *testing.T) {
	require.Equal(t, "analytics:daily_sales_aggregation", TaskTypeDailySalesAggregation)
	require.Equal(t, "analytics:rfm_calculation", TaskTypeRFMCalculation)
}

func TestRegisterAsynqHandlers(t *testing.T) {
	mux := asynq.NewServeMux()
	// Registration only; nil dependencies are safe because handlers are not executed.
	RegisterAsynqHandlers(mux, nil, nil, nil, nil)
}
