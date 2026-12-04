package handler

import (
	"context"
	"reflect"
	"testing"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
)

type assetHeaderWarning struct {
	message string
	args    []any
}

type assetHeaderWarningRecorder struct {
	warnings []assetHeaderWarning
	contexts []context.Context
}

type assetHeaderConflictWarningExpectation struct {
	header, source, metadataValue, storageValue string
}

func (r *assetHeaderWarningRecorder) log(ctx context.Context, message string, args ...any) {
	r.warnings = append(r.warnings, assetHeaderWarning{message: message, args: args})
	r.contexts = append(r.contexts, ctx)
}

func assetResponseHeadersForTest(filename string, asset *domain.StaticAsset, document *domain.AssetDocument,
	warn func(context.Context, string, ...any),
) map[string]string {
	responseContext := assetHeaderResponseContext{
		ctx: context.Background(), filename: filename, warn: warn,
	}
	return assetResponseHeaders(responseContext, asset, document)
}

func assertResponseHeaders(t *testing.T, got, want map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("response headers: got %#v, want %#v", got, want)
	}
}

func assertResponseHeaderAbsent(t *testing.T, headers map[string]string, name string) {
	t.Helper()
	if _, exists := headers[name]; exists {
		t.Fatalf("response header %s should be absent: %#v", name, headers)
	}
}

func assertWarningCount(t *testing.T, warnings []assetHeaderWarning, expected int) {
	t.Helper()
	if len(warnings) != expected {
		t.Fatalf("warning count: got %d, want %d (%#v)", len(warnings), expected, warnings)
	}
}

func assertConflictWarning(
	t *testing.T,
	warning assetHeaderWarning,
	expected assetHeaderConflictWarningExpectation,
) {
	t.Helper()
	if warning.message != assetHeaderConflictWarning {
		t.Fatalf("unexpected conflict warning: %q", warning.message)
	}
	wantArgs := []any{
		"filename", assetResponseTestFilename,
		"header", expected.header,
		"source", expected.source,
		"metadata_value", expected.metadataValue,
		"storage_value", expected.storageValue,
	}
	if !reflect.DeepEqual(warning.args, wantArgs) {
		t.Fatalf("warning attributes: got %#v, want %#v", warning.args, wantArgs)
	}
}

func assertWarningAttributes(t *testing.T, warning assetHeaderWarning, header, source string) {
	t.Helper()
	wantArgs := []any{"filename", assetResponseTestFilename, "header", header, "source", source}
	if !reflect.DeepEqual(warning.args, wantArgs) {
		t.Fatalf("warning attributes: got %#v, want %#v", warning.args, wantArgs)
	}
}

func TestAssetResponseHeaderConflictWithNilWarningCallback(t *testing.T) {
	asset := &domain.StaticAsset{ContentType: "application/octet-stream"}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		assetResponseTestContentTypeHeader: assetResponseTestContentType,
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, nil)
	want := map[string]string{
		contentLengthHeaderName:            "0",
		assetResponseTestContentTypeHeader: assetResponseTestContentType,
	}
	assertResponseHeaders(t, got, want)
}

func TestAssetResponseHeaderMatchingContentLengthIsComparedNumerically(t *testing.T) {
	var warnings assetHeaderWarningRecorder
	asset := &domain.StaticAsset{ContentLength: assetResponseTestStorageSize}
	document := &domain.AssetDocument{Metadata: domain.AssetMetadata{ForCaching: map[string]any{
		contentLengthHeaderName: "0004",
	}}}

	got := assetResponseHeadersForTest(assetResponseTestFilename, asset, document, warnings.log)
	if got[contentLengthHeaderName] != assetResponseTestStorageLength {
		t.Fatalf("storage content length was not retained: %#v", got)
	}
	assertWarningCount(t, warnings.warnings, 0)
}
