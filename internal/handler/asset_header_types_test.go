package handler

import (
	"testing"
)

const headerTypesTestContentLengthFour = "4"

type assetHeaderExpectation struct {
	valid bool
	equal bool
}

func TestETag(t *testing.T) {
	tests := []struct {
		name  string
		value ETag
		other string
		valid bool
		equal bool
	}{
		{name: "exact match", value: `"abc"`, other: `"abc"`, valid: true, equal: true},
		{name: "different formatting", value: `"abc"`, other: "abc", valid: true},
		{name: "control character", value: ETag("bad\rvalue"), other: "badvalue"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAssetHeader(t, test.value, assetHeaderExpectation{valid: test.valid, equal: test.equal}, test.other)
		})
	}
}

func TestContentLength(t *testing.T) {
	tests := []struct {
		name  string
		value ContentLength
		other string
		valid bool
		equal bool
	}{
		{
			name:  "decimal",
			value: headerTypesTestContentLengthFour,
			other: headerTypesTestContentLengthFour,
			valid: true,
			equal: true,
		},
		{name: "leading zeroes", value: "0004", other: headerTypesTestContentLengthFour, valid: true, equal: true},
		{name: "different numbers", value: headerTypesTestContentLengthFour, other: "5", valid: true},
		{name: "negative", value: "-1", other: "-2"},
		{name: "empty", value: "", other: ""},
		{name: "non numeric", value: "abc", other: "abc"},
		{name: "control character", value: "4\r", other: "4\r"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAssetHeader(t, test.value, assetHeaderExpectation{valid: test.valid, equal: test.equal}, test.other)
		})
	}
}

func TestGenericHeader(t *testing.T) {
	tests := []struct {
		name  string
		value genericHeader
		other string
		valid bool
		equal bool
	}{
		{name: "exact match", value: "ordinary value", other: "ordinary value", valid: true, equal: true},
		{name: "different value", value: "ordinary value", other: "different value", valid: true},
		{name: "control character", value: "bad\nvalue", other: "badvalue"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAssetHeader(t, test.value, assetHeaderExpectation{valid: test.valid, equal: test.equal}, test.other)
		})
	}
}

func assertAssetHeader(t *testing.T, header assetHeader, expected assetHeaderExpectation, other string) {
	t.Helper()
	if got := header.validate(); got != expected.valid {
		t.Errorf("validate() = %t, want %t", got, expected.valid)
	}
	if got := header.equals(other); got != expected.equal {
		t.Errorf("equals(%q) = %t, want %t", other, got, expected.equal)
	}
}
