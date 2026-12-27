package handler

import (
	"testing"
)

const conditionalRevision = `"revision"`

type conditionalRequestTest struct {
	headers     map[string]string
	name        string
	request     assetConditionalRequest
	notModified bool
}

func TestAssetConditionalRequestNotModified(t *testing.T) {
	tests := append(conditionalETagTests(), conditionalDateTests()...)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.request.notModified(test.headers); got != test.notModified {
				t.Fatalf("notModified() = %t, want %t", got, test.notModified)
			}
		})
	}
}

func conditionalETagTests() []conditionalRequestTest {
	return []conditionalRequestTest{
		{
			name:        "strong match",
			request:     assetConditionalRequest{ifNoneMatch: []string{conditionalRevision}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: conditionalRevision},
			notModified: true,
		},
		{
			name:        "weak request matches strong response",
			request:     assetConditionalRequest{ifNoneMatch: []string{`W/"revision"`}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: conditionalRevision},
			notModified: true,
		},
		{
			name:        "strong request matches weak response",
			request:     assetConditionalRequest{ifNoneMatch: []string{conditionalRevision}, ifNoneMatchPresent: true},
			headers:     map[string]string{"etag": `W/"revision"`},
			notModified: true,
		},
		{
			name: "list and repeated fields",
			request: assetConditionalRequest{
				ifNoneMatch:        []string{`"older", W/"revision"`, `"newer"`},
				ifNoneMatchPresent: true,
			},
			headers:     map[string]string{handlerETagHeader: conditionalRevision},
			notModified: true,
		},
		{
			name:        "comma in opaque tag",
			request:     assetConditionalRequest{ifNoneMatch: []string{`"release,2026"`}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: `W/"release,2026"`},
			notModified: true,
		},
		{
			name:        "wildcard matches without validator",
			request:     assetConditionalRequest{ifNoneMatch: []string{"*"}, ifNoneMatchPresent: true},
			notModified: true,
		},
		{
			name:        "wildcard mixed with tags is not a wildcard match",
			request:     assetConditionalRequest{ifNoneMatch: []string{`*, "revision"`}, ifNoneMatchPresent: true},
			notModified: false,
		},
		{
			name:        "nonmatching tag",
			request:     assetConditionalRequest{ifNoneMatch: []string{`"other"`}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: conditionalRevision},
			notModified: false,
		},
		{
			name:        "malformed request tag",
			request:     assetConditionalRequest{ifNoneMatch: []string{"revision"}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: conditionalRevision},
			notModified: false,
		},
		{
			name:        "malformed response tag",
			request:     assetConditionalRequest{ifNoneMatch: []string{conditionalRevision}, ifNoneMatchPresent: true},
			headers:     map[string]string{handlerETagHeader: "revision"},
			notModified: false,
		},
	}
}
