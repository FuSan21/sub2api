package admin

// [fork] Bangla QR: admins review submitted transaction IDs and confirm or reject orders.

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func banglaQRAdminID(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Unauthorized")
		return 0, false
	}
	return subject.UserID, true
}

// ListBanglaQROrders GET /api/v1/admin/payment/banglaqr/orders?days=7
func (h *PaymentHandler) ListBanglaQROrders(c *gin.Context) {
	days, _ := strconv.Atoi(c.Query("days"))
	orders, err := h.paymentService.ListBanglaQROrders(c.Request.Context(), days)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, orders)
}

// ConfirmBanglaQROrder POST /api/v1/admin/payment/banglaqr/orders/:id/confirm {"trx_id": optional}
func (h *PaymentHandler) ConfirmBanglaQROrder(c *gin.Context) {
	adminID, ok := banglaQRAdminID(c)
	if !ok {
		return
	}
	orderID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	var req struct {
		TrxID string `json:"trx_id"`
	}
	_ = c.ShouldBindJSON(&req) // body is optional
	if err := h.paymentService.ConfirmBanglaQROrder(c.Request.Context(), adminID, orderID, req.TrxID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "confirmed"})
}

// RejectBanglaQROrder POST /api/v1/admin/payment/banglaqr/orders/:id/reject
func (h *PaymentHandler) RejectBanglaQROrder(c *gin.Context) {
	adminID, ok := banglaQRAdminID(c)
	if !ok {
		return
	}
	orderID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}
	if err := h.paymentService.RejectBanglaQROrder(c.Request.Context(), adminID, orderID); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "rejected"})
}
