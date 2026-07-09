package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/middleware"
	"github.com/travel-booking/server/internal/common/response"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/user/model"
	"github.com/travel-booking/server/internal/user/repository"
)

const (
	defaultNicknamePrefix = "旅行者"
	defaultAvatarURL      = "/static/images/default-avatar.png"
	maxLoginAttempts      = 5
	lockDuration          = 15 * time.Minute
)

// UserService provides business logic for user registration, login, and profile.
type UserService struct {
	repo       *repository.UserRepository
	rdb        *redis.Client
	smsService *SMSService
	jwtManager *middleware.JWTManager
	encryptor  *encryption.Encryptor
	logger     *zap.Logger
	cfg        *config.Config
}

// NewUserService creates a new UserService.
func NewUserService(
	repo *repository.UserRepository,
	rdb *redis.Client,
	smsService *SMSService,
	jwtManager *middleware.JWTManager,
	encryptor *encryption.Encryptor,
	logger *zap.Logger,
	cfg *config.Config,
) *UserService {
	return &UserService{
		repo:       repo,
		rdb:        rdb,
		smsService: smsService,
		jwtManager: jwtManager,
		encryptor:  encryptor,
		logger:     logger,
		cfg:        cfg,
	}
}

// LoginRequest is the request body for login/register.
type LoginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required,len=6"`
}

// LoginResponse is the response for a successful login.
type LoginResponse struct {
	User         *UserResponse `json:"user"`
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token"`
	IsNewUser    bool          `json:"is_new_user"`
}

// UserResponse is the public representation of a user (masks sensitive fields).
type UserResponse struct {
	ID             int64  `json:"id"`
	Phone          string `json:"phone"`
	Nickname       string `json:"nickname"`
	AvatarURL      string `json:"avatar_url"`
	RealNameStatus string `json:"real_name_status"`
	MemberLevel    int    `json:"member_level"`
	Status         string `json:"status"`
	LastLoginAt    string `json:"last_login,omitempty"`
	CreatedAt      string `json:"created_at"`
}

// SetPasswordRequest is the request body for setting a password.
// When the user already has a password_hash, OldPassword must be provided and
// verified before the new password is applied.
type SetPasswordRequest struct {
	OldPassword string `json:"old_password"`
	Password    string `json:"password" binding:"required"`
}

// loginLockKey returns the Redis key tracking failed login attempts for a phone hash.
func loginLockKey(phoneHash string) string {
	return fmt.Sprintf("user:login_lock:%s", phoneHash)
}

// isAccountLocked checks whether the account is temporarily locked in Redis.
func (s *UserService) isAccountLocked(ctx context.Context, phoneHash string) (bool, error) {
	if s.rdb == nil {
		return false, nil
	}
	expiresAt, err := s.rdb.Get(ctx, loginLockKey(phoneHash)).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	lockedUntil, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return false, err
	}
	return time.Now().Before(lockedUntil), nil
}

// recordLoginFailure increments failed login attempts and sets/extends the lock.
func (s *UserService) recordLoginFailure(ctx context.Context, phoneHash string) error {
	if s.rdb == nil {
		return nil
	}
	key := loginLockKey(phoneHash)
	count, err := s.rdb.Incr(ctx, key+":count").Result()
	if err != nil {
		return err
	}
	if count >= maxLoginAttempts {
		lockedUntil := time.Now().Add(lockDuration).Format(time.RFC3339)
		if err := s.rdb.Set(ctx, key, lockedUntil, lockDuration).Err(); err != nil {
			return err
		}
	}
	// Expire the counter shortly after the lock window so it self-resets.
	_ = s.rdb.Expire(ctx, key+":count", lockDuration+time.Minute)
	return nil
}

// resetLoginFailure clears failed login attempts from Redis.
func (s *UserService) resetLoginFailure(ctx context.Context, phoneHash string) error {
	if s.rdb == nil {
		return nil
	}
	return s.rdb.Del(ctx, loginLockKey(phoneHash), loginLockKey(phoneHash)+":count").Err()
}

// LoginOrRegister handles phone+SMS code login, creating a new user if not found.
func (s *UserService) LoginOrRegister(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	phoneHash := s.encryptor.HashDeterministic(req.Phone)

	// R110: Check Redis-based account lock before attempting login.
	locked, err := s.isAccountLocked(ctx, phoneHash)
	if err != nil {
		s.logger.Warn("failed to check login lock", zap.Error(err))
	}
	if locked {
		return nil, ErrAccountLocked
	}

	// Verify SMS code
	if err := s.smsService.VerifyCode(ctx, req.Phone, req.Code); err != nil {
		_ = s.recordLoginFailure(ctx, phoneHash)
		return nil, err
	}

	// Find or create user
	user, err := s.repo.FindByPhoneHash(phoneHash)
	isNewUser := false

	if err == gorm.ErrRecordNotFound {
		encryptedPhone, encErr := s.encryptor.Encrypt(req.Phone)
		if encErr != nil {
			return nil, fmt.Errorf("encrypt phone: %w", encErr)
		}
		// Create new user
		user = &model.UserAccount{
			Phone:          encryptedPhone,
			PhoneHash:      phoneHash,
			Nickname:       fmt.Sprintf("%s%s", defaultNicknamePrefix, req.Phone[7:]),
			AvatarURL:      defaultAvatarURL,
			RealNameStatus: model.RNStatusUnverified,
			MemberLevel:    1,
			Status:         model.UserStatusActive,
		}
		if err := s.repo.Create(user); err != nil {
			s.logger.Error("failed to create user", zap.Error(err))
			return nil, fmt.Errorf("create user: %w", err)
		}
		isNewUser = true
		s.logger.Info("new user registered", zap.Int64("user_id", user.ID))
	} else if err != nil {
		s.logger.Error("failed to find user", zap.Error(err))
		return nil, fmt.Errorf("find user: %w", err)
	}

	// Check user status
	if user.Status == model.UserStatusFrozen {
		return nil, ErrAccountFrozen
	}
	if user.Status == model.UserStatusDeleted {
		return nil, ErrAccountDeleted
	}

	// Clear Redis lock on successful login
	_ = s.resetLoginFailure(ctx, phoneHash)

	// Generate tokens
	accessToken, refreshToken, err := s.jwtManager.GenerateTokenPair(
		user.ID, "user", nil, nil,
	)
	if err != nil {
		s.logger.Error("failed to generate tokens", zap.Int64("user_id", user.ID), zap.Error(err))
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	// R111: Update dedicated last_login timestamp
	now := time.Now()
	if err := s.repo.UpdateLastLogin(user.ID, now); err != nil {
		s.logger.Warn("failed to update last login", zap.Int64("user_id", user.ID), zap.Error(err))
	}

	return &LoginResponse{
		User:         s.toUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IsNewUser:    isNewUser,
	}, nil
}

// SetPassword sets or updates the user's password after enforcing the admin password policy.
// If the user already has a password_hash, the old password must be supplied and
// verified with VerifyPasswordArgon2id before the update is applied.
func (s *UserService) SetPassword(userID int64, req SetPasswordRequest) error {
	if err := encryption.ValidatePasswordComplexity(req.Password); err != nil {
		return err
	}

	user, err := s.repo.FindByID(userID)
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	if user.PasswordHash != "" {
		if req.OldPassword == "" {
			return ErrOldPasswordRequired
		}
		ok, err := encryption.VerifyPasswordArgon2id(req.OldPassword, user.PasswordHash)
		if err != nil {
			return fmt.Errorf("verify old password: %w", err)
		}
		if !ok {
			return ErrOldPasswordMismatch
		}
	}

	hash, err := encryption.HashPasswordArgon2id(req.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.repo.Update(&model.UserAccount{ID: userID}, map[string]interface{}{
		"password_hash": hash,
	}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

// RequestPasswordReset returns a clear error because the password-reset channel is not open yet.
func (s *UserService) RequestPasswordReset(phone string) error {
	return ErrPasswordResetNotAvailable
}

// GetProfile returns the user profile for the given user ID.
func (s *UserService) GetProfile(userID int64) (*UserResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	return s.toUserResponse(user), nil
}

// UpdateProfileRequest is the request body for updating profile.
type UpdateProfileRequest struct {
	Nickname  string `json:"nickname" binding:"max=50"`
	AvatarURL string `json:"avatar_url"`
}

// UpdateProfile updates the user profile.
func (s *UserService) UpdateProfile(userID int64, req UpdateProfileRequest) (*UserResponse, error) {
	fields := map[string]interface{}{}
	if req.Nickname != "" {
		fields["nickname"] = req.Nickname
	}
	if req.AvatarURL != "" {
		fields["avatar_url"] = req.AvatarURL
	}

	if len(fields) > 0 {
		user := &model.UserAccount{ID: userID}
		if err := s.repo.Update(user, fields); err != nil {
			return nil, err
		}
	}

	return s.GetProfile(userID)
}

// RefreshToken validates a refresh token and generates a new token pair.
func (s *UserService) RefreshToken(refreshTokenStr string) (accessToken, refreshToken string, err error) {
	claims, err := s.jwtManager.ValidateToken(refreshTokenStr)
	if err != nil {
		return "", "", fmt.Errorf("invalid refresh token: %w", err)
	}
	if claims.TokenType != middleware.TokenTypeRefresh {
		return "", "", fmt.Errorf("invalid token type")
	}

	// Verify user still exists and is active
	user, err := s.repo.FindByID(claims.UserID)
	if err != nil {
		return "", "", fmt.Errorf("user not found: %w", err)
	}
	if user.Status != model.UserStatusActive {
		return "", "", ErrAccountFrozen
	}

	return s.jwtManager.GenerateTokenPair(user.ID, claims.UserType, claims.Roles, claims.Perms)
}

// toUserResponse converts a UserAccount to a UserResponse with masked phone.
func (s *UserService) toUserResponse(user *model.UserAccount) *UserResponse {
	phone, err := s.encryptor.Decrypt(user.Phone)
	if err != nil {
		s.logger.Warn("failed to decrypt user phone", zap.Int64("user_id", user.ID), zap.Error(err))
		phone = ""
	}
	maskedPhone := response.MaskPhone(phone)
	resp := &UserResponse{
		ID:             user.ID,
		Phone:          maskedPhone,
		Nickname:       user.Nickname,
		AvatarURL:      user.AvatarURL,
		RealNameStatus: user.RealNameStatus,
		MemberLevel:    user.MemberLevel,
		Status:         user.Status,
		CreatedAt:      user.CreatedAt.Format(time.RFC3339),
	}
	if user.LastLoginAt != nil {
		resp.LastLoginAt = user.LastLoginAt.Format(time.RFC3339)
	}
	return resp
}

// Domain errors.
var (
	ErrAccountFrozen             = fmt.Errorf("account has been frozen")
	ErrAccountDeleted            = fmt.Errorf("account has been deleted")
	ErrAccountLocked             = fmt.Errorf("account is locked due to too many failed attempts")
	ErrPasswordResetNotAvailable = fmt.Errorf("password reset is not available; please contact customer service")
	ErrOldPasswordRequired       = fmt.Errorf("old password is required")
	ErrOldPasswordMismatch       = fmt.Errorf("old password is incorrect")
)
