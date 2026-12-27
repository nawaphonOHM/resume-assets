package handler

import (
	"context"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

type assetRequest struct {
	response   rest.Response
	ctx        context.Context
	criteria   *string
	filename   string
	conditions assetConditionalRequest
	valid      bool
}

type assetRequestHeaderValues struct {
	IfNoneMatch     []string `header:"If-None-Match"`
	IfModifiedSince []string `header:"If-Modified-Since"`
}

func parseAssetRequest(c rest.Context) assetRequest {
	ctx := requestContext(c)
	filename := requestFilename(c)
	if !validFilename(filename) {
		return assetRequest{
			ctx: ctx, response: rest.BadRequest(codeInvalidName, "filename must be a single path segment"),
		}
	}
	criteria, err := requestAssetCriteria(c)
	if err != nil {
		return assetRequest{
			ctx: ctx,
			response: rest.BadRequest(
				codeInvalidCriteria,
				"asset criteria must be one URL-encoded JSON object",
			),
		}
	}
	return assetRequest{
		ctx:        ctx,
		filename:   filename,
		criteria:   criteria,
		conditions: requestAssetConditions(c),
		valid:      true,
	}
}

func requestAssetConditions(c rest.Context) assetConditionalRequest {
	if c == nil {
		return assetConditionalRequest{}
	}
	var headers assetRequestHeaderValues
	if err := c.ShouldBindHeader(&headers); err != nil {
		return assetConditionalRequest{}
	}
	return assetConditionalRequest{
		ifNoneMatch:        append([]string(nil), headers.IfNoneMatch...),
		ifNoneMatchPresent: headers.IfNoneMatch != nil,
		ifModifiedSince:    append([]string(nil), headers.IfModifiedSince...),
	}
}

func requestFilename(c rest.Context) string {
	if c == nil {
		return ""
	}
	return c.Param("filename")
}

func validFilename(filename string) bool {
	return filename != "" && !isDotSegment(filename) && !strings.ContainsAny(filename, "/\x00")
}

func isDotSegment(filename string) bool {
	return filename == "." || filename == ".."
}

func requestContext(c rest.Context) context.Context {
	if c != nil && c.Context() != nil {
		return c.Context()
	}
	return context.Background()
}
