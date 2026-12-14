package mango

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
)

type RequestBuilder struct {
	url     string
	method  string
	payload map[string]any
	params  url.Values
	client  *http.Client
}

func NewRequest() *RequestBuilder {
	return &RequestBuilder{
		params:  make(url.Values),
		payload: make(map[string]any),
	}
}

func (rb *RequestBuilder) SetUrl(url string) *RequestBuilder {
	rb.url = url
	return rb
}

func (rb *RequestBuilder) AddRequestField(key string, value any) *RequestBuilder {
	rb.payload[key] = value
	return rb
}

func (rb *RequestBuilder) AddRequestFieldOptional(key string, value any, predicate bool) *RequestBuilder {
	if !predicate {
		return rb
	}
	rb.payload[key] = value
	return rb
}

// AddQueryParams encodes the given k/v pair as a url query param.
// NOTE: this is only apprpriate for scalar types.
func (rb *RequestBuilder) AddQueryParam(key string, value any) *RequestBuilder {
	rb.params.Add(key, fmt.Sprint(value))
	return rb
}

func (rb *RequestBuilder) SetClient(client *http.Client) *RequestBuilder {
	rb.client = client
	return rb
}

func (rb *RequestBuilder) SetMethod(method string) *RequestBuilder {
	rb.method = method
	return rb
}

func (rb *RequestBuilder) Post() *RequestBuilder {
	rb.method = "POST"
	return rb
}

func (rb *RequestBuilder) Get() *RequestBuilder {
	rb.method = "GET"
	return rb
}

func (rb *RequestBuilder) Do(ctx context.Context) (*http.Response, error) {
	// checking required params
	if rb.url == "" {
		return nil, errors.New("url is required")
	}
	if rb.method == "" {
		return nil, errors.New("method is required")
	}

	// setting defaults
	if rb.client == nil {
		rb.client = http.DefaultClient
	}

	return rb.makeRequest(ctx)
}

func (rb *RequestBuilder) makeRequest(ctx context.Context) (*http.Response, error) {
	var (
		body io.Reader
		err  error
	)
	if len(rb.payload) > 0 {
		body, err = Marshal(rb.payload)
		if err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, rb.method, rb.url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Content-Type", "application/json")
	q := req.URL.Query()
	for key, values := range rb.params {
		for _, value := range values {
			q.Add(key, value)
		}
	}
	req.URL.RawQuery = q.Encode()

	slog.Debug("making http request",
		slog.String("method", rb.method),
		slog.String("url", req.URL.String()),
		slog.Bool("has_payload", body != nil),
	)

	return rb.client.Do(req)
}
