package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/sourcestory/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

type storyResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	ProfileImageID string    `json:"profileImageId,omitempty"`
}
type acknowledgeRequest struct {
	Watermark string `json:"watermark" binding:"required"`
}
type acknowledgeResponse struct {
	Seen bool `json:"seen"`
}

type Handler struct{ svc *service.Service }

func NewHandler(svc *service.Service) *Handler { return &Handler{svc: svc} }
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/source-stories", h.list)
	r.POST("/source-stories/:id/seen", h.acknowledge)
}

func (h *Handler) list(c *gin.Context) {
	stories, err := h.svc.List(c.Request.Context(), time.Now().UTC())
	if err != nil {
		_ = c.Error(err)
		return
	}
	response := make([]storyResponse, 0, len(stories))
	for _, story := range stories {
		response = append(response, storyResponse{ID: story.ID, Name: story.Name, ProfileImageID: story.ProfileImageID})
	}
	c.JSON(http.StatusOK, httpx.Success(response))
}

func (h *Handler) acknowledge(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(apperr.InvalidInput.New("invalid Source ID"))
		return
	}
	var req acknowledgeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.svc.Acknowledge(c.Request.Context(), id, req.Watermark); err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(acknowledgeResponse{Seen: true}))
}
