package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/source/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

// @Summary List pinned Sources
// @Tags Sources
// @Produce json
// @Success 200 {object} httpx.SuccessResponse[pinsResponse]
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/sources/pins [get]
func (h *Handler) getPins(c *gin.Context) {
	result, err := h.svc.GetPins(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	writePins(c, result)
}

func writePins(c *gin.Context, result *service.PinnedSources) {
	out := pinsResponse{Sources: make([]sourceResponse, 0, len(result.Sources)), Revision: result.Revision}
	for _, src := range result.Sources {
		out.Sources = append(out.Sources, toSourceResponse(src))
	}
	c.JSON(http.StatusOK, httpx.Success(out))
}

// @Summary Pin Source
// @Tags Sources
// @Produce json
// @Param id path string true "Source ID"
// @Success 200 {object} httpx.SuccessResponse[pinsResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/sources/{id}/pin [put]
func (h *Handler) pinSource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(apperr.InvalidInput.New("invalid source id"))
		return
	}
	result, err := h.svc.PinSource(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	writePins(c, result)
}

// @Summary Unpin Source
// @Tags Sources
// @Produce json
// @Param id path string true "Source ID"
// @Success 200 {object} httpx.SuccessResponse[pinsResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/sources/{id}/pin [delete]
func (h *Handler) unpinSource(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(apperr.InvalidInput.New("invalid source id"))
		return
	}
	result, err := h.svc.UnpinSource(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	writePins(c, result)
}

// @Summary Save pinned Source order and removals
// @Tags Sources
// @Produce json
// @Accept json
// @Param request body replacePinsRequest true "Pin draft and its original revision"
// @Success 200 {object} httpx.SuccessResponse[pinsResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/sources/pins [put]
func (h *Handler) replacePins(c *gin.Context) {
	var req replacePinsRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	ids := make([]uuid.UUID, 0, len(req.SourceIDs))
	for _, id := range req.SourceIDs {
		parsed, err := uuid.Parse(id)
		if err != nil {
			_ = c.Error(apperr.InvalidInput.New("invalid source id"))
			return
		}
		ids = append(ids, parsed)
	}
	result, err := h.svc.ReplacePins(c.Request.Context(), ids, *req.Revision)
	if err != nil {
		_ = c.Error(err)
		return
	}
	writePins(c, result)
}
