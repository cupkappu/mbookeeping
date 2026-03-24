//go:build e2e
// +build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

// E2ETestSuite is the base test suite for E2E tests
type E2ETestSuite struct {
	suite.Suite
	client  *E2EClient
	cleanup func()
}

// SetupSuite runs before all tests
func (s *E2ETestSuite) SetupSuite() {
	// Setup is done in individual test setup functions
}

// TearDownSuite runs after all tests
func (s *E2ETestSuite) TearDownSuite() {
	if s.cleanup != nil {
		s.cleanup()
	}
}

// SetupTest runs before each test
func (s *E2ETestSuite) SetupTest() {
	// Each test creates its own client and cleanup
}

// TearDownTest runs after each test
func (s *E2ETestSuite) TearDownTest() {
	if s.cleanup != nil {
		s.cleanup()
		s.cleanup = nil
	}
}

// RunTests runs the test suite
func TestE2E(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}
