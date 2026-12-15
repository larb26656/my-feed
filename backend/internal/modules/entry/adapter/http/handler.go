package http

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/domain"
	"github.com/larb26656/my-feed/backend/internal/modules/entry/service"
	"github.com/larb26656/my-feed/backend/internal/platform/apperr"
	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/save-link", h.saveLink)
	r.POST("/bookmark-link", h.bookmarkLink)
	r.POST("/push", h.submitPushEntry)
	r.POST("/", h.ingestEntry)
	r.POST("", h.ingestEntry)
	r.GET("/", h.listEntries)
	r.GET("", h.listEntries)
	r.GET("/saved-count", h.savedCount)
	r.GET("/:id", h.getEntry)
	r.DELETE("/:id", h.deleteEntry)
	r.PUT("/:id/body", h.replaceEntryBody)
	r.POST("/:id/read", h.markEntryRead)
	r.POST("/:id/clear-read", h.clearEntryRead)
	r.POST("/:id/save", h.markEntrySaved)
	r.POST("/:id/clear-save", h.clearEntrySaved)
}

// RegisterFeedRoutes mounts the reader's chronological Feed.
func (h *Handler) RegisterFeedRoutes(r *gin.RouterGroup) {
	r.GET("/feed", h.listFeed)
}

// @Summary List the chronological Feed
// @Tags Feed
// @Produce json
// @Param mode query string false "Feed mode" Enums(balanced, newest, oldest) default(balanced)
// @Param cursor query string false "Continuation cursor"
// @Param pageSize query int false "Page size" minimum(1) maximum(100) default(10)
// @Success 200 {object} CursorResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/feed [get]
func (h *Handler) listFeed(c *gin.Context) {
	req := listFeedQuery{CursorPageOption: httpx.NewCursorPageOption(), Mode: "balanced"}
	if !httpx.BindQuery(c, &req) {
		return
	}
	page, err := h.svc.ListFeed(c.Request.Context(), req.input())
	if err != nil {
		_ = c.Error(err)
		return
	}
	items := make([]entryResponse, 0, len(page.Entries))
	for _, entry := range page.Entries {
		items = append(items, toEntryResponse(entry))
	}
	var next string
	if page.NextCursor != nil {
		next = *page.NextCursor
	}
	c.JSON(http.StatusOK, httpx.Cursor(items, req.PageSize, next))
}

// @Summary Count saved Entries
// @Tags Entries
// @Produce json
// @Success 200 {object} httpx.SuccessResponse[savedCountResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/saved-count [get]
func (h *Handler) savedCount(c *gin.Context) {
	count, err := h.svc.CountSavedEntries(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(savedCountResponse{Count: count}))
}

// @Summary Save link
// @Tags Entries
// @Produce json
// @Accept json
// @Param request body saveLinkRequest true "Request body"
// @Success 201 {object} httpx.SuccessResponse[entryResponse]
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/save-link [post]
func (h *Handler) saveLink(c *gin.Context) {
	var req saveLinkRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	result, err := h.svc.SaveLink(c.Request.Context(), req.input())
	if err != nil {
		_ = c.Error(err)
		return
	}
	status := http.StatusCreated
	if !result.Created {
		status = http.StatusOK
	}
	c.JSON(status, httpx.Success(toEntryResponse(result.Entry)))
}

// @Summary Bookmark link
// @Tags Entries
// @Produce json
// @Accept json
// @Param request body bookmarkLinkRequest true "Request body"
// @Success 201 {object} httpx.SuccessResponse[entryResponse]
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/bookmark-link [post]
func (h *Handler) bookmarkLink(c *gin.Context) {
	var req bookmarkLinkRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	in, err := req.input()
	if err != nil {
		_ = c.Error(err)
		return
	}
	result, err := h.svc.BookmarkLink(c.Request.Context(), in)
	if err != nil {
		_ = c.Error(err)
		return
	}
	status := http.StatusCreated
	if !result.Created {
		status = http.StatusOK
	}
	c.JSON(status, httpx.Success(toEntryResponse(result.Entry)))
}

// @Summary Submit Entry to Push Source
// @Tags Entries
// @Produce json
// @Accept json
// @Param request body submitPushEntryRequest true "Request body"
// @Success 201 {object} httpx.SuccessResponse[submitPushEntryResponse]
// @Success 200 {object} httpx.SuccessResponse[submitPushEntryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/push [post]
func (h *Handler) submitPushEntry(c *gin.Context) {
	var req submitPushEntryRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	result, err := h.svc.SubmitToPushSource(c.Request.Context(), req.input())
	if err != nil {
		_ = c.Error(err)
		return
	}
	status := http.StatusCreated
	if result.Outcome == service.SubmitOutcomeAlreadyExists {
		status = http.StatusOK
	}
	c.JSON(status, httpx.Success(toSubmitPushEntryResponse(result.Outcome, result.Entry)))
}

// @Summary Ingest Entry
// @Tags Entries
// @Produce json
// @Accept json
// @Param request body ingestEntryRequest true "Request body"
// @Success 201 {object} httpx.SuccessResponse[entryResponse]
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries [post]
func (h *Handler) ingestEntry(c *gin.Context) {
	var req ingestEntryRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	result, err := h.svc.IngestEntry(c.Request.Context(), req.input())
	if err != nil {
		_ = c.Error(err)
		return
	}
	status := http.StatusOK
	if result.Created {
		status = http.StatusCreated
	}
	c.JSON(status, httpx.Success(toEntryResponse(result.Entry)))
}

// @Summary Delete Entry
// @Tags Entries
// @Param id path string true "Resource ID" format(uuid)
// @Success 204
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id} [delete]
func (h *Handler) deleteEntry(c *gin.Context) {
	id, err := parseID(c, "invalid entry id")
	if err != nil {
		_ = c.Error(err)
		return
	}
	if err := h.svc.DeleteEntry(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Get Entry
// @Tags Entries
// @Produce json
// @Param id path string true "Resource ID" format(uuid)
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id} [get]
func (h *Handler) getEntry(c *gin.Context) {
	id, err := parseID(c, "invalid entry id")
	if err != nil {
		_ = c.Error(err)
		return
	}
	entry, err := h.svc.GetEntry(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toEntryResponse(entry)))
}

// @Summary Replace Entry Body
// @Tags Entries
// @Produce json
// @Accept json
// @Param id path string true "Resource ID" format(uuid)
// @Param request body replaceEntryBodyRequest true "Request body"
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id}/body [put]
func (h *Handler) replaceEntryBody(c *gin.Context) {
	id, err := parseID(c, "invalid entry id")
	if err != nil {
		_ = c.Error(err)
		return
	}
	var req replaceEntryBodyRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	entry, err := h.svc.ReplaceEntryBody(c.Request.Context(), req.input(id))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toEntryResponse(entry)))
}

// @Summary List Entries
// @Tags Entries
// @Produce json
// @Param cursor query string false "Continuation cursor"
// @Param pageSize query int false "Page size" minimum(1) maximum(100) default(10)
// @Param sourceId query string false "Source ID" format(uuid)
// @Param sourceType query string false "Source type" Enums(rss, youtube, medium, bluesky, devto, push, manual)
// @Param unread query bool false "Only unread Entries"
// @Param savedOnly query bool false "Only saved Entries"
// @Param createdAtSort query string false "Sort by recorded time" Enums(asc, desc)
// @Param publishedAtSort query string false "Sort by publication time" Enums(asc, desc)
// @Param savedAtSort query string false "Sort by saved time" Enums(asc, desc)
// @Success 200 {object} CursorResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries [get]
func (h *Handler) listEntries(c *gin.Context) {
	req := listEntriesQuery{CursorPageOption: httpx.NewCursorPageOption()}
	if !httpx.BindQuery(c, &req) {
		return
	}
	page, err := h.svc.ListEntries(c.Request.Context(), req.input())
	if err != nil {
		_ = c.Error(err)
		return
	}
	items := make([]entryResponse, 0, len(page.Entries))
	for _, entry := range page.Entries {
		items = append(items, toEntryResponse(entry))
	}
	var nextCursor string
	if page.NextCursor != nil {
		nextCursor = *page.NextCursor
	}
	c.JSON(http.StatusOK, httpx.SuccessWithMeta(items, struct {
		httpx.CursorMeta
		Watermark *int64 `json:"watermark,omitempty"`
	}{CursorMeta: httpx.CursorMeta{PageSize: req.PageSize, NextCursor: nextCursor}, Watermark: page.Watermark}))
}

type entryMutator func(ctx context.Context, id uuid.UUID) (*domain.Entry, error)

// @Summary Mark Entry read
// @Tags Entries
// @Produce json
// @Param id path string true "Resource ID" format(uuid)
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id}/read [post]
func (h *Handler) markEntryRead(c *gin.Context) {
	h.mutateEntry(c, h.svc.MarkEntryRead)
}

// @Summary Clear Entry read
// @Tags Entries
// @Produce json
// @Param id path string true "Resource ID" format(uuid)
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id}/clear-read [post]
func (h *Handler) clearEntryRead(c *gin.Context) {
	h.mutateEntry(c, h.svc.ClearEntryRead)
}

// @Summary Save Entry
// @Tags Entries
// @Produce json
// @Param id path string true "Resource ID" format(uuid)
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id}/save [post]
func (h *Handler) markEntrySaved(c *gin.Context) {
	h.mutateEntry(c, h.svc.MarkEntrySaved)
}

// @Summary Clear saved Entry
// @Tags Entries
// @Produce json
// @Param id path string true "Resource ID" format(uuid)
// @Success 200 {object} httpx.SuccessResponse[entryResponse]
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 500 {object} httpx.ErrorResponse
// @Router /api/v1/entries/{id}/clear-save [post]
func (h *Handler) clearEntrySaved(c *gin.Context) {
	h.mutateEntry(c, h.svc.ClearEntrySaved)
}

func (h *Handler) mutateEntry(c *gin.Context, fn entryMutator) {
	id, err := parseID(c, "invalid entry id")
	if err != nil {
		_ = c.Error(err)
		return
	}
	entry, err := fn(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, httpx.Success(toEntryResponse(entry)))
}

func parseID(c *gin.Context, invalidMsg string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, apperr.InvalidInput.Wrap(err, invalidMsg)
	}
	return id, nil
}
