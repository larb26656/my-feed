package http

type acknowledgeRequest struct {
	Watermark *int64 `json:"watermark" binding:"required"`
}
