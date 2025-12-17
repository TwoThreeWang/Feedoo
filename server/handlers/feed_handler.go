package handlers

import (
	"feedoo/config"
	"feedoo/models"
	"feedoo/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mmcdole/gofeed"
)

type FeedHandler struct {
	feedService        *services.FeedService
	readabilityService *services.ReadabilityService
}

func NewFeedHandler() *FeedHandler {
	return &FeedHandler{
		feedService:        services.NewFeedService(),
		readabilityService: services.NewReadabilityService(),
	}
}

// GET /api/feeds
func (h *FeedHandler) GetFeeds(c *gin.Context) {
	userID := c.GetUint("userID")

	var subs []models.Subscription
	if err := config.DB.Preload("Feed").Where("user_id = ?", userID).Find(&subs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, subs)
}

// POST /api/feeds
func (h *FeedHandler) AddFeed(c *gin.Context) {
	var req models.AddFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID")

	// 1. Validate RSS by parsing
	fp := gofeed.NewParser()
	parsed, err := fp.ParseURL(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid RSS URL: " + err.Error()})
		return
	}

	// 2. Find or Create Feed
	var feed models.Feed
	// Start transaction
	tx := config.DB.Begin()

	if err := tx.Where("url = ?", req.URL).First(&feed).Error; err != nil {
		// Create new
		feed = models.Feed{
			URL:     req.URL,
			SiteURL: parsed.Link,
			Title:   parsed.Title,
			// IconURL could be extracted from image or favicon search
		}
		if parsed.Image != nil {
			feed.IconURL = parsed.Image.URL
		}

		if err := tx.Create(&feed).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// 3. Create Subscription
	sub := models.Subscription{
		UserID:   userID,
		FeedID:   feed.ID,
		Title:    feed.Title,
		Category: req.Category,
		// LastReadAnchor default 0 time
	}

	if err := tx.Create(&sub).Error; err != nil {
		tx.Rollback()
		// Ignore duplicate error gracefully?
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Subscription failed: " + err.Error()})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, sub)
}

// GET /api/proxy/stream?feed_id=
func (h *FeedHandler) ProxyStream(c *gin.Context) {
	feedIDStr := c.Query("feed_id")
	feedID, err := strconv.ParseUint(feedIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid feed_id"})
		return
	}

	userID := c.GetUint("userID")

	enrichedFeed, err := h.feedService.FetchFeedStream(uint(feedID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, enrichedFeed)
}

// GET /api/proxy/readability?url=
func (h *FeedHandler) ProxyReadability(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	article, err := h.readabilityService.ExtractContent(url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"title":        article.Title,
		"content":      article.Content,
		"text_content": article.TextContent,
		"excerpt":      article.Excerpt,
		"byline":       article.Byline,
	})
}

// PUT /api/feeds/:feed_id - 更新订阅（标题和分类）
func (h *FeedHandler) UpdateSubscription(c *gin.Context) {
	feedIDStr := c.Param("feed_id")
	feedID, err := strconv.ParseUint(feedIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid feed_id"})
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("userID")

	updates := map[string]interface{}{}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Category != "" {
		updates["category"] = req.Category
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	result := config.DB.Model(&models.Subscription{}).
		Where("user_id = ? AND feed_id = ?", userID, feedID).
		Updates(updates)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GET /api/categories - 获取用户所有分类
func (h *FeedHandler) GetCategories(c *gin.Context) {
	userID := c.GetUint("userID")

	var categories []string
	if err := config.DB.Model(&models.Subscription{}).
		Where("user_id = ? AND category != ''", userID).
		Distinct("category").
		Pluck("category", &categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// DELETE /api/feeds/:feed_id - 取消订阅
func (h *FeedHandler) DeleteFeed(c *gin.Context) {
	feedIDStr := c.Param("feed_id")
	feedID, err := strconv.ParseUint(feedIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid feed_id"})
		return
	}

	userID := c.GetUint("userID")

	result := config.DB.Where("user_id = ? AND feed_id = ?", userID, feedID).
		Delete(&models.Subscription{})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
