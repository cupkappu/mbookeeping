package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/mbookeeping/transaction_service/internal/models"
	"github.com/shopspring/decimal"
)

// TransactionRepository handles database operations for transactions
type TransactionRepository struct {
	db          *sql.DB
	tablePrefix string
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB, tablePrefix string) *TransactionRepository {
	return &TransactionRepository{
		db:          db,
		tablePrefix: tablePrefix,
	}
}

// tableName returns the prefixed table name
func (r *TransactionRepository) tableName(name string) string {
	return r.tablePrefix + name
}

// InitSchema creates the required tables
func (r *TransactionRepository) InitSchema(ctx context.Context) error {
	transactionsTable := r.tableName("transactions")
	legsTable := r.tableName("legs")

	// Create transactions table
	transactionsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			user_id UUID NOT NULL,
			type VARCHAR(50) NOT NULL,
			description TEXT,
			status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
			category_id UUID,
			source_account_id TEXT,
			destination_account_id TEXT,
			journal_entry_id TEXT,
			occurred_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMP WITH TIME ZONE,
			metadata JSONB,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, transactionsTable)

	_, err := r.db.ExecContext(ctx, transactionsSQL)
	if err != nil {
		return fmt.Errorf("failed to create transactions table: %w", err)
	}

	// Backward-compatible schema evolution for existing deployments.
	upgradeSQL := fmt.Sprintf(`
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS category_id UUID;
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS source_account_id TEXT;
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS destination_account_id TEXT;
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS journal_entry_id TEXT;
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS occurred_at TIMESTAMP WITH TIME ZONE;
		ALTER TABLE %s ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP WITH TIME ZONE;
		UPDATE %s SET occurred_at = created_at WHERE occurred_at IS NULL;
	`, transactionsTable, transactionsTable, transactionsTable, transactionsTable, transactionsTable, transactionsTable, transactionsTable)

	_, err = r.db.ExecContext(ctx, upgradeSQL)
	if err != nil {
		return fmt.Errorf("failed to upgrade transactions schema: %w", err)
	}

	// Create legs table
	legsSQL := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id UUID PRIMARY KEY,
			transaction_id UUID NOT NULL REFERENCES %s(id),
			from_party_type VARCHAR(50) NOT NULL,
			from_party_user_id UUID,
			from_party_name TEXT,
			to_party_type VARCHAR(50) NOT NULL,
			to_party_user_id UUID,
			to_party_name TEXT,
			amount DECIMAL(20, 8) NOT NULL,
			currency VARCHAR(10) NOT NULL,
			direction VARCHAR(50) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`, legsTable, transactionsTable)

	_, err = r.db.ExecContext(ctx, legsSQL)
	if err != nil {
		return fmt.Errorf("failed to create legs table: %w", err)
	}

	// Create indexes
	indexSQL := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%stransactions_tenant ON %s(tenant_id);
		CREATE INDEX IF NOT EXISTS idx_%stransactions_user ON %s(user_id);
		CREATE INDEX IF NOT EXISTS idx_%slegs_transaction ON %s(transaction_id);
	`, r.tablePrefix, transactionsTable,
		r.tablePrefix, transactionsTable,
		r.tablePrefix, legsTable)

	_, err = r.db.ExecContext(ctx, indexSQL)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// Create creates a new transaction with its legs
func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	transactionsTable := r.tableName("transactions")
	legsTable := r.tableName("legs")

	// Begin transaction
	txn, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer txn.Rollback()

	// Insert transaction
	query := fmt.Sprintf(`
		INSERT INTO %s (
			id, tenant_id, user_id, type, description, status,
			category_id, source_account_id, destination_account_id,
			journal_entry_id, occurred_at, completed_at, metadata, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, transactionsTable)

	occurredAt := tx.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = tx.CreatedAt
	}

	_, err = txn.ExecContext(ctx, query,
		tx.ID, tx.TenantID, tx.UserID, tx.Type, tx.Description, tx.Status,
		tx.CategoryID, tx.SourceAccountID, tx.DestinationAccountID,
		tx.JournalEntryID, occurredAt, tx.CompletedAt, tx.Metadata, tx.CreatedAt, tx.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	// Insert legs
	legQuery := fmt.Sprintf(`
		INSERT INTO %s (id, transaction_id, from_party_type, from_party_user_id, from_party_name,
			to_party_type, to_party_user_id, to_party_name, amount, currency, direction, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`, legsTable)

	for _, leg := range tx.Legs {
		_, err = txn.ExecContext(ctx, legQuery,
			leg.ID, leg.TransactionID,
			leg.FromParty.Type, leg.FromParty.UserID, leg.FromParty.Name,
			leg.ToParty.Type, leg.ToParty.UserID, leg.ToParty.Name,
			leg.Amount, leg.Currency, leg.Direction, leg.Status, leg.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to insert leg: %w", err)
		}
	}

	return txn.Commit()
}

// GetByID retrieves a transaction by ID
func (r *TransactionRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*models.Transaction, error) {
	transactionsTable := r.tableName("transactions")

	query := fmt.Sprintf(`
		SELECT
			id, tenant_id, user_id, type, description, status,
			category_id, source_account_id, destination_account_id,
			journal_entry_id, occurred_at, completed_at, metadata, created_at, updated_at
		FROM %s WHERE id = $1 AND tenant_id = $2
	`, transactionsTable)

	var tx models.Transaction
	var metadata *string
	var categoryID *uuid.UUID
	var sourceAccountID *string
	var destinationAccountID *string
	var journalEntryID *string
	var completedAt *time.Time
	var occurredAt *time.Time
	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&tx.ID, &tx.TenantID, &tx.UserID, &tx.Type, &tx.Description,
		&tx.Status, &categoryID, &sourceAccountID, &destinationAccountID,
		&journalEntryID, &occurredAt, &completedAt, &metadata, &tx.CreatedAt, &tx.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	tx.Metadata = metadata
	tx.CategoryID = categoryID
	tx.SourceAccountID = sourceAccountID
	tx.DestinationAccountID = destinationAccountID
	tx.JournalEntryID = journalEntryID
	tx.CompletedAt = completedAt
	if occurredAt != nil {
		tx.OccurredAt = occurredAt.UTC()
	} else {
		tx.OccurredAt = tx.CreatedAt
	}

	if err := r.loadLegs(ctx, &tx); err != nil {
		return nil, err
	}

	return &tx, nil
}

// List retrieves transactions for a tenant with optional filters
func (r *TransactionRepository) List(ctx context.Context, tenantID uuid.UUID, from, to *time.Time) ([]*models.Transaction, error) {
	transactionsTable := r.tableName("transactions")

	query := fmt.Sprintf(`
		SELECT
			id, tenant_id, user_id, type, description, status,
			category_id, source_account_id, destination_account_id,
			journal_entry_id, occurred_at, completed_at, metadata, created_at, updated_at
		FROM %s
		WHERE tenant_id = $1
		AND (occurred_at >= $2 OR $2 IS NULL)
		AND (occurred_at <= $3 OR $3 IS NULL)
		ORDER BY occurred_at DESC, created_at DESC
	`, transactionsTable)

	rows, err := r.db.QueryContext(ctx, query, tenantID, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		var tx models.Transaction
		var metadata *string
		var categoryID *uuid.UUID
		var sourceAccountID *string
		var destinationAccountID *string
		var journalEntryID *string
		var occurredAt *time.Time
		var completedAt *time.Time
		err := rows.Scan(
			&tx.ID, &tx.TenantID, &tx.UserID, &tx.Type, &tx.Description,
			&tx.Status, &categoryID, &sourceAccountID, &destinationAccountID,
			&journalEntryID, &occurredAt, &completedAt, &metadata, &tx.CreatedAt, &tx.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		tx.Metadata = metadata
		tx.CategoryID = categoryID
		tx.SourceAccountID = sourceAccountID
		tx.DestinationAccountID = destinationAccountID
		tx.JournalEntryID = journalEntryID
		tx.CompletedAt = completedAt
		if occurredAt != nil {
			tx.OccurredAt = occurredAt.UTC()
		} else {
			tx.OccurredAt = tx.CreatedAt
		}
		if err := r.loadLegs(ctx, &tx); err != nil {
			return nil, err
		}
		transactions = append(transactions, &tx)
	}

	return transactions, nil
}

func (r *TransactionRepository) loadLegs(ctx context.Context, tx *models.Transaction) error {
	legsTable := r.tableName("legs")

	legsQuery := fmt.Sprintf(`
		SELECT id, transaction_id, from_party_type, from_party_user_id, from_party_name,
			to_party_type, to_party_user_id, to_party_name, amount, currency, direction, status, created_at
		FROM %s WHERE transaction_id = $1
	`, legsTable)

	rows, err := r.db.QueryContext(ctx, legsQuery, tx.ID)
	if err != nil {
		return fmt.Errorf("failed to get legs: %w", err)
	}
	defer rows.Close()

	tx.Legs = tx.Legs[:0]
	for rows.Next() {
		var leg models.Leg
		err := rows.Scan(
			&leg.ID, &leg.TransactionID,
			&leg.FromParty.Type, &leg.FromParty.UserID, &leg.FromParty.Name,
			&leg.ToParty.Type, &leg.ToParty.UserID, &leg.ToParty.Name,
			&leg.Amount, &leg.Currency, &leg.Direction, &leg.Status, &leg.CreatedAt)
		if err != nil {
			return fmt.Errorf("failed to scan leg: %w", err)
		}
		tx.Legs = append(tx.Legs, &leg)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to iterate legs: %w", err)
	}

	return nil
}

// UpdateStatus updates the status of a transaction
func (r *TransactionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.TransactionStatus) error {
	transactionsTable := r.tableName("transactions")

	query := fmt.Sprintf(`
		UPDATE %s SET status = $1, updated_at = $2 WHERE id = $3
	`, transactionsTable)

	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return nil
}

func (r *TransactionRepository) UpdateMetadata(ctx context.Context, id uuid.UUID, metadata *string) error {
	transactionsTable := r.tableName("transactions")

	query := fmt.Sprintf(`
		UPDATE %s SET metadata = $1, updated_at = $2 WHERE id = $3
	`, transactionsTable)

	_, err := r.db.ExecContext(ctx, query, metadata, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update metadata: %w", err)
	}

	return nil
}

func (r *TransactionRepository) UpdateCompletion(ctx context.Context, id uuid.UUID, completedAt time.Time, journalEntryID *string, metadata *string) error {
	transactionsTable := r.tableName("transactions")

	query := fmt.Sprintf(`
		UPDATE %s
		SET status = $1,
		    completed_at = $2,
		    journal_entry_id = $3,
		    metadata = $4,
		    updated_at = $5
		WHERE id = $6
	`, transactionsTable)

	_, err := r.db.ExecContext(
		ctx,
		query,
		models.TransactionStatusCompleted,
		completedAt.UTC(),
		journalEntryID,
		metadata,
		completedAt.UTC(),
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to update completion: %w", err)
	}

	return nil
}

// GetBalanceByUser calculates the balance for a user (receivable - payable)
func (r *TransactionRepository) GetBalanceByUser(ctx context.Context, tenantID, userID uuid.UUID) (decimal.Decimal, error) {
	legsTable := r.tableName("legs")

	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(CASE WHEN direction = 'RECEIVABLE' THEN amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN direction = 'PAYABLE' THEN amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN direction = 'WAIVE' THEN amount ELSE 0 END), 0) as balance
		FROM %s
		WHERE (from_party_user_id = $1 OR to_party_user_id = $1)
		AND status = 'PENDING'
	`, legsTable)

	var balance decimal.Decimal
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&balance)
	if err != nil {
		return decimal.Zero, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}
