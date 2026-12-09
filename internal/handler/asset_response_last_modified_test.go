package handler

import (
	"testing"
	"time"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
)

const (
	assetResponseTestLastModifiedYear           = 2026
	assetResponseTestLastModifiedDay            = 8
	assetResponseTestLastModifiedHour           = 18
	assetResponseTestLastModifiedMinute         = 25
	assetResponseTestLastModifiedSecond         = 30
	assetResponseTestLastModifiedHeader         = "Last-Modified"
	assetResponseTestLastModifiedMetadataValue  = "2026-10-08T18:25:30+0000"
	assetResponseTestDifferentLastModifiedValue = "2026-10-08T18:25:31+0000"
	assetResponseTestLastModifiedStorageValue   = "Thu, 08 Oct 2026 18:25:30 GMT"
)

func TestAssetResponseEquivalentLastModifiedFormatsDoNotWarn(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{LastModified: assetResponseTestStorageModifiedTime()}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		assetResponseTestLastModifiedHeader: assetResponseTestLastModifiedMetadataValue,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	want := map[string]string{
		contentLengthHeaderName:             "0",
		assetResponseTestLastModifiedHeader: assetResponseTestLastModifiedMetadataValue,
	}
	assertResponseHeaders(t, got, want)
	assertWarningCount(t, warnings.warnings, 0)
}

func TestAssetResponseDifferentLastModifiedInstantWarns(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{LastModified: assetResponseTestStorageModifiedTime()}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		assetResponseTestLastModifiedHeader: assetResponseTestDifferentLastModifiedValue,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	want := map[string]string{
		contentLengthHeaderName:             "0",
		assetResponseTestLastModifiedHeader: assetResponseTestDifferentLastModifiedValue,
	}
	assertResponseHeaders(t, got, want)
	assertWarningCount(t, warnings.warnings, 1)
	assertConflictWarning(t, warnings.warnings[0], assetHeaderConflictWarningExpectation{
		header:        assetResponseTestLastModifiedHeader,
		source:        "metadata",
		metadataValue: assetResponseTestDifferentLastModifiedValue,
		storageValue:  assetResponseTestLastModifiedStorageValue,
	})
}

func assetResponseTestStorageModifiedTime() time.Time {
	return time.Date(
		assetResponseTestLastModifiedYear,
		time.October,
		assetResponseTestLastModifiedDay,
		assetResponseTestLastModifiedHour,
		assetResponseTestLastModifiedMinute,
		assetResponseTestLastModifiedSecond,
		0,
		time.UTC,
	)
}
