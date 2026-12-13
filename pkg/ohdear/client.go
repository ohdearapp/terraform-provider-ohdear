package ohdear

import (
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	*resty.Client
}

func NewClient(baseURL, token string) *Client {
	client := resty.New()
	client.SetBaseURL(baseURL)
	client.SetAuthToken(token)
	client.SetHeaders(map[string]string{
		"Accept":       "application/json",
		"Content-Type": "application/json",
	})
	client.SetError(&Error{})
	client.OnAfterResponse(errorFromResponse)

	client.SetTimeout(time.Minute)
	client.SetRetryCount(3)
	client.SetRetryWaitTime(5 * time.Second)
	client.SetRetryMaxWaitTime(20 * time.Second)
	client.AddRetryCondition(func(r *resty.Response, _ error) bool {
		return r.StatusCode() == http.StatusTooManyRequests
	})

	client.SetDebug(true)
	client.SetLogger(&TerraformLogger{})
	// TF_LOG=DEBUG prints every request. The logged headers are a copy, so
	// this keeps the token out of the log without removing it from the request.
	client.OnRequestLog(func(rl *resty.RequestLog) error {
		rl.Header.Set("Authorization", "Bearer [redacted]")

		return nil
	})

	return &Client{client}
}

func (c *Client) SetUserAgent(ua string) *Client {
	c.Header.Set("User-Agent", ua)
	return c
}
