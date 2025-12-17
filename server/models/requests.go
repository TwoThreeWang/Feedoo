package models

type AddFeedRequest struct {
	URL      string `json:"url" binding:"required"`
	Category string `json:"category"`
}

type UpdateSubscriptionRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
}

type MarkReadRequest struct {
	ArticleHash string `json:"article_hash" binding:"required"`
	PublishAt   string `json:"publish_at"` // ISO8601
}
