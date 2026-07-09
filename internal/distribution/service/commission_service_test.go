package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/distribution/domain"
	"github.com/travel-booking/server/internal/distribution/repository"
)

func setupCommissionCalcTestDB(t *testing.T) *gorm.DB {
	dsn := fmt.Sprintf("file:commission-calc-test-%s-%d?mode=memory&cache=shared", t.Name(), time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	schema := `
CREATE TABLE distributor (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL DEFAULT 1,
    user_id INTEGER NOT NULL,
    distributor_no TEXT NOT NULL,
    distributor_type TEXT NOT NULL DEFAULT 'personal',
    level INTEGER NOT NULL DEFAULT 1,
    grade TEXT NOT NULL DEFAULT 'normal',
    status TEXT NOT NULL DEFAULT 'pending',
    audit_deadline DATETIME,
    real_name TEXT,
    id_card_number TEXT,
    id_card_front_url TEXT,
    id_card_back_url TEXT,
    enterprise_name TEXT,
    credit_code TEXT,
    business_license_url TEXT,
    bank_name TEXT,
    bank_account_name TEXT,
    bank_account_number TEXT,
    phone TEXT NOT NULL,
    email TEXT,
    promotion_channel TEXT,
    invite_code TEXT,
    agreement_signed_at DATETIME,
    agreement_signed_ip TEXT,
    agreement_deadline DATETIME,
    grade_valid_until DATETIME,
    frozen_reason TEXT,
    frozen_until DATETIME,
    total_commission INTEGER NOT NULL DEFAULT 0,
    withdrawable_amount INTEGER NOT NULL DEFAULT 0,
    frozen_amount INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE commission_detail (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tenant_id INTEGER NOT NULL,
    order_id INTEGER NOT NULL,
    distributor_id INTEGER NOT NULL,
    commission_level INTEGER NOT NULL,
    order_actual_amount INTEGER NOT NULL DEFAULT 0,
    commission_rate REAL NOT NULL DEFAULT 0,
    commission_amount INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending',
    frozen_until DATETIME,
    settled_at DATETIME,
    withdrawn_at DATETIME,
    recovered_amount INTEGER,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	require.NoError(t, db.Exec(schema).Error)
	return db
}

func createCommissionCalcDistributor(t *testing.T, db *gorm.DB, userID int64, grade string) *domain.Distributor {
	d := &domain.Distributor{
		TenantID:        1,
		UserID:          userID,
		DistributorNo: fmt.Sprintf("D%03d", userID),
		DistributorType: domain.DistributorTypePersonal,
		Grade:           grade,
		Status:          domain.DistributorStatusActive,
		Phone:           "13800000000",
		RealName:        "Test",
	}
	require.NoError(t, db.Create(d).Error)
	return d
}

func int64Ptr(v int64) *int64 {
	return &v
}

func TestDefaultFreezeDaysConfig(t *testing.T) {
	config := DefaultFreezeDaysConfig()
	assert.Equal(t, 7, config.DomesticDays)
	assert.Equal(t, 15, config.OutboundDays)
	assert.Equal(t, 15, config.CruiseDays)
}

func TestCommissionService_CalculateCommission_Level1AndLevel2(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist1 := createCommissionCalcDistributor(t, db, 1, domain.DistributorGradeNormal)
	dist2 := createCommissionCalcDistributor(t, db, 2, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	input := CommissionInput{
		TenantID:          1,
		OrderID:           100,
		OrderActualAmount: 10000, // 10000 fen = 100 yuan
		ProductCategory:   "outbound",
		DistributorIDL1:   &dist1.ID,
		DistributorIDL2:   &dist2.ID,
		Level1Rate:        8.0,
		Level2Rate:        3.0,
	}

	result, err := svc.CalculateCommission(input)
	require.NoError(t, err)
	require.NotNil(t, result.Level1Commission)
	require.NotNil(t, result.Level2Commission)

	assert.Equal(t, int64(800), result.Level1Commission.CommissionAmount)
	assert.Equal(t, int64(300), result.Level2Commission.CommissionAmount)
	assert.Equal(t, domain.DistributorLevel1, result.Level1Commission.CommissionLevel)
	assert.Equal(t, domain.DistributorLevel2, result.Level2Commission.CommissionLevel)
}

func TestCommissionService_CalculateCommission_Level2Nil(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist1 := createCommissionCalcDistributor(t, db, 3, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	input := CommissionInput{
		TenantID:          1,
		OrderID:           101,
		OrderActualAmount: 5000, // 50 yuan
		ProductCategory:   "domestic",
		DistributorIDL1:   &dist1.ID,
		DistributorIDL2:   nil,
		Level1Rate:        5.0,
		Level2Rate:        2.0,
	}

	result, err := svc.CalculateCommission(input)
	require.NoError(t, err)
	require.NotNil(t, result.Level1Commission)
	assert.Nil(t, result.Level2Commission)
	assert.Equal(t, int64(250), result.Level1Commission.CommissionAmount)
}

func TestCommissionService_CalculateCommission_CapAt50Percent(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist1 := createCommissionCalcDistributor(t, db, 5, domain.DistributorGradeNormal)
	dist2 := createCommissionCalcDistributor(t, db, 6, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	input := CommissionInput{
		TenantID:          1,
		OrderID:           102,
		OrderActualAmount: 1000, // 10 yuan
		ProductCategory:   "domestic",
		DistributorIDL1:   &dist1.ID,
		DistributorIDL2:   &dist2.ID,
		Level1Rate:        40,
		Level2Rate:        20, // total 60% > 50% cap
	}

	result, err := svc.CalculateCommission(input)
	require.NoError(t, err)
	require.NotNil(t, result.Level1Commission)
	require.NotNil(t, result.Level2Commission)

	// 50% cap on 1000 fen = 500 fen total
	assert.Equal(t, int64(500), result.Level1Commission.CommissionAmount+result.Level2Commission.CommissionAmount)
}

func TestCommissionService_CalculateCommission_RoundsToFen(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist := createCommissionCalcDistributor(t, db, 7, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	input := CommissionInput{
		TenantID:          1,
		OrderID:           103,
		OrderActualAmount: 10000, // 100 yuan
		ProductCategory:   "domestic",
		DistributorIDL1:   &dist.ID,
		DistributorIDL2:   nil,
		Level1Rate:        33.335, // 33.335% of 10000 fen = 3333.5 fen -> round to 3334 fen
		Level2Rate:        0,
	}

	result, err := svc.CalculateCommission(input)
	require.NoError(t, err)
	require.NotNil(t, result.Level1Commission)
	assert.Equal(t, int64(3334), result.Level1Commission.CommissionAmount)
}

func TestCommissionService_CalculateCommission_SeniorFreezeAcceleration(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	distNormal := createCommissionCalcDistributor(t, db, 8, domain.DistributorGradeNormal)
	distSenior := createCommissionCalcDistributor(t, db, 9, domain.DistributorGradeSenior)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	normalResult, err := svc.CalculateCommission(CommissionInput{
		TenantID:          1,
		OrderID:           104,
		OrderActualAmount: 10000,
		ProductCategory:   "domestic",
		DistributorIDL1:   &distNormal.ID,
		Level1Rate:        5,
		Level2Rate:        0,
	})
	require.NoError(t, err)

	seniorResult, err := svc.CalculateCommission(CommissionInput{
		TenantID:          1,
		OrderID:           105,
		OrderActualAmount: 10000,
		ProductCategory:   "domestic",
		DistributorIDL1:   &distSenior.ID,
		Level1Rate:        5,
		Level2Rate:        0,
	})
	require.NoError(t, err)

	// Senior grade gets T+3 freeze regardless of category.
	require.NotNil(t, normalResult.Level1Commission.FrozenUntil)
	require.NotNil(t, seniorResult.Level1Commission.FrozenUntil)
	assert.True(t, seniorResult.Level1Commission.FrozenUntil.Before(*normalResult.Level1Commission.FrozenUntil))
}

func TestCommissionService_CalculateCommission_Validation(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist := createCommissionCalcDistributor(t, db, 10, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	svc := NewCommissionService(nil, distRepo, db, zap.NewNop())

	tests := []struct {
		name    string
		input   CommissionInput
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid input",
			input: CommissionInput{
				OrderActualAmount: 1000,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        5.0,
				Level2Rate:        2.0,
			},
			wantErr: false,
		},
		{
			name: "zero order amount",
			input: CommissionInput{
				OrderActualAmount: 0,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        5.0,
				Level2Rate:        2.0,
			},
			wantErr: true,
			errMsg:  "order actual amount must be positive",
		},
		{
			name: "negative order amount",
			input: CommissionInput{
				OrderActualAmount: -100,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        5.0,
				Level2Rate:        2.0,
			},
			wantErr: true,
			errMsg:  "order actual amount must be positive",
		},
		{
			name: "level1 rate too low",
			input: CommissionInput{
				OrderActualAmount: 1000,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        0.05,
				Level2Rate:        0.02,
			},
			wantErr: true,
			errMsg:  "level1 rate must be between",
		},
		{
			name: "level1 rate too high",
			input: CommissionInput{
				OrderActualAmount: 1000,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        51.0,
				Level2Rate:        2.0,
			},
			wantErr: true,
			errMsg:  "level1 rate must be between",
		},
		{
			name: "level2 rate exceeds level1",
			input: CommissionInput{
				OrderActualAmount: 1000,
				DistributorIDL1:   &dist.ID,
				Level1Rate:        3.0,
				Level2Rate:        5.0,
			},
			wantErr: true,
			errMsg:  "level2 rate",
		},
		{
			name: "missing distributor_l1",
			input: CommissionInput{
				OrderActualAmount: 1000,
				Level1Rate:        5.0,
				Level2Rate:        2.0,
			},
			wantErr: true,
			errMsg:  "distributor_id_l1 is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.CalculateCommission(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCommissionService_SaveCommission(t *testing.T) {
	db := setupCommissionCalcTestDB(t)
	dist1 := createCommissionCalcDistributor(t, db, 20, domain.DistributorGradeNormal)
	dist2 := createCommissionCalcDistributor(t, db, 21, domain.DistributorGradeNormal)
	distRepo := repository.NewDistributorRepository(db)
	commRepo := repository.NewCommissionRepository(db)
	svc := NewCommissionService(commRepo, distRepo, db, zap.NewNop())

	now := time.Now()
	result := &CommissionResult{
		Level1Commission: &domain.CommissionDetail{
			TenantID:          1,
			OrderID:           200,
			DistributorID:     dist1.ID,
			CommissionLevel:   domain.DistributorLevel1,
			OrderActualAmount: 10000,
			CommissionRate:    5,
			CommissionAmount:  500,
			Status:            domain.CommissionStatusPending,
			FrozenUntil:       &now,
		},
		Level2Commission: &domain.CommissionDetail{
			TenantID:          1,
			OrderID:           200,
			DistributorID:     dist2.ID,
			CommissionLevel:   domain.DistributorLevel2,
			OrderActualAmount: 10000,
			CommissionRate:    3,
			CommissionAmount:  300,
			Status:            domain.CommissionStatusPending,
			FrozenUntil:       &now,
		},
	}

	require.NoError(t, svc.SaveCommission(result))

	commissions, err := commRepo.FindByOrderID(1, 200)
	require.NoError(t, err)
	assert.Len(t, commissions, 2)

	dist1Updated, err := distRepo.FindByID(1, dist1.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(500), dist1Updated.TotalCommission)

	dist2Updated, err := distRepo.FindByID(1, dist2.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(300), dist2Updated.TotalCommission)
}
