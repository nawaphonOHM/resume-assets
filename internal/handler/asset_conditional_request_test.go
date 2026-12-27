package handler

import (
	"context"
	"net/http"
	"slices"
	"testing"
)

func TestParseAssetRequestBindsRepeatedConditionalHeaders(t *testing.T) {
	ctx := newHandlerTestContext(context.Background(), handlerTestFilename)
	ctx.request.headers = http.Header{
		"If-None-Match":     {`"older"`, `W/"current"`},
		"If-Modified-Since": {"Wed, 21 Oct 2015 07:28:00 GMT"},
	}

	request := parseAssetRequest(ctx)
	if !request.valid {
		t.Fatalf("request parsing failed: %v", request.response)
	}
	if !request.conditions.ifNoneMatchPresent {
		t.Fatal("If-None-Match presence was not preserved")
	}
	assertRepeatedConditionalValues(t, request.conditions)
}

func assertRepeatedConditionalValues(t *testing.T, conditions assetConditionalRequest) {
	t.Helper()
	if want := []string{`"older"`, `W/"current"`}; !slices.Equal(conditions.ifNoneMatch, want) {
		t.Fatalf("If-None-Match values = %#v, want %#v", conditions.ifNoneMatch, want)
	}
	if want := []string{"Wed, 21 Oct 2015 07:28:00 GMT"}; !slices.Equal(conditions.ifModifiedSince, want) {
		t.Fatalf("If-Modified-Since values = %#v, want %#v", conditions.ifModifiedSince, want)
	}
}

func TestParseAssetRequestPreservesEmptyIfNoneMatch(t *testing.T) {
	ctx := newHandlerTestContext(context.Background(), handlerTestFilename)
	ctx.request.headers = http.Header{"If-None-Match": {""}}

	request := parseAssetRequest(ctx)
	if !request.conditions.ifNoneMatchPresent {
		t.Fatal("empty If-None-Match was treated as absent")
	}
	if !slices.Equal(request.conditions.ifNoneMatch, []string{""}) {
		t.Fatalf("empty If-None-Match values = %#v, want one empty value", request.conditions.ifNoneMatch)
	}
}

func TestParseAssetRequestIgnoresConditionalHeaderBindingErrors(t *testing.T) {
	ctx := newHandlerTestContext(context.Background(), handlerTestFilename)
	ctx.request.headerBindErr = http.ErrNotSupported
	ctx.request.headers = http.Header{"If-None-Match": {conditionalRevision}}

	request := parseAssetRequest(ctx)
	if !request.valid {
		t.Fatalf("request parsing failed after header binding error: %v", request.response)
	}
	assertNoBoundConditions(t, request.conditions)
}

func assertNoBoundConditions(t *testing.T, conditions assetConditionalRequest) {
	t.Helper()
	if conditions.ifNoneMatchPresent || len(conditions.ifNoneMatch) != 0 {
		t.Fatalf("conditions were used after binding error: %#v", conditions)
	}
}
