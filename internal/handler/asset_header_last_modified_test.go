package handler

import "testing"

const (
	lastModifiedTestHTTPDate = "Thu, 08 Oct 2026 18:25:30 GMT"
	lastModifiedTestCompact  = "2026-10-08T18:25:30+0000"
)

func TestLastModified(t *testing.T) {
	tests := map[string]struct {
		value LastModified
		valid bool
		equal bool
	}{
		"database and HTTP formats are equivalent": {value: lastModifiedTestCompact, valid: true, equal: true},
		"RFC 3339 format":                          {value: "2026-10-08T18:25:30+00:00", valid: true, equal: true},
		"RFC 850 format": {
			value: "Thursday, 08-Oct-26 18:25:30 GMT",
			valid: true,
			equal: true,
		},
		"ANSI C format":     {value: "Thu Oct  8 18:25:30 2026", valid: true, equal: true},
		"different instant": {value: "2026-10-08T18:25:31+0000", valid: true},
		"unparseable":       {value: "not a date"},
		"control character": {value: LastModified(lastModifiedTestCompact + "\r")},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			expected := assetHeaderExpectation{valid: test.valid, equal: test.equal}
			assertAssetHeader(t, test.value, expected, lastModifiedTestHTTPDate)
		})
	}
}
