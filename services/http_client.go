package services

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

const (
	defaultHTTPTimeout = 2 * time.Minute
	maxHTTPRetries     = 3
)

var sharedHTTPTransport = &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          64,
	MaxIdleConnsPerHost:   16,
	MaxConnsPerHost:       32,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
}

var sharedHTTPClient = &http.Client{
	Timeout:   defaultHTTPTimeout,
	Transport: sharedHTTPTransport,
}

func SharedHTTPClient() *http.Client {
	return sharedHTTPClient
}

func NewSharedHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = defaultHTTPTimeout
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: sharedHTTPTransport,
	}
}

func downloadURLToWriter(ctx context.Context, url string, writer io.Writer) error {
	var lastErr error

	for attempt := 1; attempt <= maxHTTPRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}

		resp, err := SharedHTTPClient().Do(req)
		if err == nil && resp.StatusCode == http.StatusOK {
			_, copyErr := io.Copy(writer, resp.Body)
			closeErr := resp.Body.Close()
			if copyErr == nil && closeErr == nil {
				return nil
			}
			if copyErr != nil {
				lastErr = copyErr
			} else {
				lastErr = closeErr
			}
		} else {
			if resp != nil {
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				lastErr = fmt.Errorf("download failed with status: %d", resp.StatusCode)
			} else {
				lastErr = err
			}
		}

		if attempt < maxHTTPRetries {
			time.Sleep(time.Duration(attempt) * 250 * time.Millisecond)
		}
	}

	return lastErr
}

func DownloadURLToFile(url, destPath string) error {
	file, err := os.Create(destPath)
	if err != nil {
		return err
	}

	if err := downloadURLToWriter(context.Background(), url, file); err != nil {
		file.Close()
		os.Remove(destPath)
		return err
	}

	return file.Close()
}
