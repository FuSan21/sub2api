package provider

// [fork] Bangla QR provider. Shows the admin's Bangla QR (merchant or personal) stamped with the
// order amount and order number. Bangla QR has no API, so nothing confirms payment
// automatically: the payer submits their transaction ID and an admin confirms the
// order (service/fork_banglaqr.go), which then runs the normal fulfillment path.

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/payment"
)

// BanglaQRConfigQRPayload is the config key holding the static Bangla QR payload (merchant or personal).
const BanglaQRConfigQRPayload = "qrPayload"

type BanglaQR struct {
	instanceID string
	qrPayload  string
}

func NewBanglaQR(instanceID string, config map[string]string) (*BanglaQR, error) {
	qr := strings.TrimSpace(config[BanglaQRConfigQRPayload])
	if qr == "" {
		return nil, fmt.Errorf("bangla qr config missing required key: %s", BanglaQRConfigQRPayload)
	}
	if err := payment.ValidateBanglaQRPayload(qr); err != nil {
		return nil, err
	}
	return &BanglaQR{instanceID: instanceID, qrPayload: qr}, nil
}

func (b *BanglaQR) Name() string        { return "Bangla QR" }
func (b *BanglaQR) ProviderKey() string { return payment.TypeBanglaQR }
func (b *BanglaQR) SupportedTypes() []payment.PaymentType {
	return []payment.PaymentType{payment.TypeBanglaQR}
}

func (b *BanglaQR) CreatePayment(_ context.Context, req payment.CreatePaymentRequest) (*payment.CreatePaymentResponse, error) {
	qr, err := payment.BanglaQRWithAmount(b.qrPayload, req.Amount, req.OrderID)
	if err != nil {
		return nil, err
	}
	return &payment.CreatePaymentResponse{
		QRCode:     qr,
		Currency:   payment.BanglaQRCurrency,
		ResultType: payment.CreatePaymentResultOrderCreated,
	}, nil
}

// QueryOrder always reports pending: only an admin can confirm a Bangla QR payment.
func (b *BanglaQR) QueryOrder(_ context.Context, tradeNo string) (*payment.QueryOrderResponse, error) {
	return &payment.QueryOrderResponse{TradeNo: tradeNo, Status: payment.ProviderStatusPending}, nil
}

// VerifyNotification ignores everything: Bangla QR sends no webhooks.
func (b *BanglaQR) VerifyNotification(context.Context, string, map[string]string) (*payment.PaymentNotification, error) {
	return nil, nil
}

func (b *BanglaQR) Refund(context.Context, payment.RefundRequest) (*payment.RefundResponse, error) {
	return nil, fmt.Errorf("bangla qr has no refund API: refund the payer from your bank or wallet app")
}
