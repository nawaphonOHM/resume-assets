package handler

import (
	"errors"
	"net/http"
)

func (c *handlerTestContext) ShouldBindHeader(target any) error {
	headers, ok := target.(*assetRequestHeaderValues)
	if !ok {
		return errors.New("header binding target must contain asset request headers")
	}
	return copyTestHeaders(headers, c.request)
}

func copyTestHeaders(headers *assetRequestHeaderValues, request *handlerTestRequest) error {
	if request == nil {
		return nil
	}
	if request.headerBindErr != nil {
		return request.headerBindErr
	}
	headers.IfNoneMatch = copyTestHeaderValues(request.headers, "If-None-Match")
	headers.IfModifiedSince = copyTestHeaderValues(request.headers, "If-Modified-Since")
	return nil
}

func copyTestHeaderValues(headers http.Header, name string) []string {
	values, present := headers[http.CanonicalHeaderKey(name)]
	if !present {
		return nil
	}
	return append(make([]string, 0, len(values)), values...)
}
