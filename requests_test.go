package mango

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRequest_withoutUrl(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.TODO()
	_, err := NewRequest().
		SetClient(server.Client()).
		Do(ctx)

	require.Error(t, err)
}

func TestRequest_withoutMethod(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.TODO()
	_, err := NewRequest().
		SetClient(server.Client()).
		SetUrl(server.URL).
		Do(ctx)

	require.Error(t, err)
}

func TestRequest_post(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		buf, _ := io.ReadAll(req.Body)
		require.Equal(t, "{\"foo\":\"bar\"}\n", string(buf))
		require.Equal(t, "POST", req.Method)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.TODO()
	res, err := NewRequest().
		SetMethod("POST").
		SetClient(server.Client()).
		SetUrl(server.URL).
		AddRequestField("foo", "bar").
		Do(ctx)

	require.NoError(t, err)
	require.NotNil(t, res.Body)
}

func TestRequest_withParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		require.Equal(t, "POST", req.Method)
		require.Equal(t, []string{"bar", "baz"}, req.URL.Query()["foo"])
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	ctx := context.TODO()
	res, err := NewRequest().
		Post().
		SetClient(server.Client()).
		SetUrl(server.URL).
		AddQueryParam("foo", "bar").
		AddQueryParam("foo", "baz").
		Do(ctx)

	require.NoError(t, err)
	require.NotNil(t, res.Body)
}
