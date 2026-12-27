package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
)

func TestServeAssetConditionalMatchClosesStreamWithoutReading(t *testing.T) {
	body := &trackedHandlerBody{}
	service := &assetServiceFake{
		asset: &domain.StaticAsset{Body: body, ETag: `"storage-tag"`},
		document: &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
			"ETag":          `"metadata-tag"`,
			"Cache-Control": "public, max-age=60",
		}}},
	}
	requestContext := newHandlerTestContext(context.Background(), handlerTestFilename)
	requestContext.request.headers = http.Header{"If-None-Match": {`W/"metadata-tag"`}}

	response := NewAssetHandler(service).ServeAsset(requestContext)
	if response.StatusCode() != http.StatusNotModified {
		t.Fatalf("conditional GET status = %d, want %d", response.StatusCode(), http.StatusNotModified)
	}
	assertConditionalStreamClosedWithoutReading(t, body)
	if service.getCalls != 1 {
		t.Fatalf("conditional GET storage calls = %d, want 1", service.getCalls)
	}
}

func assertConditionalStreamClosedWithoutReading(t *testing.T, body *trackedHandlerBody) {
	t.Helper()
	if !body.closed {
		t.Fatal("asset stream was not closed for 304 response")
	}
	if body.readCalls != 0 {
		t.Fatalf("asset stream was read %d times for 304 response", body.readCalls)
	}
}

func TestServeAssetUsesEffectiveMetadataETagForCondition(t *testing.T) {
	body := &trackedHandlerBody{}
	service := &assetServiceFake{
		asset: &domain.StaticAsset{Body: body, ETag: `"storage-tag"`},
		document: &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
			"ETag": `"metadata-tag"`,
		}}},
	}
	requestContext := newHandlerTestContext(context.Background(), handlerTestFilename)
	requestContext.request.headers = http.Header{"If-None-Match": {`"storage-tag"`}}

	response := NewAssetHandler(service).ServeAsset(requestContext)
	if response.StatusCode() != http.StatusOK {
		t.Fatalf("condition against overridden storage ETag returned %d, want %d", response.StatusCode(), http.StatusOK)
	}
	assertUnconditionalStreamOpenWithoutReading(t, body)
}

func assertUnconditionalStreamOpenWithoutReading(t *testing.T, body *trackedHandlerBody) {
	t.Helper()
	if body.closed {
		t.Fatal("asset stream was closed for an unconditional response")
	}
	if body.readCalls != 0 {
		t.Fatalf("asset stream was read before response writing: %d reads", body.readCalls)
	}
}

func TestServeAssetDoesNotApplyConditionsToAccessErrors(t *testing.T) {
	service := &assetServiceFake{err: domain.ErrAssetAccessDenied}
	requestContext := newHandlerTestContext(context.Background(), handlerTestFilename)
	requestContext.request.headers = http.Header{"If-None-Match": {"*"}}

	response := NewAssetHandler(service).ServeAsset(requestContext)
	if response.StatusCode() != http.StatusForbidden {
		t.Fatalf("access error with wildcard condition returned %d, want %d",
			response.StatusCode(), http.StatusForbidden)
	}
}
