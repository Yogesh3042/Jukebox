package youtube

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Client struct {
	APIKey string
	HTTP   *http.Client
}

type SearchResult struct {
	VideoID         string `json:"video_id"`
	Title           string `json:"title"`
	ThumbnailURL    string `json:"thumbnail_url"`
	DurationSeconds int    `json:"duration_seconds"`
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: apiKey,
		HTTP:   &http.Client{},
	}
}

func (c *Client) Search(
	ctx context.Context,
	query string,
) ([]SearchResult, error) {
	params := url.Values{}
	params.Set("part", "snippet")
	params.Set("q", query)
	params.Set("type", "video")
	params.Set("maxResults", "10")
	params.Set("key", c.APIKey)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://www.googleapis.com/youtube/v3/search?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("youtube API returned %s", resp.Status)
	}

	var result struct {
		Items []struct {
			ID struct {
				VideoID string `json:"videoId"`
			} `json:"id"`
			Snippet struct {
				Title      string `json:"title"`
				Thumbnails struct {
					High struct {
						URL string `json:"url"`
					} `json:"high"`
				} `json:"thumbnails"`
			} `json:"snippet"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(result.Items))
	ids := make([]string, 0, len(result.Items))

	for _, item := range result.Items {
		if item.ID.VideoID == "" {
			continue
		}
		results = append(results, SearchResult{
			VideoID:      item.ID.VideoID,
			Title:        item.Snippet.Title,
			ThumbnailURL: item.Snippet.Thumbnails.High.URL,
		})
		ids = append(ids, item.ID.VideoID)
	}

	if len(ids) == 0 {
		return results, nil
	}

	durations, err := c.getDurations(ctx, ids)
	if err != nil {
		return nil, err
	}

	for i := range results {
		results[i].DurationSeconds = durations[results[i].VideoID]
	}

	return results, nil
}

func (c *Client) getDurations(
	ctx context.Context,
	videoIDs []string,
) (map[string]int, error) {
	params := url.Values{}
	params.Set("part", "contentDetails")
	params.Set("id", joinIDs(videoIDs))
	params.Set("key", c.APIKey)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://www.googleapis.com/youtube/v3/videos?"+params.Encode(),
		nil,
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("youtube duration API returned %s", resp.Status)
	}

	var result struct {
		Items []struct {
			ID             string `json:"id"`
			ContentDetails struct {
				Duration string `json:"duration"`
			} `json:"contentDetails"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	durations := make(map[string]int, len(result.Items))
	for _, item := range result.Items {
		durations[item.ID] = parseISO8601Duration(item.ContentDetails.Duration)
	}

	return durations, nil
}

func joinIDs(ids []string) string {
	result := ""
	for i, id := range ids {
		if i > 0 {
			result += ","
		}
		result += id
	}
	return result
}

func parseISO8601Duration(value string) int {
	if len(value) < 3 || value[:2] != "PT" {
		return 0
	}

	var hours, minutes, seconds int
	var number int
	for i := 2; i < len(value); i++ {
		ch := value[i]
		if ch >= '0' && ch <= '9' {
			number = number*10 + int(ch-'0')
			continue
		}
		switch ch {
		case 'H':
			hours = number
		case 'M':
			minutes = number
		case 'S':
			seconds = number
		}
		number = 0
	}
	return hours*3600 + minutes*60 + seconds
}
