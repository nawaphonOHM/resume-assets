package handler

import (
	"reflect"
	"testing"
)

func TestNewAssetHeader(t *testing.T) {
	tests := []struct {
		want assetHeader
		name string
	}{
		{name: "ETag", want: ETag("")},
		{name: "eTaG", want: ETag("")},
		{name: "Content-Length", want: ContentLength("")},
		{name: "Last-Modified", want: LastModified("")},
		{name: "X-Custom", want: genericHeader("")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := newAssetHeader(test.name, "")
			if reflect.TypeOf(got) != reflect.TypeOf(test.want) {
				t.Fatalf("newAssetHeader(%q) type = %T, want %T", test.name, got, test.want)
			}
		})
	}
}
