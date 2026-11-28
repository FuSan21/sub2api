package service

// [fork] Bangla QR payments: the payer submits the transaction ID from their bank or
// wallet app, and an admin confirms (or rejects) the order after checking it. A
// confirmation goes through HandlePaymentNotification, so balance top-ups and
// subscriptions are fulfilled exactly like a provider webhook would.

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var banglaQRTrxIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{4,64}$`)

// BanglaQRClaim is a submitted transaction ID; empty TrxID means none submitted yet.
type BanglaQRClaim struct {
	TrxID       string     `json:"trx_id"`
	Status      string     `json:"status"` // pending | confirmed | rejected
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}

// BanglaQROrder is an order awaiting (or recently given) admin review.
type BanglaQROrder struct {
	OrderID     int64      `json:"order_id"`
	OutTradeNo  string     `json:"out_trade_no"`
	UserID      int64      `json:"user_id"`
	UserEmail   string     `json:"user_email"`
	UserName    string     `json:"user_name"`
	OrderType   string     `json:"order_type"`
	PayAmount   float64    `json:"pay_amount"`
	OrderStatus string     `json:"order_status"`
	CreatedAt   time.Time  `json:"created_at"`
	TrxID       string     `json:"trx_id"`
	ClaimStatus string     `json:"claim_status"` // "" when the payer hasn't submitted a TrxID
	SubmittedAt *time.Time `json:"submitted_at,omitempty"`
}

func (s *PaymentService) banglaQROrder(ctx context.Context, orderID int64) (*dbent.PaymentOrder, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return nil, infraerrors.NotFound("NOT_FOUND", "order not found")
	}
	if o.ProviderKey == nil || *o.ProviderKey != payment.TypeBanglaQR {
		return nil, infraerrors.BadRequest("INVALID_PROVIDER", "not a Bangla QR order")
	}
	return o, nil
}

func (s *PaymentService) banglaQRClaim(ctx context.Context, orderID int64) (*BanglaQRClaim, error) {
	rows, err := s.entClient.QueryContext(ctx,
		`SELECT trx_id, status, submitted_at FROM fork_banglaqr_claims WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return &BanglaQRClaim{}, rows.Err()
	}
	var c BanglaQRClaim
	var at time.Time
	if err := rows.Scan(&c.TrxID, &c.Status, &at); err != nil {
		return nil, err
	}
	c.SubmittedAt = &at
	return &c, nil
}

// GetBanglaQRClaim returns the user's claim for one of their Bangla QR orders.
func (s *PaymentService) GetBanglaQRClaim(ctx context.Context, userID, orderID int64) (*BanglaQRClaim, error) {
	o, err := s.banglaQROrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o.UserID != userID {
		return nil, infraerrors.Forbidden("FORBIDDEN", "no permission for this order")
	}
	return s.banglaQRClaim(ctx, orderID)
}

// SubmitBanglaQRClaim records (or corrects) the payer's transaction ID. Allowed while
// the order is unpaid, including after it expired: payers often finish paying late.
func (s *PaymentService) SubmitBanglaQRClaim(ctx context.Context, userID, orderID int64, trxID string) (*BanglaQRClaim, error) {
	trxID = strings.TrimSpace(trxID)
	if !banglaQRTrxIDPattern.MatchString(trxID) {
		return nil, infraerrors.BadRequest("INVALID_TRX_ID", "transaction ID must be 4-64 letters, digits or dashes")
	}
	o, err := s.banglaQROrder(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o.UserID != userID {
		return nil, infraerrors.Forbidden("FORBIDDEN", "no permission for this order")
	}
	if o.Status != OrderStatusPending && o.Status != OrderStatusExpired {
		return nil, infraerrors.BadRequest("INVALID_STATUS", "this order can no longer take a transaction ID")
	}
	res, err := s.entClient.ExecContext(ctx, `
		INSERT INTO fork_banglaqr_claims (order_id, trx_id, submitted_at) VALUES ($1, $2, NOW())
		ON CONFLICT (order_id) DO UPDATE SET trx_id = EXCLUDED.trx_id, submitted_at = NOW()
		WHERE fork_banglaqr_claims.status = 'pending'
	`, orderID, trxID)
	if err != nil {
		return nil, fmt.Errorf("save bangla qr claim: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, infraerrors.BadRequest("ALREADY_REVIEWED", "this payment was already reviewed")
	}
	s.writeAuditLog(ctx, orderID, "BANGLAQR_TRX_SUBMITTED", fmt.Sprintf("user:%d", userID), map[string]any{"trxId": trxID})
	return s.banglaQRClaim(ctx, orderID)
}

// ListBanglaQROrders lists Bangla QR orders from the last `days` days that are still
// unpaid (pending / expired / cancelled), with their claims; submitted claims first.
func (s *PaymentService) ListBanglaQROrders(ctx context.Context, days int) ([]BanglaQROrder, error) {
	if days <= 0 {
		days = 7
	}
	rows, err := s.entClient.QueryContext(ctx, `
		SELECT o.id, o.out_trade_no, o.user_id, o.user_email, o.user_name, o.order_type, o.pay_amount,
			o.status, o.created_at, COALESCE(c.trx_id, ''), COALESCE(c.status, ''), c.submitted_at
		FROM payment_orders o
		LEFT JOIN fork_banglaqr_claims c ON c.order_id = o.id
		WHERE o.provider_key = $1 AND o.created_at > NOW() - make_interval(days => $2::int)
			AND (o.status IN ($3, $4, $5) OR c.status = 'pending')
		ORDER BY (c.status = 'pending') DESC NULLS LAST, o.created_at DESC
		LIMIT 200
	`, payment.TypeBanglaQR, days, OrderStatusPending, OrderStatusExpired, OrderStatusCancelled)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := make([]BanglaQROrder, 0)
	for rows.Next() {
		var r BanglaQROrder
		var submitted sql.NullTime
		if err := rows.Scan(&r.OrderID, &r.OutTradeNo, &r.UserID, &r.UserEmail, &r.UserName, &r.OrderType,
			&r.PayAmount, &r.OrderStatus, &r.CreatedAt, &r.TrxID, &r.ClaimStatus, &submitted); err != nil {
			return nil, err
		}
		if submitted.Valid {
			r.SubmittedAt = &submitted.Time
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PaymentService) reviewBanglaQRClaim(ctx context.Context, orderID, adminID int64, trxID, status string) error {
	_, err := s.entClient.ExecContext(ctx, `
		INSERT INTO fork_banglaqr_claims (order_id, trx_id, status, reviewed_at, reviewed_by) VALUES ($1, $2, $3, NOW(), $4)
		ON CONFLICT (order_id) DO UPDATE SET trx_id = EXCLUDED.trx_id, status = EXCLUDED.status,
			reviewed_at = NOW(), reviewed_by = EXCLUDED.reviewed_by
	`, orderID, trxID, status, adminID)
	return err
}

// ConfirmBanglaQROrder marks the order paid and fulfills it. trxID overrides the
// payer's submission (e.g. when they never submitted one); one of them is required.
func (s *PaymentService) ConfirmBanglaQROrder(ctx context.Context, adminID, orderID int64, trxID string) error {
	o, err := s.banglaQROrder(ctx, orderID)
	if err != nil {
		return err
	}
	if o.Status != OrderStatusPending && o.Status != OrderStatusExpired && o.Status != OrderStatusCancelled {
		return infraerrors.BadRequest("INVALID_STATUS", "order is not awaiting payment")
	}
	trxID = strings.TrimSpace(trxID)
	if trxID == "" {
		claim, err := s.banglaQRClaim(ctx, orderID)
		if err != nil {
			return err
		}
		trxID = claim.TrxID
	}
	if !banglaQRTrxIDPattern.MatchString(trxID) {
		return infraerrors.BadRequest("INVALID_TRX_ID", "a valid transaction ID is required to confirm")
	}
	// One payment can only pay for one order: refuse a TrxID already confirmed elsewhere.
	rows, err := s.entClient.QueryContext(ctx, `
		SELECT o.out_trade_no FROM fork_banglaqr_claims c JOIN payment_orders o ON o.id = c.order_id
		WHERE c.status = 'confirmed' AND upper(c.trx_id) = upper($1) AND c.order_id <> $2 LIMIT 1
	`, trxID, orderID)
	if err != nil {
		return err
	}
	var usedBy string
	if rows.Next() {
		_ = rows.Scan(&usedBy)
	}
	_ = rows.Close()
	if usedBy != "" {
		return infraerrors.BadRequest("TRX_ID_ALREADY_USED", fmt.Sprintf("transaction ID %s already confirmed order %s", trxID, usedBy))
	}
	s.writeAuditLog(ctx, orderID, "BANGLAQR_CONFIRMED", fmt.Sprintf("admin:%d", adminID), map[string]any{"trxId": trxID})
	if err := s.HandlePaymentNotification(ctx, &payment.PaymentNotification{
		OrderID: o.OutTradeNo,
		TradeNo: trxID,
		Amount:  o.PayAmount,
		Status:  payment.NotificationStatusSuccess,
	}, payment.TypeBanglaQR); err != nil {
		return err
	}
	return s.reviewBanglaQRClaim(ctx, orderID, adminID, trxID, "confirmed")
}

// RejectBanglaQROrder cancels a still-pending order and marks its claim rejected.
func (s *PaymentService) RejectBanglaQROrder(ctx context.Context, adminID, orderID int64) error {
	o, err := s.banglaQROrder(ctx, orderID)
	if err != nil {
		return err
	}
	if o.Status == OrderStatusPending {
		if _, err := s.cancelCore(ctx, o, OrderStatusCancelled, fmt.Sprintf("admin:%d", adminID), "bangla qr payment rejected"); err != nil {
			return err
		}
	} else if o.Status != OrderStatusExpired && o.Status != OrderStatusCancelled {
		return infraerrors.BadRequest("INVALID_STATUS", "order is not awaiting payment")
	}
	claim, err := s.banglaQRClaim(ctx, orderID)
	if err != nil {
		return err
	}
	return s.reviewBanglaQRClaim(ctx, orderID, adminID, claim.TrxID, "rejected")
}
