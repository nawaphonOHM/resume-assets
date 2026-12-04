package handler

import (
	"testing"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
)

const (
	assetResponseTestFilename            = "app.js"
	assetResponseTestStorageSize         = int64(4)
	assetResponseTestMetadataSize        = 5
	assetResponseTestConflictCount       = 3
	assetResponseTestContentType         = "application/javascript"
	assetResponseTestContentTypeHeader   = "content-type"
	assetResponseTestMetadataHeaderName  = "X-Metadata"
	assetResponseTestStorageETag         = "storage-tag"
	assetResponseTestStorageLength       = "4"
	assetResponseTestMetadataHeaderValue = "present"
)

func TestAssetResponseHeaderPrecedence(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{
		ContentType:   "application/octet-stream",
		ContentLength: assetResponseTestStorageSize,
		ETag:          assetResponseTestStorageETag,
	}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		assetResponseTestContentTypeHeader:  assetResponseTestContentType,
		"content-length":                    "0005",
		"etag":                              "metadata-tag",
		assetResponseTestMetadataHeaderName: assetResponseTestMetadataHeaderValue,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	want := map[string]string{
		assetResponseTestContentTypeHeader:  assetResponseTestContentType,
		contentLengthHeaderName:             assetResponseTestStorageLength,
		"etag":                              "metadata-tag",
		assetResponseTestMetadataHeaderName: assetResponseTestMetadataHeaderValue,
	}
	assertResponseHeaders(t, got, want)
	assertWarningCount(t, warnings.warnings, assetResponseTestConflictCount)
	assertConflictWarning(t, warnings.warnings[0], assetHeaderConflictWarningExpectation{
		header:        "content-length",
		source:        "storage",
		metadataValue: "0005",
		storageValue:  assetResponseTestStorageLength,
	})
	assertConflictWarning(
		t, warnings.warnings[1], assetHeaderConflictWarningExpectation{
			header:        assetResponseTestContentTypeHeader,
			source:        "metadata",
			metadataValue: assetResponseTestContentType,
			storageValue:  "application/octet-stream",
		},
	)
	assertConflictWarning(t, warnings.warnings[2], assetHeaderConflictWarningExpectation{
		header: "etag", source: "metadata", metadataValue: "metadata-tag", storageValue: assetResponseTestStorageETag,
	})
}

func TestAssetResponseHeaderDoesNotWarnForMatchingOrMetadataOnlyHeaders(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{
		ContentType:   assetResponseTestContentType,
		ContentLength: assetResponseTestStorageSize,
		ETag:          assetResponseTestStorageETag,
	}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		"Content-Type":                      assetResponseTestContentType,
		assetResponseTestMetadataHeaderName: assetResponseTestMetadataHeaderValue,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	want := map[string]string{
		"Content-Type":                      assetResponseTestContentType,
		contentLengthHeaderName:             assetResponseTestStorageLength,
		"ETag":                              assetResponseTestStorageETag,
		assetResponseTestMetadataHeaderName: assetResponseTestMetadataHeaderValue,
	}
	assertResponseHeaders(t, got, want)
	assertWarningCount(t, warnings.warnings, 0)
}

func TestAssetResponseHeaderUnknownStorageLengthOmitsMetadataLength(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{ContentLength: -1}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		handlerContentLengthHeader: assetResponseTestMetadataSize,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	assertResponseHeaderAbsent(t, got, handlerContentLengthHeader)
	assertWarningCount(t, warnings.warnings, 1)
	warning := warnings.warnings[0]
	assertWarningAttributes(t, warning, handlerContentLengthHeader, "storage")
	if warning.message != assetUnknownLengthWarning {
		t.Fatalf("unexpected unknown-length warning: %q", warning.message)
	}
}
