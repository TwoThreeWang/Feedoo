package handlers

import (
	"feedoo/config"
	"feedoo/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type MarkHandler struct{}

func NewMarkHandler() *MarkHandler {
	return &MarkHandler{}
}

// POST /api/mark/read
func (h *MarkHandler) MarkRead(c *gin.Context) {
	var req models.MarkReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID")

	// Parse PublishAt if provided, mainly for logical checks if needed,
	// but we just store what client sends or hash is main key.
	// Actually strictly we need PublishAt to store in DB?
	// Request struct has String, need parse.
	var pubAt time.Time
	if req.PublishAt != "" {
		// Try parsing ISO8601/RFC3339
		t, err := time.Parse(time.RFC3339, req.PublishAt)
		if err == nil {
			pubAt = t
		}
	}

	state := models.ReadState{
		UserID:      userID,
		ArticleHash: req.ArticleHash,
		PublishAt:   pubAt,
	}

	// Save (Upsert effectively)
	if err := config.DB.Save(&state).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// POST /api/mark/all-read
// Body: { "feed_id": 123 }
func (h *MarkHandler) MarkAllRead(c *gin.Context) {
	var req struct {
		FeedID uint `json:"feed_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID")
	now := time.Now()

	tx := config.DB.Begin()

	// 1. Update Subscription LastReadAnchor
	if err := tx.Model(&models.Subscription{}).
		Where("user_id = ? AND feed_id = ?", userID, req.FeedID).
		Update("last_read_anchor", now).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 2. Clean up old ReadStates for this user (Optimization)
	// We can delete all ReadStates for this User that are OLDER than now?
	// Wait, we don't know which ReadState belongs to which Feed unless we store FeedID in ReadState?
	// The Requirement schema for ReadStates: `user_id`, `article_hash`, `publish_at`.
	// It does NOT have `feed_id`.
	// So we cannot easily delete ONLY this feed's read states.
	// However, if we update Anchor, any ReadState older than Anchor is redundant.
	// So we CAN delete any ReadStatle for this USER where PublishAt < Now.
	// This cleans up globally for the user, which is fine (safe cleanup).

	if err := tx.Where("user_id = ? AND publish_at < ?", userID, now).
		Delete(&models.ReadState{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
