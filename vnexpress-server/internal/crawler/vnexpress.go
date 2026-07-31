package crawler

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const latestRSSURL = "https://vnexpress.net/rss/tin-moi-nhat.rss"

type RSS struct {
	Channel RSSChannel `xml:"channel"`
}

type RSSChannel struct {
	Title string    `xml:"title"`
	Items []RSSItem `xml:"item"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type VnExpressCrawler struct {
	client *http.Client
}

type ArticlePreview struct {
	Title       string
	Summary     string
	Author      string
	Source      string
	Category    string
	URL         string
	PublishedAt *time.Time
}

type ArticleContent struct {
	Title     string
	Author    string
	RawHTML   string
	CleanHTML string
	PlainText string
}

func NewVnExpressCrawler() *VnExpressCrawler {
	return &VnExpressCrawler{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *VnExpressCrawler) FetchLatest(ctx context.Context) ([]ArticlePreview, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestRSSURL, nil)
	if err != nil {
		return nil, err
	}

	response, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	var rss RSS
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, err
	}

	items := make([]ArticlePreview, 0, len(rss.Channel.Items))

	for _, item := range rss.Channel.Items {
		publishedAt := parseRSSDate(item.PubDate)

		items = append(items, ArticlePreview{
			Title:       strings.TrimSpace(item.Title),
			Summary:     strings.TrimSpace(item.Description),
			Source:      "vnexpress",
			Category:    "latest",
			URL:         strings.TrimSpace(item.Link),
			PublishedAt: publishedAt,
		})
	}

	return items, nil
}

func parseRSSDate(value string) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	parsed, err := time.Parse(time.RFC1123Z, value)
	if err == nil {
		return &parsed
	}

	parsed, err = time.Parse(time.RFC1123, value)
	if err == nil {
		return &parsed
	}

	return nil
}

func (c *VnExpressCrawler) FetchArticleContent(ctx context.Context, articleURL string) (ArticleContent, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, articleURL, nil)
	if err != nil {
		return ArticleContent{}, err
	}

	response, err := c.client.Do(req)
	if err != nil {
		return ArticleContent{}, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return ArticleContent{}, err
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return ArticleContent{}, err
	}

	title := strings.TrimSpace(doc.Find("h1.title-detail").First().Text())
	author := strings.TrimSpace(doc.Find("p.Normal strong").Last().Text())

	contentSelection := doc.Find("article.fck_detail")
	if contentSelection.Length() == 0 {
		contentSelection = doc.Find("div.fck_detail")
	}

	contentSelection.Find("img").Each(func(i int, img *goquery.Selection) {
		src, exists := img.Attr("data-src")
		if !exists || strings.TrimSpace(src) == "" {
			src, exists = img.Attr("data-original")
		}
		if !exists || strings.TrimSpace(src) == "" {
			src, _ = img.Attr("src")
		}

		src = strings.TrimSpace(src)
		if strings.HasPrefix(src, "//") {
			src = "https:" + src
		}

		if src != "" && !strings.HasPrefix(src, "data:") {
			img.RemoveAttr("style")
			img.RemoveAttr("class")
			img.RemoveAttr("intrinsicsize")
			img.RemoveAttr("data-ll-status")
			img.SetAttr("src", src)
			img.SetAttr("loading", "lazy")
		}
		srcset, exists := img.Attr("data-srcset")
		if !exists || strings.TrimSpace(srcset) == "" {
			srcset, _ = img.Attr("srcset")
		}

		srcset = strings.TrimSpace(srcset)
		if strings.HasPrefix(srcset, "//") {
			srcset = "https:" + srcset
		}

		if srcset != "" {
			img.SetAttr("srcset", srcset)
			img.RemoveAttr("data-srcset")
		}
	})

	contentSelection.Find("source").Each(func(i int, source *goquery.Selection) {
		srcset, exists := source.Attr("data-srcset")
		if !exists || strings.TrimSpace(srcset) == "" {
			srcset, _ = source.Attr("srcset")
		}

		srcset = strings.TrimSpace(srcset)
		if strings.HasPrefix(srcset, "//") {
			srcset = "https:" + srcset
		}

		if srcset != "" {
			source.SetAttr("srcset", srcset)
			source.RemoveAttr("data-srcset")
		}
	})

	contentSelection.Find("figure, .picture, .fig-picture, .item_slide_show, .block_thumb_slide_show").Each(func(i int, wrapper *goquery.Selection) {
		wrapper.RemoveAttr("style")
	})

	cleanHTML, err := contentSelection.Html()
	if err != nil {
		return ArticleContent{}, err
	}

	plainText := strings.TrimSpace(contentSelection.Text())

	return ArticleContent{
		Title:     title,
		Author:    author,
		RawHTML:   string(body),
		CleanHTML: cleanHTML,
		PlainText: plainText,
	}, nil
}
