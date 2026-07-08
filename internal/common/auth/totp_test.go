package auth

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTOTPService_GenerateAndVerify(t *testing.T) {
	svc := NewTOTPService("TravelBooking")

	secret, err := svc.GenerateSecret()
	require.NoError(t, err)
	assert.NotEmpty(t, secret)
	assert.Len(t, secret, 32) // base32-encoded 20 bytes with no padding

	code, err := totp.GenerateCode(secret, time.Now())
	require.NoError(t, err)
	assert.Len(t, code, 6)

	assert.True(t, svc.VerifyCode(secret, code), "generated code should be valid")
}

func TestTOTPService_VerifyCode_InvalidCode(t *testing.T) {
	svc := NewTOTPService("TravelBooking")

	secret, err := svc.GenerateSecret()
	require.NoError(t, err)

	assert.False(t, svc.VerifyCode(secret, "000000"), "random code should be invalid")
	assert.False(t, svc.VerifyCode(secret, ""), "empty code should be invalid")
	assert.False(t, svc.VerifyCode(secret, "12345"), "short code should be invalid")
	assert.False(t, svc.VerifyCode(secret, "1234567"), "long code should be invalid")
}

func TestTOTPService_GenerateQRCodeURL(t *testing.T) {
	svc := NewTOTPService("TravelBooking")

	secret, err := svc.GenerateSecret()
	require.NoError(t, err)

	url := svc.GenerateQRCodeURL(secret, "admin@example.com")
	assert.Contains(t, url, "otpauth://totp/TravelBooking:admin@example.com")
	assert.Contains(t, url, "secret="+secret)
	assert.Contains(t, url, "issuer=TravelBooking")
	assert.Contains(t, url, "digits=6")
	assert.Contains(t, url, "period=30")
}
