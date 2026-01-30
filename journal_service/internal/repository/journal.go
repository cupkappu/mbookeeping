package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mbookeeping/journal_service/internal/models"
)

type JournalEntryRepository struct {
	repo *ClickHouseRepo
}

func NewJournalEntryRepository(repo *ClickHouseRepo) *JournalEntryRepository {
	return &JournalEntryRepository{repo: repo}
}

// SetTenantID is a no-op for JournalEntryRepository since it uses the ClickHouseRepo's tenant ID
func (r *JournalEntryRepository) SetTenantID(tenantID string) {
	// Tenant ID is managed by ClickHouseRepo
}

func (r *JournalEntryRepository) entriesTable() string {
	return fmt.Sprintf("tenants_%s.journal_entries", r.repo.TenantID())
}

func (r *JournalEntryRepository) linesTable() string {
	return fmt.Sprintf("tenants_%s.journal_lines", r.repo.TenantID())
}

func (r *JournalEntryRepository) CreateEntry(ctx context.Context, entry *models.JournalEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	entry.TenantID = r.repo.TenantID()

	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.entriesTable())

	return r.repo.DB().Exec(ctx, query,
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

func (r *JournalEntryRepository) CreateLine(ctx context.Context, line *models.JournalLine) error {
	if line.ID == "" {
		line.ID = uuid.New().String()
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (id, entry_id, account_id, direction, amount, currency, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, r.linesTable())

	return r.repo.DB().Exec(ctx, query,
		line.ID,
		line.EntryID,
		line.AccountID,
		string(line.Direction),
		line.Amount.String(),
		line.Currency,
		line.CreatedAt,
	)
}

func (r *JournalEntryRepository) GetByID(ctx context.Context, id string) (*models.JournalEntry, error) {
	query := fmt.Sprintf(`
		SELECT id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at
		FROM %s
		WHERE id = ? AND tenant_id = ?
	`, r.entriesTable())

	var entry models.JournalEntry
	var status string

	err := r.repo.DB().QueryRow(ctx, query, id, r.repo.TenantID()).Scan(
		&entry.ID, &entry.TenantID, &entry.Date, &entry.Description,
		&status, &entry.DrTotal, &entry.CrTotal, &entry.CreatedAt, &entry.UpdatedAt,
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

func (r *JournalEntryRepository) List(ctx context.Context, filter JournalEntryFilter) ([]*models.JournalEntry, error) {
	var conditions []string
	conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.repo.TenantID()))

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
		SELECT id, tenant_id, date, description, status, created_at, updated_at
		FROM %s
		%s
		ORDER BY date DESC, created_at DESC
	`, r.entriesTable(), whereClause)

	rows, err := r.repo.DB().Query(ctx, query)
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
			&status, &entry.CreatedAt, &entry.UpdatedAt,
		); err != nil {
			return nil, err
		}
		entry.Status = models.EntryStatus(status)
		entries = append(entries, &entry)
	}

	return entries, rows.Err()
}

type JournalEntryFilter struct {
	From      time.Time
	To        time.Time
	AccountID string
}

func (r *JournalEntryRepository) GetLinesByEntryID(ctx context.Context, entryID string) ([]*models.JournalLine, error) {
	query := fmt.Sprintf(`
		SELECT id, entry_id, account_id, direction, amount, currency, created_at
		FROM %s
		WHERE entry_id = ?
		ORDER BY created_at
	`, r.linesTable())

	rows, err := r.repo.DB().Query(ctx, query, entryID)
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

func (r *JournalEntryRepository) Update(ctx context.Context, entry *models.JournalEntry) error {
	// ClickHouse ReplacingMergeTree doesn't support updating key columns
	// Use INSERT to update the record
	query := fmt.Sprintf(`
		INSERT INTO %s (id, tenant_id, date, description, status, dr_total, cr_total, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.entriesTable())

	return r.repo.DB().Exec(ctx, query,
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
