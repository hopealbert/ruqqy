// Package main — PostgreSQL Store implementation for the commerce service.
//
// pgStore is the pgx-backed implementation of Store, following the
// catalogue/learning services' pgStore pattern (same db interface,
// withTx, isUniqueViolation, scan helpers, pgtype for nullable
// columns).
//
// Money: subtotal/discount_amount/total are NUMERIC(10,2). SELECTs
// read them as ::text and parse with strconv.ParseFloat; writes pass
// a 2-decimal string so the stored value is exact (same convention
// as the catalogue service). The discount value column is DOUBLE
// PRECISION and scans straight into float64.
//
// Idempotency and redemption counts are enforced by the database,
// not by read-then-write: CreateOrder runs the order insert and the
// redeemed_count increment in one transaction, and the increment is
// guarded (redeemed_count < max_redemptions) so concurrent
// checkouts cannot redeem a code past its limit.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hopealbert/ruqqy/shared/tracking"
)

// NewPool opens a pgx connection pool for databaseURL and verifies the
// database is reachable.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// pgStore is the PostgreSQL implementation of Store.
type pgStore struct {
	pool *pgxpool.Pool
}

// NewPGStore returns a Store backed by pool.
func NewPGStore(pool *pgxpool.Pool) Store {
	return &pgStore{pool: pool}
}

// db is the subset of pgxpool.Pool / pgx.Tx used by the helpers below, so
// the same code runs against the pool or inside a transaction.
type db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// withTx runs fn inside a transaction, rolling back on error.
func (s *pgStore) withTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// insertOutbox writes one outbox row. event_id is a fresh UUIDv4;
// payload is marshalled to JSONB. Callers pass the transaction so
// the event and its state change commit (or roll back) together
// (plan §5). Same helper shape as the identity service.
//
// insertOutboxWithEventID is the same write with a caller-chosen
// event_id. It is for events Meta must dedupe against a browser
// event: the event_id MUST be the deterministic
// tracking.EventID(domainType, aggregateID) (UUIDv5), so the server
// event and the browser event for the same conversion carry the
// SAME event_id. Use plain insertOutbox (random ID) for every other
// event.
func insertOutbox(ctx context.Context, q db, aggregate, aggregateID, typ string, payload map[string]any) error {
	return insertOutboxWithEventID(ctx, q, uuid.NewString(), aggregate, aggregateID, typ, payload)
}

func insertOutboxWithEventID(ctx context.Context, q db, eventID, aggregate, aggregateID, typ string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx,
		`INSERT INTO outbox (event_id, aggregate, aggregate_id, type, payload)
		 VALUES ($1, $2, $3, $4, $5)`,
		eventID, aggregate, aggregateID, typ, payloadJSON)
	return err
}

// nullableUUID converts an optional UUID pointer to a pgtype.UUID
// (NULL when the pointer is nil) for INSERT/UPDATE parameters.
func nullableUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

// uuidPtr converts a scanned pgtype.UUID back to a *uuid.UUID
// (nil when the column was NULL).
func uuidPtr(v pgtype.UUID) *uuid.UUID {
	if !v.Valid {
		return nil
	}
	u := uuid.UUID(v.Bytes)
	return &u
}

// nullableText converts an optional string pointer to a pgtype.Text
// (NULL when the pointer is nil).
func nullableText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *s, Valid: true}
}

// textPtr converts a scanned pgtype.Text back to a *string
// (nil when the column was NULL).
func textPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

// moneyStringToFloat parses a NUMERIC read as ::text.
func moneyStringToFloat(v string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(v), 64)
}

// moneyToDB formats a money value for a NUMERIC(10,2) parameter
// (exact, 2-decimal string — never a binary float literal).
func moneyToDB(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// --- scan helpers ---

const orderColumns = "id, user_id, programme_id, subtotal::text, discount_code_id, discount_amount::text, total::text, currency, status, idempotency_key, created_at"

func scanOrder(row pgx.Row) (*Order, error) {
	var o Order
	var subtotal, discountAmount, total string
	var codeID pgtype.UUID
	var idemKey pgtype.Text
	err := row.Scan(&o.ID, &o.UserID, &o.ProgrammeID, &subtotal, &codeID, &discountAmount, &total, &o.Currency, &o.Status, &idemKey, &o.CreatedAt)
	if err != nil {
		return nil, err
	}
	if o.Subtotal, err = moneyStringToFloat(subtotal); err != nil {
		return nil, err
	}
	if o.DiscountAmount, err = moneyStringToFloat(discountAmount); err != nil {
		return nil, err
	}
	if o.Total, err = moneyStringToFloat(total); err != nil {
		return nil, err
	}
	o.DiscountCodeID = uuidPtr(codeID)
	o.IdempotencyKey = textPtr(idemKey)
	return &o, nil
}

const discountColumns = "id, code, type, value, programme_id, active, expires_at, max_redemptions, redeemed_count, created_at"

func scanDiscount(row pgx.Row) (*DiscountCode, error) {
	var d DiscountCode
	var programmeID pgtype.UUID
	var expiresAt pgtype.Timestamptz
	var maxRedemptions pgtype.Int4
	err := row.Scan(&d.ID, &d.Code, &d.Type, &d.Value, &programmeID, &d.Active, &expiresAt, &maxRedemptions, &d.RedeemedCount, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	d.ProgrammeID = uuidPtr(programmeID)
	if expiresAt.Valid {
		t := expiresAt.Time
		d.ExpiresAt = &t
	}
	if maxRedemptions.Valid {
		n := int(maxRedemptions.Int32)
		d.MaxRedemptions = &n
	}
	return &d, nil
}

// decodePageCursor decodes a list cursor into its resume key
// (created_at, id). A malformed cursor — or an id that is not a
// UUID — means "first page": ok=false and callers omit the WHERE
// clause (same convention as the other services).
func decodePageCursor(cursor string) (time.Time, uuid.UUID, bool) {
	if cursor == "" {
		return time.Time{}, uuid.Nil, false
	}
	t, idStr, err := DecodeCursor(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	return t, id, true
}

// --- settings ---

func (s *pgStore) GetCurrency(ctx context.Context) (string, error) {
	var value string
	err := s.pool.QueryRow(ctx, `SELECT value FROM pricing_settings WHERE key = 'currency'`).Scan(&value)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return value, nil
}

// --- discounts ---

func (s *pgStore) ListActiveDiscounts(ctx context.Context, programmeID uuid.UUID) ([]*DiscountCode, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+discountColumns+` FROM discount_codes
		  WHERE active = TRUE
		    AND (programme_id IS NULL OR programme_id = $1)
		    AND (expires_at IS NULL OR expires_at > now())
		    AND (max_redemptions IS NULL OR redeemed_count < max_redemptions)
		  ORDER BY created_at DESC, id DESC`,
		programmeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*DiscountCode, 0)
	for rows.Next() {
		d, err := scanDiscount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *pgStore) GetDiscountByCode(ctx context.Context, code string) (*DiscountCode, error) {
	d, err := scanDiscount(s.pool.QueryRow(ctx,
		`SELECT `+discountColumns+` FROM discount_codes WHERE code = $1`, code))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) GetDiscountByID(ctx context.Context, id uuid.UUID) (*DiscountCode, error) {
	d, err := scanDiscount(s.pool.QueryRow(ctx,
		`SELECT `+discountColumns+` FROM discount_codes WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

// listDiscountsPage runs the cursor-paginated discount list. Rows
// order by (created_at DESC, id DESC); limit+1 rows are fetched so
// the extra row proves a further page exists.
func (s *pgStore) listDiscountsPage(ctx context.Context, cursor string, limit int) ([]*DiscountCode, string, error) {
	ct, cid, hasCursor := decodePageCursor(cursor)
	sql := `SELECT ` + discountColumns + ` FROM discount_codes WHERE TRUE`
	var args []any
	if hasCursor {
		sql += ` AND (created_at, id) < ($1, $2)`
		args = append(args, ct, cid)
	}
	sql += ` ORDER BY created_at DESC, id DESC LIMIT ` + strconv.Itoa(limit+1)
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := make([]*DiscountCode, 0)
	for rows.Next() {
		d, err := scanDiscount(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(out) > limit {
		last := out[limit-1]
		out = out[:limit]
		nextCursor = EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return out, nextCursor, nil
}

func (s *pgStore) ListDiscounts(ctx context.Context, cursor string, limit int) ([]*DiscountCode, string, error) {
	return s.listDiscountsPage(ctx, cursor, limit)
}

func (s *pgStore) CreateDiscount(ctx context.Context, in DiscountCreateRequest) (*DiscountCode, error) {
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	var maxRedemptions pgtype.Int4
	if in.MaxRedemptions != nil {
		maxRedemptions = pgtype.Int4{Int32: int32(*in.MaxRedemptions), Valid: true}
	}
	var expiresAt pgtype.Timestamptz
	if in.ExpiresAt != nil {
		expiresAt = pgtype.Timestamptz{Time: *in.ExpiresAt, Valid: true}
	}
	d, err := scanDiscount(s.pool.QueryRow(ctx,
		`INSERT INTO discount_codes (code, type, value, programme_id, active, expires_at, max_redemptions)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING `+discountColumns,
		in.Code, in.Type, in.Value, nullableUUID(in.ProgrammeID), active, expiresAt, maxRedemptions))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) UpdateDiscount(ctx context.Context, id uuid.UUID, in DiscountUpdateRequest) (*DiscountCode, error) {
	// Dynamic UPDATE over the non-nil fields. Positional parameters
	// are numbered as they are appended.
	sets := []string{}
	args := []any{}
	add := func(clause string, v any) {
		args = append(args, v)
		sets = append(sets, clause+"$"+strconv.Itoa(len(args)))
	}
	if in.Code != nil {
		add("code = ", *in.Code)
	}
	if in.Type != nil {
		add("type = ", *in.Type)
	}
	if in.Value != nil {
		add("value = ", *in.Value)
	}
	if in.ProgrammeID != nil {
		add("programme_id = ", nullableUUID(in.ProgrammeID))
	}
	if in.Active != nil {
		add("active = ", *in.Active)
	}
	if in.ExpiresAt != nil {
		add("expires_at = ", pgtype.Timestamptz{Time: *in.ExpiresAt, Valid: true})
	}
	if in.MaxRedemptions != nil {
		add("max_redemptions = ", pgtype.Int4{Int32: int32(*in.MaxRedemptions), Valid: true})
	}
	if len(sets) == 0 {
		// Nothing to change: return the current row (or ErrNotFound).
		return s.GetDiscountByID(ctx, id)
	}
	args = append(args, id)
	sql := `UPDATE discount_codes SET ` + strings.Join(sets, ", ") +
		` WHERE id = $` + strconv.Itoa(len(args)) +
		` RETURNING ` + discountColumns
	d, err := scanDiscount(s.pool.QueryRow(ctx, sql, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return d, nil
}

func (s *pgStore) DeactivateDiscount(ctx context.Context, id uuid.UUID) (*DiscountCode, error) {
	d, err := scanDiscount(s.pool.QueryRow(ctx,
		`UPDATE discount_codes SET active = FALSE WHERE id = $1 RETURNING `+discountColumns, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return d, nil
}

// --- orders ---

func (s *pgStore) CreateOrder(ctx context.Context, in CreateOrderInput) (*Order, error) {
	var created *Order
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		o, err := scanOrder(tx.QueryRow(ctx,
			`INSERT INTO orders (user_id, programme_id, subtotal, discount_code_id, discount_amount, total, currency, status, idempotency_key)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'COMPLETED', $8)
			 RETURNING `+orderColumns,
			in.UserID, in.ProgrammeID, moneyToDB(in.Subtotal), nullableUUID(in.DiscountCodeID),
			moneyToDB(in.DiscountAmount), moneyToDB(in.Total), in.Currency, nullableText(in.IdempotencyKey)))
		if err != nil {
			if isUniqueViolation(err) {
				return ErrConflict
			}
			return err
		}
		created = o
		if in.DiscountCodeID != nil {
			// Guarded increment: a concurrent checkout that already
			// redeemed the last use makes this update touch zero
			// rows, and the whole transaction fails with
			// ErrDiscountExhausted instead of overshooting the limit.
			tag, err := tx.Exec(ctx,
				`UPDATE discount_codes SET redeemed_count = redeemed_count + 1
				  WHERE id = $1 AND (max_redemptions IS NULL OR redeemed_count < max_redemptions)`,
				*in.DiscountCodeID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrDiscountExhausted
			}
		}
		// order.completed, in the same transaction as the order:
		// CreateOrder is called exactly once per order (the handler
		// returns the existing order on an idempotent replay), so
		// exactly one event is written per order. The event_id is
		// the DETERMINISTIC tracking.EventID for this order (UUIDv5)
		// — the same event_id the browser fires for the same
		// purchase, so Meta deduplicates the pair. The payload
		// carries the email (em) and the browser tracking context
		// (fbp/fbc/fbclid/IP/UA) when the BFF forwarded them.
		payload := map[string]any{
			"order_id":     o.ID.String(),
			"user_id":      o.UserID.String(),
			"programme_id": o.ProgrammeID.String(),
			"total":        o.Total,
			"currency":     o.Currency,
		}
		if in.Email != "" {
			payload["email"] = in.Email
		}
		if !in.Tracking.IsZero() {
			payload["tracking"] = in.Tracking
		}
		return insertOutboxWithEventID(ctx, tx, tracking.EventID("order.completed", o.ID.String()), "order", o.ID.String(), "order.completed", payload)
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *pgStore) GetOrderByIdempotencyKey(ctx context.Context, userID uuid.UUID, key string) (*Order, error) {
	o, err := scanOrder(s.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders WHERE user_id = $1 AND idempotency_key = $2`,
		userID, key))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return o, nil
}

func (s *pgStore) GetCompletedOrder(ctx context.Context, userID, programmeID uuid.UUID) (*Order, error) {
	o, err := scanOrder(s.pool.QueryRow(ctx,
		`SELECT `+orderColumns+` FROM orders
		  WHERE user_id = $1 AND programme_id = $2 AND status = 'COMPLETED'
		  ORDER BY created_at DESC, id DESC LIMIT 1`,
		userID, programmeID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return o, nil
}

func (s *pgStore) ListOrders(ctx context.Context, cursor string, limit int) ([]*Order, string, error) {
	ct, cid, hasCursor := decodePageCursor(cursor)
	sql := `SELECT ` + orderColumns + ` FROM orders WHERE TRUE`
	var args []any
	if hasCursor {
		sql += ` AND (created_at, id) < ($1, $2)`
		args = append(args, ct, cid)
	}
	sql += ` ORDER BY created_at DESC, id DESC LIMIT ` + strconv.Itoa(limit+1)
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := make([]*Order, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(out) > limit {
		last := out[limit-1]
		out = out[:limit]
		nextCursor = EncodeCursor(last.CreatedAt, last.ID.String())
	}
	return out, nextCursor, nil
}

// --- health ---

func (s *pgStore) Ping(ctx context.Context) error {
	var one int
	return s.pool.QueryRow(ctx, `SELECT 1`).Scan(&one)
}

// Ensure the unused db interface stays referenced for documentation
// purposes: withTx uses pgx.Tx directly, and the pool methods above
// cover the rest. (The interface mirrors the catalogue/learning
// services' shared helper shape.)
var _ db = (*pgxpool.Pool)(nil)
