package services

import (
	"feedoo/config"
	"feedoo/models"
	"feedoo/utils"
	"time"

	"github.com/mmcdole/gofeed"
	"gorm.io/gorm"
)

type FeedService struct {
	db *gorm.DB
}

func NewFeedService() *FeedService {
	return &FeedService{
		db: config.DB,
	}
}

type FeedItem struct {
	*gofeed.Item
	ArticleHash string `json:"article_hash"`
	IsRead      bool   `json:"is_read"`
}

type EnrichedFeed struct {
	*gofeed.Feed
	Items []*FeedItem `json:"items"`
}

func (s *FeedService) FetchFeedStream(feedID uint, userID uint) (*EnrichedFeed, error) {
	// 1. Get Feed URL
	var feed models.Feed
	if err := s.db.First(&feed, feedID).Error; err != nil {
		return nil, err
	}

	// 2. Parse RSS
	fp := gofeed.NewParser()
	parsedFeed, err := fp.ParseURL(feed.URL)
	if err != nil {
		return nil, err
	}

	// 3. Get User Subscription (for LastReadAnchor)
	var sub models.Subscription
	// Default to zero time if not found (unexpected but safe handling)
	lastReadAnchor := time.Time{}
	err = s.db.Where("user_id = ? AND feed_id = ?", userID, feedID).First(&sub).Error
	if err == nil {
		lastReadAnchor = sub.LastReadAnchor
	}

	// 4. Get User ReadStates (Batch)
	// We only care about ReadStates for items NEWER than LastReadAnchor?
	// Actually no, ReadStates are exceptions (clicked items) usually.
	// BUT, wait.
	// Logic: "ReadStates (Incremental Read Records): Only store individual clicked articles after last_read_anchor."
	// Meaning:
	// If PublishAt <= LastReadAnchor -> It IS read.
	// If PublishAt > LastReadAnchor -> Check ReadStates table. If present -> Read. Else -> Unread.

	// Let's iterate and collect hashes to check DB? Or fetch all for this user?
	// Fetching all ReadStates for this user might be too much.
	// Optimally, we fetch ReadStates for this User ID. Maybe just select existing hashes?
	// Given we are proxying, we have the list of items now.

	// Collect Hashes of items that are NEWER than anchor
	var potentialUnreadHashes []string
	enrichItems := make([]*FeedItem, 0, len(parsedFeed.Items))

	for _, item := range parsedFeed.Items {
		hash := utils.MD5(item.GUID + item.Link)
		enrichItem := &FeedItem{
			Item:        item,
			ArticleHash: hash,
			IsRead:      false, // Default
		}

		pubDate := item.PublishedParsed
		if pubDate == nil {
			// If no pub date, assume current time? Or very old?
			// Fallback to UpdatedParsed or Now
			if item.UpdatedParsed != nil {
				pubDate = item.UpdatedParsed
			} else {
				// No date info. Hard to deal with Anchor.
				// Assume Unread unless explicitly mark read?
				// Let's assume now for safety so it doesn't auto-mark read if we use very old date.
				now := time.Now()
				pubDate = &now
			}
		}

		if !pubDate.After(lastReadAnchor) {
			// Older than anchor -> Read
			enrichItem.IsRead = true
		} else {
			// Newer -> Check DB (deferred)
			potentialUnreadHashes = append(potentialUnreadHashes, hash)
		}

		enrichItems = append(enrichItems, enrichItem)
	}

	// Batch query existing ReadStates
	readMap := make(map[string]bool)
	if len(potentialUnreadHashes) > 0 {
		var states []models.ReadState
		s.db.Where("user_id = ? AND article_hash IN ?", userID, potentialUnreadHashes).Find(&states)
		for _, state := range states {
			readMap[state.ArticleHash] = true
		}
	}

	// 5. Finalize Status
	for _, item := range enrichItems {
		if !item.IsRead {
			if readMap[item.ArticleHash] {
				item.IsRead = true
			}
		}
	}

	return &EnrichedFeed{
		Feed:  parsedFeed,
		Items: enrichItems,
	}, nil
}
