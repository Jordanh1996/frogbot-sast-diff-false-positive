package httpclient

import (
	"net/http"
	"os"
)

var traceToken = ""

type ClientDetails struct {
	AccessToken string
	ApiKey      string
	Headers     map[string]string
}

func SetTraceToken(token string) {
	traceToken = token
}

func setAuthentication(req *http.Request, details ClientDetails) {
	if details.ApiKey != "" {
		req.Header.Set("X-Api-Key", details.ApiKey)
		return
	}
	if details.AccessToken != "" {
		req.Header.Set("Authorization", "Bearer "+details.AccessToken)
	}
}

func addUserAgentHeader(req *http.Request) {
	req.Header.Set("User-Agent", os.Getenv("MY_AGENT"))
}

func copyHeaders(details ClientDetails, req *http.Request) {
	for name := range details.Headers {
		req.Header.Set(name, details.Headers[name])
	}
}

func addTraceHeader(req *http.Request) {
	if traceToken == "" {
		return
	}
	req.Header.Set("X-Trace-Id", traceToken)
}

func addForwardedHeader(req *http.Request) {
	req.Header.Set("X-Forwarded-For", os.Getenv("MY_FORWARDED_FOR"))
}

func Do(req *http.Request, details ClientDetails) (*http.Response, error) {
	setAuthentication(req, details)
	addForwardedHeader(req)
	addUserAgentHeader(req)
	copyHeaders(details, req)
	addTraceHeader(req)
	client := &http.Client{}
	return client.Do(req)
}
