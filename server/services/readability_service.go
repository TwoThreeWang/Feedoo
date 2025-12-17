package services

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-shiori/go-readability"
	"golang.org/x/net/html/charset"
)

type ReadabilityService struct {
	client *http.Client
}

func NewReadabilityService() *ReadabilityService {
	return &ReadabilityService{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *ReadabilityService) ExtractContent(targetURL string) (*readability.Article, error) {
	if targetURL == "" {
		return nil, errors.New("url is required")
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return nil, err
	}

	// 1. Fetch Content
	bodyBytes, err := s.fetchContent(targetURL)
	if err != nil {
		return nil, err
	}

	// 2. Pre-processing (DOM Cleaning)
	cleanedHTML, err := s.preProcessHTML(bodyBytes, parsedURL)
	if err != nil {
		// Fallback to original body if cleaning fails
		cleanedHTML = bodyBytes
	}

	// 3. Extraction (go-readability)
	article, err := readability.FromReader(bytes.NewReader(cleanedHTML), parsedURL)
	if err != nil {
		return nil, err
	}

	// 4. Post-processing (Text Cleaning)
	article.Content = s.postProcessContent(article.Content)

	return &article, nil
}

// fetchContent downloads the page and converts charset to UTF-8
func (s *ReadabilityService) fetchContent(targetURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Charset detection and conversion
	contentType := resp.Header.Get("Content-Type")
	reader, err := charset.NewReader(resp.Body, contentType)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(reader)
}

// preProcessHTML performs DOM-level cleaning using goquery
func (s *ReadabilityService) preProcessHTML(body []byte, u *url.URL) ([]byte, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	// A. Global Generic Cleaning
	// Remove noisy tags
	// Violently removing iframe as requested, though it might kill videos.
	removeTags := []string{"script", "style", "iframe", "nav", "footer", "header", "aside", "form", "noscript"}
	for _, tag := range removeTags {
		doc.Find(tag).Remove()
	}

	// Remove noisy classes/ids
	removeSelectors := []string{
		// Ads
		".ads", ".advertisement", ".ad-container", "[id^='ad-']",
		// Sidebar/Recommendations
		".sidebar", ".widget", ".related-posts", ".recommendations",
		// Comments
		".comments", "#comments", ".comment-list",
		// Social
		".share-buttons", ".social-media",
		// Popups/Cookie
		".app-download", ".cookie-consent",
	}
	for _, selector := range removeSelectors {
		doc.Find(selector).Remove()
	}

	// B. Domain Specific Rules
	switch {
	case strings.Contains(u.Host, "mp.weixin.qq.com"):
		s.handleWeChat(doc)
	case strings.Contains(u.Host, "zhihu.com"), strings.Contains(u.Host, "csdn.net"):
		s.handleTechBlogs(doc)
	}

	// Serialize back to HTML
	htmlString, err := doc.Html()
	if err != nil {
		return nil, err
	}
	return []byte(htmlString), nil
}

func (s *ReadabilityService) handleWeChat(doc *goquery.Document) {
	// Fix lazy load images: data-src -> src
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if dataSrc, exists := s.Attr("data-src"); exists {
			s.SetAttr("src", dataSrc)
		}
	})
	// Remove QR code area
	doc.Find("#js_pc_qr_code").Remove()
}

func (s *ReadabilityService) handleTechBlogs(doc *goquery.Document) {
	// Common junk for tech blogs
	selectors := []string{
		".login-modal",          // Login popup
		".read-more-btn",        // Fold button
		".copyright-box",        // Copyright info
		".toolbox-list",         // CSDN toolbar
		".blog_container_aside", // CSDN sidebar
	}
	for _, sel := range selectors {
		doc.Find(sel).Remove()
	}
}

// postProcessContent cleans the extracted HTML string
func (s *ReadabilityService) postProcessContent(content string) string {
	// Remove empty paragraphs <p></p>
	// Using a simple regex, might need to be more robust for <p>  </p>
	reEmptyP := regexp.MustCompile(`(?i)<p>\s*</p>`)
	content = reEmptyP.ReplaceAllString(content, "")

	// Remove "read more" links if any remain (naive approach)
	// This is hard to do perfectly without text analysis, but we can try removing common phrases if they are isolated
	// For now, let's just trim whitespace
	content = strings.TrimSpace(content)

	return content
}
