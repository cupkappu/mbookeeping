package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/config"
	"github.com/mbookeeping/journal_service/internal/models"
)

// TenantAwareAccountRepository wraps an account repository with dynamic tenant switching
type TenantAwareAccountRepository struct {
	db       clickhouse.Conn
	tenantID string
}

// NewTenantAwareAccountRepository creates a new tenant-aware account repository
func NewTenantAwareAccountRepository(db clickhouse.Conn) *TenantAwareAccountRepository {
	return &TenantAwareAccountRepository{
		db:       db,
		tenantID: "default",
	}
}

// SetTenantID sets the current tenant ID for the repository
func (r *TenantAwareAccountRepository) SetTenantID(tenantID string) {
	r.tenantID = tenantID
}

func (r *TenantAwareAccountRepository) tableName() string {
	return fmt.Sprintf("`tenants_%s`.`accounts`", r.tenantID)
}

func (r *TenantAwareAccountRepository) Create(ctx context.Context, acc *models.Account) error {
	if acc.ID == "" {
		acc.ID = uuid.New().String()
	}
	acc.TenantID = r.tenantID
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.tableName())

	return r.db.Exec(ctx, query,
		acc.ID, acc.TenantID, acc.Code, acc.Name,
		string(acc.Type), acc.Currency, acc.Balance, string(acc.Status),
		acc.CreatedAt, acc.UpdatedAt,
	)
}

func (r *TenantAwareAccountRepository) GetByID(ctx context.Context, id string) (*models.Account, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s
		WHERE id = ? AND tenant_id = ?
	`, r.tableName())

	var acc models.Account
	var tType, status string

	err := r.db.QueryRow(ctx, query, id, r.tenantID).Scan(
		&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
		&tType, &acc.Currency, &acc.Balance, &status,
		&acc.CreatedAt, &acc.UpdatedAt,
	)
	if err != nil {
		// Check if it's a "no rows" error
		if err.Error() == "sql: no rows in result set" || strings.Contains(err.Error(), "no rows") {
			return nil, nil
		}
		return nil, err
	}

	acc.Type = models.AccountType(tType)
	acc.Status = models.AccountStatus(status)
	return &acc, nil
}

func (r *TenantAwareAccountRepository) Update(ctx context.Context, acc *models.Account) error {
	// ClickHouse ReplacingMergeTree doesn't support updating key columns
	// Use INSERT to update the record
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.tableName())

	return r.db.Exec(ctx, query,
		acc.ID, acc.TenantID, acc.Code, acc.Name,
		string(acc.Type), acc.Currency, acc.Balance.String(), string(acc.Status),
		acc.CreatedAt, acc.UpdatedAt,
	)
}

func (r *TenantAwareAccountRepository) List(ctx context.Context, filter AccountFilter) ([]*models.Account, error) {
	var conditions []string
	conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.tenantID))

	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = '%s'", filter.Type))
	}
	if filter.Currency != "" {
		conditions = append(conditions, fmt.Sprintf("currency = '%s'", filter.Currency))
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = '%s'", filter.Status))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, code, name, type, currency, balance, status, created_at, updated_at
		FROM %s
		%s
		ORDER BY code
	`, r.tableName(), whereClause)

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.Account
	for rows.Next() {
		var acc models.Account
		var tType, status string
		if err := rows.Scan(
			&acc.ID, &acc.TenantID, &acc.Code, &acc.Name,
			&tType, &acc.Currency, &acc.Balance, &status,
			&acc.CreatedAt, &acc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		acc.Type = models.AccountType(tType)
		acc.Status = models.AccountStatus(status)
		accounts = append(accounts, &acc)
	}

	return accounts, rows.Err()
}

// TenantAwareJournalEntryRepository wraps a journal entry repository with dynamic tenant switching
type TenantAwareJournalEntryRepository struct {
	db       clickhouse.Conn
	tenantID string
}

// NewTenantAwareJournalEntryRepository creates a new tenant-aware journal entry repository
func NewTenantAwareJournalEntryRepository(db clickhouse.Conn) *TenantAwareJournalEntryRepository {
	return &TenantAwareJournalEntryRepository{
		db:       db,
		tenantID: "default",
	}
}

// SetTenantID sets the current tenant ID for the repository
func (r *TenantAwareJournalEntryRepository) SetTenantID(tenantID string) {
	r.tenantID = tenantID
}

func (r *TenantAwareJournalEntryRepository) entriesTable() string {
	return fmt.Sprintf("`tenants_%s`.`journal_entries`", r.tenantID)
}

func (r *TenantAwareJournalEntryRepository) linesTable() string {
	return fmt.Sprintf("`tenants_%s`.`journal_lines`", r.tenantID)
}

func (r *TenantAwareJournalEntryRepository) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	entry.TenantID = r.tenantID
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.entriesTable())

	return r.db.Exec(ctx, query,
		entry.ID, entry.TenantID, entry.Date, entry.Description,
		string(entry.Status), entry.DrTotal.String(), entry.CrTotal.String(),
		entry.CreatedAt, entry.UpdatedAt,
	)
}

func (r *TenantAwareJournalEntryRepository) CreateLine(ctx context.Context, line *models.JournalLine) error {
	if line.ID == "" {
		line.ID = uuid.New().String()
	}
	query := fmt.Sprintf(`
		INSERT INTO %s (id, entry_id, account_id, direction, amount, currency, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, r.linesTable())

	return r.db.Exec(ctx, query,
		line.ID, line.EntryID, line.AccountID,
		string(line.Direction), line.Amount.String(), line.Currency,
		line.CreatedAt,
	)
}

func (r *TenantAwareJournalEntryRepository) GetByID(ctx context.Context, id string) (*models.JournalEntry, error) {
	// Use FINAL to get the latest version for ReplacingMergeTree tables
	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at
		FROM %s
		FINAL
		WHERE id = ? AND tenant_id = ?
	`, r.entriesTable())

	var entry models.JournalEntry
	var status string

	err := r.db.QueryRow(ctx, query, id, r.tenantID).Scan(
		&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
		&status, &entry.DrTotal, &entry.CrTotal,
		&entry.CreatedAt, &entry.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	entry.Status = models.EntryStatus(status)

	// Fetch lines
	lines, err := r.GetLinesByEntryID(ctx, id)
	if err != nil {
		return nil, err
	}
	entry.Lines = lines

	return &entry, nil
}

// FinalizeEntry forces GetLatest to return the latest version
func (r *TenantAwareJournalEntryRepository) FinalizeEntry(ctx context.Context, id string) (*models.JournalEntry, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at
		FROM %s
		FINAL
		WHERE id = ? AND tenant_id = ?
	`, r.entriesTable())

	var entry models.JournalEntry
	var status string

	err := r.db.QueryRow(ctx, query, id, r.tenantID).Scan(
		&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
		&status, &entry.DrTotal, &entry.CrTotal,
		&entry.CreatedAt, &entry.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	entry.Status = models.EntryStatus(status)

	// Fetch lines
	lines, err := r.GetLinesByEntryID(ctx, id)
	if err != nil {
		return nil, err
	}
	entry.Lines = lines

	return &entry, nil
}

func (r *TenantAwareJournalEntryRepository) GetLinesByEntryID(ctx context.Context, entryID string) ([]*models.JournalLine, error) {
	query := fmt.Sprintf(`
		SELECT id, entry_id, account_id, direction, amount, currency, created_at
		FROM %s
		WHERE entry_id = ?
		ORDER BY created_at
	`, r.linesTable())

	rows, err := r.db.Query(ctx, query, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []*models.JournalLine
	for rows.Next() {
		var line models.JournalLine
		var direction string
		if err := rows.Scan(
			&line.ID, &line.EntryID, &line.AccountID,
			&direction, &line.Amount, &line.Currency, &line.CreatedAt,
		); err != nil {
			return nil, err
		}
		line.Direction = models.LineDirection(direction)
		lines = append(lines, &line)
	}

	return lines, rows.Err()
}

func (r *TenantAwareJournalEntryRepository) GetLinesByAccountID(ctx context.Context, accountID string) ([]*models.JournalLine, error) {
	query := fmt.Sprintf(`
		SELECT id, entry_id, account_id, direction, amount, currency, created_at
		FROM %s
		WHERE account_id = ?
		ORDER BY created_at
	`, r.linesTable())

	rows, err := r.db.Query(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lines []*models.JournalLine
	for rows.Next() {
		var line models.JournalLine
		var direction string
		if err := rows.Scan(
			&line.ID, &line.EntryID, &line.AccountID,
			&direction, &line.Amount, &line.Currency, &line.CreatedAt,
		); err != nil {
			return nil, err
		}
		line.Direction = models.LineDirection(direction)
		lines = append(lines, &line)
	}

	return lines, rows.Err()
}

func (r *TenantAwareJournalEntryRepository) Update(ctx context.Context, entry *models.JournalEntry) error {
	// ClickHouse ReplacingMergeTree doesn't support updating key columns
	// Use INSERT to update the record
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.entriesTable())

	return r.db.Exec(ctx, query,
		entry.ID,
		entry.TenantID,
		entry.Date,
		entry.Description,
		string(entry.Status),
		entry.DrTotal.String(),
		entry.CrTotal.String(),
		entry.CreatedAt,
		entry.UpdatedAt,
	)
}

func (r *TenantAwareJournalEntryRepository) List(ctx context.Context, filter JournalEntryFilter) ([]*models.JournalEntry, error) {
	var conditions []string
	conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.tenantID))

	if !filter.From.IsZero() {
		conditions = append(conditions, fmt.Sprintf("date >= '%s'", filter.From.Format(time.RFC3339)))
	}
	if !filter.To.IsZero() {
		conditions = append(conditions, fmt.Sprintf("date <= '%s'", filter.To.Format(time.RFC3339)))
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at
		FROM %s
		%s
		ORDER BY date DESC, created_at DESC
	`, r.entriesTable(), whereClause)

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*models.JournalEntry
	for rows.Next() {
		var entry models.JournalEntry
		var status string
		if err := rows.Scan(
			&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
			&status, &entry.DrTotal, &entry.CrTotal,
			&entry.CreatedAt, &entry.UpdatedAt,
		); err != nil {
			return nil, err
		}
		entry.Status = models.EntryStatus(status)
		entries = append(entries, &entry)
	}

	return entries, rows.Err()
}

// NewClickHouseDB creates a new ClickHouse database connection
func NewClickHouseDB(cfg *config.ClickHouseConfig) (clickhouse.Conn, error) {
	return clickhouse.Open(&clickhouse.Options{
		Addr: []string{fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout: cfg.DialTimeout,
		Settings: clickhouse.Settings{
			"mutations_sync": 2, // Wait for mutations to complete (max threads)
		},
	})
}
