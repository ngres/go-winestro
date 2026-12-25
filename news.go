package winestro

import (
	"context"
	"strconv"
)

type News struct {
	ID      int    `xml:"news_id" json:"id"`
	Title   string `xml:"titel" json:"title"`
	Date    Date   `xml:"datum" json:"date"`
	Content string `xml:"inhalt" json:"content"` // HTML
}

// ListNews returns previews of the latest news (getNewsPrev).
// count is capped at 20 by the API; 0 means the default of 5.
func (c *Client) ListNews(ctx context.Context, count int) ([]News, error) {
	return fetchList[News](ctx, c, "getNewsPrev", newParams().int("news_count", count))
}

// GetNews returns a single news entry or info page (getNews), or ErrNotFound.
func (c *Client) GetNews(ctx context.Context, id int) (*News, error) {
	// The response is either the entry itself or a list holding it.
	var resp struct {
		News
		Items []News `xml:"item"`
	}
	if err := c.do(ctx, "getNews", newParams().set("news_id", strconv.Itoa(id)), &resp); err != nil {
		return nil, err
	}
	if len(resp.Items) > 0 {
		return &resp.Items[0], nil
	}
	if resp.News.ID == 0 {
		return nil, ErrNotFound
	}
	return &resp.News, nil
}
