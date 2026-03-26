package common

import (
	"context"
	"time"

	"github.com/go-resty/resty/v2"
)

type HTTPResponse struct {
	StatusCode int
	Body       []byte
}

var restyClient = resty.New()

func PostJSON(ctx context.Context, url string, body any, headers map[string]string, timeout time.Duration) (*HTTPResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	req := restyClient.R().
		SetContext(ctx).
		SetBody(body).
		SetHeader("Content-Type", "application/json")

	if len(headers) > 0 {
		req.SetHeaders(headers)
	}

	resp, err := req.Post(url)
	if err != nil {
		return nil, err
	}

	return &HTTPResponse{
		StatusCode: resp.StatusCode(),
		Body:       append([]byte(nil), resp.Body()...),
	}, nil
}
