package handler

// [fork] Bangla QR: the payer submits the transaction ID of their payment.

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

func (h *PaymentHandler) banglaQROrderID(c *gin.Context) (int64, int64, bool) {
	subject, ok := requireAuth(c)
	if !ok {
		return 0, 0, false
	}
	orderID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid order ID")
		return 0, 0, false
	}
	return subject.UserID, orderID, true
}

// GetBanglaQRClaim GET /api/v1/payment/orders/:id/banglaqr
func (h *PaymentHandler) GetBanglaQRClaim(c *gin.Context) {
	userID, orderID, ok := h.banglaQROrderID(c)
	if !ok {
		return
	}
	claim, err := h.paymentService.GetBanglaQRClaim(c.Request.Context(), userID, orderID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, claim)
}

// SubmitBanglaQRClaim POST /api/v1/payment/orders/:id/banglaqr {"trx_id": "..."}
func (h *PaymentHandler) SubmitBanglaQRClaim(c *gin.Context) {
	userID, orderID, ok := h.banglaQROrderID(c)
	if !ok {
		return
	}
	var req struct {
		TrxID string `json:"trx_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}
	claim, err := h.paymentService.SubmitBanglaQRClaim(c.Request.Context(), userID, orderID, req.TrxID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, claim)
}
