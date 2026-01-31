package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
	password := "test-password-123"
	cost := 10

	hash, err := HashPassword(password, cost)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)
}

func TestCheckPassword_Valid(t *testing.T) {
	password := "test-password-123"
	cost := 10

	hash, err := HashPassword(password, cost)
	require.NoError(t, err)

	err = CheckPassword(password, hash)
	assert.NoError(t, err)
}

func TestCheckPassword_Invalid(t *testing.T) {
	password := "test-password-123"
	wrongPassword := "wrong-password"
	cost := 10

	hash, err := HashPassword(password, cost)
	require.NoError(t, err)

	err = CheckPassword(wrongPassword, hash)
	assert.Error(t, err)
}

func TestHashPassword_DifferentHashes(t *testing.T) {
	password := "test-password-123"
	cost := 10

	hash1, err := HashPassword(password, cost)
	require.NoError(t, err)

	hash2, err := HashPassword(password, cost)
	require.NoError(t, err)

	// Same password should produce different hashes due to salt
	assert.NotEqual(t, hash1, hash2)

	// But both should validate correctly
	assert.NoError(t, CheckPassword(password, hash1))
	assert.NoError(t, CheckPassword(password, hash2))
}
