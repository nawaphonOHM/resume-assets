package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
)

func TestServeAssetHeadConditionalResponseUsesSelectedMetadata(t *testing.T) {
	const contentLength = 42
	document := &domain.AssetDocument{
		Access: handlerAllowedAccess,
		Metadata: domain.AssetMetadata{
			ForCaching: map[string]any{handlerETagHeader: `"cache-tag"`},
			ForDownloading: map[string]any{
				handlerETagHeader:          `"download-tag"`,
				handlerContentLengthHeader: contentLength,
			},
		},
	}
	tests := []struct {
		name       string
		filename   string
		etag       string
		statusCode int
	}{
		{name: "cache validator for non PDF", filename: "app.js",
			etag: `W/"cache-tag"`, statusCode: http.StatusNotModified},
		{name: "download validator for PDF", filename: "app.pdf",
			etag: `"download-tag"`, statusCode: http.StatusNotModified},
		{name: "cache validator is not selected for PDF", filename: "app.pdf",
			etag: `"cache-tag"`, statusCode: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &assetServiceFake{document: document}
			requestContext := newHandlerTestContext(context.Background(), test.filename)
			requestContext.request.headers = http.Header{"If-None-Match": {test.etag}}

			response := NewAssetHandler(service).ServeAssetHead(requestContext)
			if response.StatusCode() != test.statusCode {
				t.Fatalf("conditional HEAD status = %d, want %d", response.StatusCode(), test.statusCode)
			}
			assertConditionalHeadCalls(t, service)
		})
	}
}

func assertConditionalHeadCalls(t *testing.T, service *assetServiceFake) {
	t.Helper()
	if service.findCalls != 1 || service.getCalls != 0 {
		t.Fatalf("HEAD calls: FindAllowedAsset=%d, GetAsset=%d", service.findCalls, service.getCalls)
	}
}

func TestServeAssetHeadWildcardMatchesAuthorizedAssetWithoutValidator(t *testing.T) {
	service := &assetServiceFake{document: &domain.AssetDocument{Access: handlerAllowedAccess}}
	requestContext := newHandlerTestContext(context.Background(), handlerTestFilename)
	requestContext.request.headers = http.Header{"If-None-Match": {"*"}}

	response := NewAssetHandler(service).ServeAssetHead(requestContext)
	if response.StatusCode() != http.StatusNotModified {
		t.Fatalf("wildcard HEAD status = %d, want %d", response.StatusCode(), http.StatusNotModified)
	}
	if service.getCalls != 0 {
		t.Fatalf("HEAD retrieved storage %d times", service.getCalls)
	}
}

func TestNotModifiedResponseHeadersKeepValidatorsAndCacheMetadata(t *testing.T) {
	const date = "Wed, 21 Oct 2015 07:28:00 GMT"
	got := notModifiedResponseHeaders(map[string]string{
		"Content-Length":   "42",
		"Content-Type":     "application/javascript",
		handlerETagHeader:  conditionalRevision,
		"Last-Modified":    date,
		"Cache-Control":    "public, max-age=60",
		"Expires":          date,
		"Vary":             "Accept-Encoding",
		"Content-Location": "/assets/app.js",
		"Date":             date,
	})
	want := map[string]string{
		handlerETagHeader:  conditionalRevision,
		"Last-Modified":    date,
		"Cache-Control":    "public, max-age=60",
		"Expires":          date,
		"Vary":             "Accept-Encoding",
		"Content-Location": "/assets/app.js",
		"Date":             date,
	}
	assertResponseHeaders(t, got, want)
}
