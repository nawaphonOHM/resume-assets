package handler

import (
	"net/http"
	"strings"
	"time"
)

type assetConditionalRequest struct {
	ifNoneMatch        []string
	ifModifiedSince    []string
	ifNoneMatchPresent bool
}

func (r assetConditionalRequest) notModified(headers map[string]string) bool {
	if r.ifNoneMatchPresent {
		return r.ifNoneMatchMatches(headers)
	}
	return r.ifModifiedSinceMatches(headers)
}

func (r assetConditionalRequest) ifNoneMatchMatches(headers map[string]string) bool {
	if isAssetWildcard(r.ifNoneMatch) {
		return true
	}
	responseTag, valid := assetResponseEntityTag(headers)
	return valid && matchAssetEntityTagFields(r.ifNoneMatch, responseTag)
}

func isAssetWildcard(values []string) bool {
	return len(values) == 1 && strings.Trim(values[0], " \t") == "*"
}

func assetResponseEntityTag(headers map[string]string) (assetEntityTag, bool) {
	responseValue, ok := assetResponseHeader(headers, "ETag")
	if !ok {
		return assetEntityTag{}, false
	}
	responseTag, valid := parseAssetEntityTag(responseValue)
	return responseTag, valid && !responseTag.star
}

func matchAssetEntityTagFields(values []string, responseTag assetEntityTag) bool {
	for _, value := range values {
		if matchAssetEntityTagList(value, responseTag) {
			return true
		}
	}
	return false
}

func (r assetConditionalRequest) ifModifiedSinceMatches(headers map[string]string) bool {
	if len(r.ifModifiedSince) != 1 {
		return false
	}
	modifiedSince, err := http.ParseTime(strings.Trim(r.ifModifiedSince[0], " \t"))
	return err == nil && assetLastModifiedBefore(headers, modifiedSince)
}

func assetLastModifiedBefore(headers map[string]string, modifiedSince time.Time) bool {
	lastModifiedValue, ok := assetResponseHeader(headers, "Last-Modified")
	if !ok {
		return false
	}
	lastModified, err := http.ParseTime(strings.Trim(lastModifiedValue, " \t"))
	return err == nil && lastModified.Unix() <= modifiedSince.Unix()
}

func assetResponseHeader(headers map[string]string, name string) (string, bool) {
	for headerName, value := range headers {
		if strings.EqualFold(headerName, name) {
			return value, true
		}
	}
	return "", false
}
