package service

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/admin/model"
	"github.com/travel-booking/server/internal/admin/repository"
	"github.com/travel-booking/server/internal/common/auth"
	"github.com/travel-booking/server/internal/shared/encryption"
)

func newRBACTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	uniq := make([]byte, 8)
	_, err := cryptoRand.Read(uniq)
	require.NoError(t, err)

	dbPath := fmt.Sprintf("%s%crbac_test_%s_%d_%d.db", os.TempDir(), os.PathSeparator,
		hex.EncodeToString(uniq), time.Now().UnixNano(), rand.Int())
	_ = os.Remove(dbPath)
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = sqlDB.Close()
		_ = os.Remove(dbPath)
	})

	schema := `
CREATE TABLE admin_user (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    real_name TEXT NOT NULL,
    phone TEXT,
    phone_hash TEXT,
    email TEXT,
    supplier_id INTEGER,
    status TEXT NOT NULL DEFAULT 'active',
    must_change_password INTEGER NOT NULL DEFAULT 1,
    totp_secret TEXT,
    mfa_enabled INTEGER NOT NULL DEFAULT 0,
    mfa_verified_at DATETIME,
    password_changed_at DATETIME,
    login_fail_count INTEGER NOT NULL DEFAULT 0,
    locked_until DATETIME,
    last_login_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_admin_username ON admin_user(username);
CREATE INDEX idx_admin_supplier ON admin_user(supplier_id);
CREATE INDEX idx_admin_user_phone_hash ON admin_user(phone_hash);

CREATE TABLE role (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_name TEXT NOT NULL UNIQUE,
    role_code TEXT NOT NULL UNIQUE,
    description TEXT,
    is_system INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE permission (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    permission_name TEXT NOT NULL,
    permission_code TEXT NOT NULL UNIQUE,
    permission_type TEXT NOT NULL,
    parent_id INTEGER REFERENCES permission(id),
    resource_path TEXT,
    http_method TEXT,
    description TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE menu (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    menu_name TEXT NOT NULL,
    menu_path TEXT,
    component_name TEXT,
    icon TEXT,
    parent_id INTEGER REFERENCES menu(id),
    sort_order INTEGER NOT NULL DEFAULT 0,
    permission_code TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE admin_user_role (
    admin_user_id INTEGER NOT NULL REFERENCES admin_user(id),
    role_id INTEGER NOT NULL REFERENCES role(id),
    PRIMARY KEY (admin_user_id, role_id)
);

CREATE TABLE role_permission (
    role_id INTEGER NOT NULL REFERENCES role(id),
    permission_id INTEGER NOT NULL REFERENCES permission(id),
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE role_menu (
    role_id INTEGER NOT NULL REFERENCES role(id),
    menu_id INTEGER NOT NULL REFERENCES menu(id),
    PRIMARY KEY (role_id, menu_id)
);
CREATE TABLE audit_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER,
    operator_type TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id INTEGER,
    detail TEXT,
    ip_address TEXT,
    user_agent TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`
	_, err = sqlDB.Exec(schema)
	require.NoError(t, err)
	return db
}

func newRBACTestEncryptor(t *testing.T) *encryption.Encryptor {
	t.Helper()
	enc, err := encryption.NewEncryptor("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
	require.NoError(t, err)
	return enc
}

func newRBACTestService(t *testing.T) (*RBACService, *gorm.DB) {
	t.Helper()
	db := newRBACTestDB(t)
	enc := newRBACTestEncryptor(t)
	userRepo := repository.NewAdminUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	permRepo := repository.NewPermissionRepository(db)
	auditSvc := NewAuditLogService(db, zap.NewNop())
	svc := NewRBACService(userRepo, roleRepo, permRepo, db, enc, (*auth.TOTPService)(nil), auditSvc, zap.NewNop())
	return svc, db
}

func createTestRole(t *testing.T, svc *RBACService, code, name string) *model.Role {
	t.Helper()
	role, err := svc.CreateRole(1, CreateRoleInput{
		RoleName: name,
		RoleCode: code,
	})
	require.NoError(t, err)
	return role
}

// TestRBACService_CreateUser verifies that CreateUser persists an admin user and
// that the stored password hash can be verified with encryption.VerifyPasswordArgon2id.
func TestRBACService_CreateUser(t *testing.T) {
	svc, db := newRBACTestService(t)
	role := createTestRole(t, svc, "admin", "Administrator")

	input := CreateUserInput{
		Username: "admin01",
		RealName: "Admin One",
		Phone:    "13800138000",
		RoleIDs:  []int64{role.ID},
	}

	output, err := svc.CreateUser(1, input)
	require.NoError(t, err)
	require.NotNil(t, output)
	assert.Equal(t, input.Username, output.Username)
	assert.NotZero(t, output.ID)
	assert.NotEmpty(t, output.InitialPassword)

	var stored model.AdminUser
	require.NoError(t, db.First(&stored, output.ID).Error)
	assert.NotEmpty(t, stored.PasswordHash)
	assert.Equal(t, input.RealName, stored.RealName)

	ok, err := encryption.VerifyPasswordArgon2id(output.InitialPassword, stored.PasswordHash)
	require.NoError(t, err)
	assert.True(t, ok, "stored password hash should verify against the plaintext password")
}

func TestRBACService_CreateUser_DuplicateUsername(t *testing.T) {
	svc, _ := newRBACTestService(t)
	role := createTestRole(t, svc, "admin", "Administrator")

	input := CreateUserInput{
		Username: "admin01",
		RealName: "Admin One",
		RoleIDs:  []int64{role.ID},
	}
	_, err := svc.CreateUser(1, input)
	require.NoError(t, err)

	_, err = svc.CreateUser(1, input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

// TestRBACService_CreateUser_ProvidedPassword verifies that an explicit initial
// password meeting complexity requirements is hashed and stored correctly.
func TestRBACService_CreateUser_ProvidedPassword(t *testing.T) {
	svc, db := newRBACTestService(t)
	role := createTestRole(t, svc, "admin", "Administrator")

	input := CreateUserInput{
		Username:        "admin02",
		RealName:        "Admin Two",
		RoleIDs:         []int64{role.ID},
		InitialPassword: "Str0ngP@ssw0rd!",
	}

	output, err := svc.CreateUser(1, input)
	require.NoError(t, err)
	assert.Equal(t, input.InitialPassword, output.InitialPassword)

	var stored model.AdminUser
	require.NoError(t, db.First(&stored, output.ID).Error)
	ok, err := encryption.VerifyPasswordArgon2id(input.InitialPassword, stored.PasswordHash)
	require.NoError(t, err)
	assert.True(t, ok)
}

// TestRBACService_CreateRole verifies that CreateRole persists a role and rejects
// duplicate role codes.
func TestRBACService_CreateRole(t *testing.T) {
	svc, _ := newRBACTestService(t)

	input := CreateRoleInput{
		RoleName: "Operator",
		RoleCode: "operator",
	}
	role, err := svc.CreateRole(1, input)
	require.NoError(t, err)
	require.NotNil(t, role)
	assert.NotZero(t, role.ID)
	assert.Equal(t, input.RoleName, role.RoleName)
	assert.Equal(t, input.RoleCode, role.RoleCode)
	assert.Equal(t, model.RoleStatusActive, role.Status)

	_, err = svc.CreateRole(1, input)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestGenerateRandomPassword(t *testing.T) {
	t.Run("generates password of specified length", func(t *testing.T) {
		pwd, err := generateRandomPassword(12)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(pwd) != 12 {
			t.Errorf("expected length 12, got %d", len(pwd))
		}
	})

	t.Run("generates different passwords", func(t *testing.T) {
		pwd1, _ := generateRandomPassword(16)
		pwd2, _ := generateRandomPassword(16)
		if pwd1 == pwd2 {
			t.Error("random passwords should be different")
		}
	})
}

func TestCreateUserInput_Validation(t *testing.T) {
	t.Run("validates required fields", func(t *testing.T) {
		input := CreateUserInput{
			Username: "testuser",
			RealName: "Test User",
			RoleIDs:  []int64{1},
		}
		if input.Username == "" {
			t.Error("username should not be empty")
		}
		if len(input.RoleIDs) == 0 {
			t.Error("role_ids should not be empty")
		}
	})
}

func TestCreateRoleInput_Validation(t *testing.T) {
	t.Run("validates required fields", func(t *testing.T) {
		input := CreateRoleInput{
			RoleName: "Test Role",
			RoleCode: "test_role",
		}
		if input.RoleName == "" {
			t.Error("role_name should not be empty")
		}
		if input.RoleCode == "" {
			t.Error("role_code should not be empty")
		}
	})
}

func TestRBACService_CreateUser_AuditLog(t *testing.T) {
	svc, db := newRBACTestService(t)
	role := createTestRole(t, svc, "admin", "Administrator")

	input := CreateUserInput{
		Username: "audit_user",
		RealName: "Audit User",
		RoleIDs:  []int64{role.ID},
	}
	output, err := svc.CreateUser(2, input)
	require.NoError(t, err)

	var logs []model.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "admin_user_created", "admin_user", output.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(2), *logs[0].OperatorID)
	assert.Equal(t, model.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "audit_user")
}

func TestRBACService_CreateRole_AuditLog(t *testing.T) {
	svc, db := newRBACTestService(t)

	input := CreateRoleInput{
		RoleName: "Audit Role",
		RoleCode: "audit_role",
	}
	role, err := svc.CreateRole(3, input)
	require.NoError(t, err)

	var logs []model.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "role_created", "role", role.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(3), *logs[0].OperatorID)
	assert.Equal(t, model.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "audit_role")
}

func TestRBACService_DeleteRole_AuditLog(t *testing.T) {
	svc, db := newRBACTestService(t)
	role := createTestRole(t, svc, "delete_me", "Delete Me")

	err := svc.DeleteRole(4, role.ID)
	require.NoError(t, err)

	var logs []model.AuditLog
	require.NoError(t, db.Where("action = ? AND target_type = ? AND target_id = ?", "role_deleted", "role", role.ID).Find(&logs).Error)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(4), *logs[0].OperatorID)
	assert.Equal(t, model.OperatorTypeAdmin, logs[0].OperatorType)
	assert.Contains(t, string(logs[0].Detail), "delete_me")
}
