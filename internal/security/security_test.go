package security_test

import (
	"testing"

	"github.com/CABGenOrg/cabgen_backend/internal/security"
	"github.com/stretchr/testify/assert"
)

func TestHash(t *testing.T) {
	hasher := security.NewPasswordHasher()

	t.Run("Success", func(t *testing.T) {
		result, err := hasher.Hash("password")

		assert.NotEmpty(t, result)
		assert.Len(t, result, 60)
		assert.NoError(t, err)
	})

	t.Run("Error", func(t *testing.T) {
		_, err := hasher.Hash("passwordpasswordpasswordpasswordpasswordpasswordpasswordpasswordpasswordpassword")

		assert.Error(t, err)
	})
}

func TestCheckPassword(t *testing.T) {
	hasher := security.NewPasswordHasher()

	t.Run("Success", func(t *testing.T) {
		hashPassword := "$2a$10$uweyzIqC8Zu3jJsaH82iMOivIRFgFqCKjL.3SsGcR6ykTq2nsHUAW"
		password := "password"

		err := hasher.CheckPassword(hashPassword, password)

		assert.NoError(t, err, "expected passwords to be equal")
	})

	t.Run("Error", func(t *testing.T) {
		hashPassword := "$2a$10$uweyzIqC8Zu3jJsaH82iMOivIRFgFqCKjL.3SsGcR6ykTq2nsHUA"
		password := "password"

		err := hasher.CheckPassword(hashPassword, password)

		assert.Error(t, err, "expected passwords to be different")
	})
}

func TestGenerateSecureToken(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		token1, err1 := security.GenerateSecureToken()
		token2, err2 := security.GenerateSecureToken()

		assert.NoError(t, err1)
		assert.NoError(t, err2)
		assert.Len(t, token1, 64)
		assert.Len(t, token2, 64)
		assert.NotEqual(t, token1, token2)
	})
}

func TestHashToken(t *testing.T) {
	t.Run("Deterministic SHA-256 hex", func(t *testing.T) {
		h1 := security.HashToken("sample-token")
		h2 := security.HashToken("sample-token")
		h3 := security.HashToken("other-token")

		assert.Len(t, h1, 64)
		assert.Equal(t, h1, h2)
		assert.NotEqual(t, h1, h3)
	})
}
