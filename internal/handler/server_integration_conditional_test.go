package handler

import (
	"net/http"
	"testing"
)

const (
	conditionalAssetPath    = "/assets/app.js"
	conditionalLastModified = "Fri, 02 Jan 2026 03:04:05 GMT"
)

func TestFrameworkConditionalAssetResponses(t *testing.T) {
	service := &routerAssetService{}
	baseURL := startFrameworkServer(t, RegisterRoutes(NewAssetHandler(service)))
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

	assertRepeatedETagConditionalGet(t, client, baseURL, service)
	assertDateConditionalGet(t, client, baseURL)
	assertIfNoneMatchPrecedenceOverDate(t, client, baseURL)
	assertConditionalHead(t, client, baseURL)
}

func assertRepeatedETagConditionalGet(t *testing.T, client *http.Client, baseURL string, service *routerAssetService) {
	t.Helper()
	response, body := performRequestWithHeaders(
		t,
		client,
		newIntegrationRequest(t, http.MethodGet, baseURL+conditionalAssetPath),
		http.Header{"If-None-Match": {`"other-tag"`, `W/"metadata-etag"`}},
	)
	assertConditionalNotModified(t, response, body, conditionalLastModified)
	assetBody, _ := service.snapshot()
	if assetBody == nil {
		t.Fatal("conditional GET did not retrieve the authorized asset")
	}
	assertIntegrationBodyClosed(t, assetBody)
	if reads := assetBody.readCount(); reads != 0 {
		t.Fatalf("conditional GET read the storage body %d times", reads)
	}
}

func assertDateConditionalGet(t *testing.T, client *http.Client, baseURL string) {
	t.Helper()
	response, body := performRequestWithHeaders(
		t,
		client,
		newIntegrationRequest(t, http.MethodGet, baseURL+conditionalAssetPath),
		http.Header{"If-Modified-Since": {conditionalLastModified}},
	)
	assertConditionalNotModified(t, response, body, conditionalLastModified)
}

func assertIfNoneMatchPrecedenceOverDate(t *testing.T, client *http.Client, baseURL string) {
	t.Helper()
	response, body := performRequestWithHeaders(
		t,
		client,
		newIntegrationRequest(t, http.MethodGet, baseURL+conditionalAssetPath),
		http.Header{
			"If-None-Match":     {`"different-tag"`},
			"If-Modified-Since": {"Fri, 02 Jan 2026 03:05:05 GMT"},
		},
	)
	if response.StatusCode != http.StatusOK || body != integrationAssetData {
		t.Fatalf("If-None-Match precedence response: status=%d body=%q", response.StatusCode, body)
	}
}

func assertConditionalHead(t *testing.T, client *http.Client, baseURL string) {
	t.Helper()
	response, body := performRequestWithHeaders(
		t,
		client,
		newIntegrationRequest(t, http.MethodHead, baseURL+conditionalAssetPath),
		http.Header{"If-None-Match": {`W/"metadata-etag"`}},
	)
	assertConditionalNotModified(t, response, body, "")
}

func assertConditionalNotModified(t *testing.T, response *http.Response, body, lastModified string) {
	t.Helper()
	if response.StatusCode != http.StatusNotModified || body != "" {
		t.Fatalf("conditional response: status=%d body=%q, want bodyless 304", response.StatusCode, body)
	}
	assertHeadResponseHeader(t, response.Header, handlerETagHeader, integrationMetadataETag)
	assertHeadResponseHeader(t, response.Header, "Cache-Control", "public, max-age=60")
	assertHeadResponseHeader(t, response.Header, "Expires", "Fri, 02 Jan 2026 03:05:05 GMT")
	assertHeadResponseHeader(t, response.Header, integrationHeaderLastModified, lastModified)
	assertHeadResponseHeader(t, response.Header, handlerContentLengthHeader, "")
}
