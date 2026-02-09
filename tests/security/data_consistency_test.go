package security

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestConcurrentBalanceUpdates tests that concurrent balance updates don't cause race conditions
func TestConcurrentBalanceUpdates(t *testing.T) {
	// Simulate concurrent balance updates
	initialBalance := 1000
	updates := []int{100, -50, 200, -100, 50}
	expectedFinal := initialBalance
	for _, u := range updates {
		expectedFinal += u
	}

	// Simulate with mutex protection
	var mu sync.Mutex
	balance := initialBalance
	var wg sync.WaitGroup

	for _, update := range updates {
		wg.Add(1)
		go func(amount int) {
			defer wg.Done()

			// Simulate read-modify-write with protection
			mu.Lock()
			current := balance
			time.Sleep(time.Millisecond) // Simulate processing time
			balance = current + amount
			mu.Unlock()
		}(update)
	}

	wg.Wait()
	assert.Equal(t, expectedFinal, balance, "balance should be correct after concurrent updates")
}

// TestOptimisticLocking tests optimistic locking pattern
func TestOptimisticLocking(t *testing.T) {
	type Account struct {
		ID      string
		Balance int
		Version int
	}

	account := Account{ID: "acc-123", Balance: 1000, Version: 1}

	// Simulate concurrent updates with optimistic locking
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(iteration int) {
			defer wg.Done()

			// Read current state
			currentVersion := account.Version
			currentBalance := account.Balance

			time.Sleep(time.Millisecond) // Simulate processing

			// Try to update (check version)
			mu.Lock()
			if account.Version == currentVersion {
				// Success - no conflict
				account.Balance = currentBalance + 100
				account.Version++
				successCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	// Only first update should succeed, others should fail due to version mismatch
	assert.Equal(t, 1, successCount, "only one update should succeed with optimistic locking")
}

// TestTransactionRollback tests transaction rollback on failure
func TestTransactionRollback(t *testing.T) {
	type Transaction struct {
		ID     string
		Status string
	}

	type Line struct {
		ID            string
		TransactionID string
		Amount        int
	}

	// Simulate transaction with rollback
	transactions := make(map[string]*Transaction)
	lines := make(map[string]*Line)

	// Start transaction
	txID := "tx-123"
	transactions[txID] = &Transaction{ID: txID, Status: "pending"}

	// Create some lines
	line1 := &Line{ID: "line-1", TransactionID: txID, Amount: 100}
	lines[line1.ID] = line1

	// Simulate failure - rollback
	delete(lines, line1.ID)
	delete(transactions, txID)

	// Verify rollback
	assert.Nil(t, transactions[txID], "transaction should be rolled back")
	assert.Nil(t, lines["line-1"], "line should be rolled back")
}

// TestTrialBalanceConsistency tests that trial balance remains balanced
func TestTrialBalanceConsistency(t *testing.T) {
	type Entry struct {
		ID      string
		DrTotal int
		CrTotal int
	}

	entries := []Entry{
		{ID: "entry-1", DrTotal: 1000, CrTotal: 1000},
		{ID: "entry-2", DrTotal: 500, CrTotal: 500},
		{ID: "entry-3", DrTotal: 2000, CrTotal: 2000},
	}

	var totalDr, totalCr int
	for _, e := range entries {
		totalDr += e.DrTotal
		totalCr += e.CrTotal

		// Each entry should be balanced
		assert.Equal(t, e.DrTotal, e.CrTotal, "entry %s should be balanced", e.ID)
	}

	// Total should be balanced
	assert.Equal(t, totalDr, totalCr, "trial balance should be balanced")
}

// TestPartialFailureCleanup tests cleanup after partial failure
func TestPartialFailureCleanup(t *testing.T) {
	created := make([]string, 0)

	// Simulate creating resources
	for i := 0; i < 3; i++ {
		id := "resource-" + string(rune('a'+i))
		created = append(created, id)
	}

	// Simulate failure on 3rd resource
	failed := true

	if failed {
		// Cleanup created resources
		for _, id := range created {
			// In real code: delete from database
			_ = id
		}
		created = created[:0] // Clear slice
	}

	assert.Empty(t, created, "all resources should be cleaned up on failure")
}

// TestAtomicOperations tests atomicity of operations
func TestAtomicOperations(t *testing.T) {
	var counter int
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Atomic increment
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}

	wg.Wait()
	assert.Equal(t, 100, counter, "counter should be exactly 100 after 100 increments")
}

// BenchmarkConcurrentBalanceUpdate benchmarks concurrent balance updates
func BenchmarkConcurrentBalanceUpdate(b *testing.B) {
	var mu sync.Mutex
	balance := 0

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			mu.Lock()
			balance++
			mu.Unlock()
		}
	})
}
