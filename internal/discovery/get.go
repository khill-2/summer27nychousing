package discovery

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Get reads one fixed provider endpoint. Never send cookies or follow redirects.
func Get(ctx context.Context, client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SummerHousingTracker/1.0 (+https://github.com/khill-2/summer27nychousing)")
	c := *client
	c.Jar = nil
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provider status %d", res.StatusCode)
	}
	const maxSize = 4 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil || len(b) > maxSize {
		return nil, fmt.Errorf("invalid provider response")
	}
	return b, nil
}
