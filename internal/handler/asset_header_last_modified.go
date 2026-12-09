package handler

import (
	"net/http"
	"time"
)

var lastModifiedLayouts = []string{time.RFC3339, "2006-01-02T15:04:05-0700"}

type LastModified string

func (l LastModified) validate() bool {
	_, ok := parseHeaderTime(string(l))
	return ok && validHeaderValue(string(l))
}

func (l LastModified) equals(other string) bool {
	modified, modifiedOK := parseHeaderTime(string(l))
	otherModified, otherOK := parseHeaderTime(other)
	return modifiedOK && otherOK && modified.Equal(otherModified)
}

func parseHeaderTime(value string) (time.Time, bool) {
	modified, err := http.ParseTime(value)
	if err == nil {
		return modified, true
	}
	return parseNonHTTPHeaderTime(value)
}

func parseNonHTTPHeaderTime(value string) (time.Time, bool) {
	for _, layout := range lastModifiedLayouts {
		modified, err := time.Parse(layout, value)
		if err == nil {
			return modified, true
		}
	}
	return time.Time{}, false
}
