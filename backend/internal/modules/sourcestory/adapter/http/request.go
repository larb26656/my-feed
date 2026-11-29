package http

type acknowledgeRequest struct {
	Watermark string `json:"watermark" binding:"required"`
}
