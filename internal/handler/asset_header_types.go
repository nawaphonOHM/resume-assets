package handler

import (
	"strconv"
	"strings"
)

type assetHeader interface {
	validate() bool
	equals(string) bool
}

func newAssetHeader(name, value string) assetHeader {
	switch strings.ToLower(name) {
	case "etag":
		return ETag(value)
	default:
		return newNonETagAssetHeader(strings.ToLower(name), value)
	}
}

func newNonETagAssetHeader(name, value string) assetHeader {
	switch name {
	case "content-length":
		return ContentLength(value)
	default:
		return newLastModifiedOrGenericHeader(name, value)
	}
}

func newLastModifiedOrGenericHeader(name, value string) assetHeader {
	if name == "last-modified" {
		return LastModified(value)
	}
	return genericHeader(value)
}

type ETag string

func (e ETag) validate() bool {
	return validHeaderValue(string(e))
}

func (e ETag) equals(other string) bool {
	return string(e) == other
}

type ContentLength string

func (c ContentLength) validate() bool {
	return validHeaderValue(string(c)) && validContentLength(string(c))
}

func (c ContentLength) equals(other string) bool {
	left, leftErr := strconv.ParseInt(string(c), decimalBase, headerIntegerBitSize)
	right, rightErr := strconv.ParseInt(other, decimalBase, headerIntegerBitSize)
	return leftErr == nil && rightErr == nil && left == right
}

type genericHeader string

func (g genericHeader) validate() bool {
	return validHeaderValue(string(g))
}

func (g genericHeader) equals(other string) bool {
	return string(g) == other
}
