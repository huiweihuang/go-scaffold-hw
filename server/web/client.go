package web

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/huiweihuang/go-libs-hw/httpoperate"
	"github.com/huiweihuang/go-trace-sdk-hw/roundtriptrace"
)

func MakeHTTPServiceClient(opts ...httpoperate.Option) httpoperate.IServiceClient {
	dial := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	var DefaultTransport http.RoundTripper = &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dial.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          0,
		MaxIdleConnsPerHost:   200,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	client := &http.Client{
		Transport: roundtriptrace.TraceTransportProxy(
			DefaultTransport,
			roundtriptrace.WithDefaultPropagator(),
		),
		Timeout: 60 * time.Second,
	}
	hOpts := make([]httpoperate.Option, 0, len(opts)+2)
	hOpts = append(hOpts,
		httpoperate.WithJsonFormat(),
		httpoperate.WithResponseStatusCheck(func(status int) error {
			if status != http.StatusOK && status != http.StatusCreated {
				return fmt.Errorf("status code is %d", status)
			}
			return nil
		}),
	)
	hOpts = append(hOpts, opts...)
	return httpoperate.MakeServiceClient(client, hOpts...)
}

func MakeHTTPClient() *http.Client {
	dial := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	var DefaultTransport http.RoundTripper = &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dial.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          0,
		MaxIdleConnsPerHost:   200,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	client := &http.Client{
		Transport: roundtriptrace.TraceTransportProxy(
			DefaultTransport,
			roundtriptrace.WithDefaultPropagator(),
		),
		Timeout: 60 * time.Second,
	}
	return client
}

func MakeServiceClient(client *http.Client, hOpts ...httpoperate.Option) httpoperate.IServiceClient {
	return httpoperate.MakeServiceClient(client, hOpts...)
}
