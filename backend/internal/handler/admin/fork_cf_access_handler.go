package admin

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// GetCloudflareAccessSettings GET /api/v1/admin/settings/cloudflare-access
func (h *SettingHandler) GetCloudflareAccessSettings(c *gin.Context) {
	settings, err := h.settingService.GetCloudflareAccessSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, settings)
}

// UpdateCloudflareAccessSettings PUT /api/v1/admin/settings/cloudflare-access
func (h *SettingHandler) UpdateCloudflareAccessSettings(c *gin.Context) {
	var req service.CloudflareAccessSettings
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := h.settingService.SetCloudflareAccessSettings(c.Request.Context(), &req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	updated, err := h.settingService.GetCloudflareAccessSettings(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, updated)
}
