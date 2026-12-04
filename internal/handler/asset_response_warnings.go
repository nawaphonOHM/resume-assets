package handler

import "context"

const (
	assetHeaderConflictWarning = "asset metadata header conflicts with storage header"
	assetUnknownLengthWarning  = "asset metadata content length ignored because storage length is unknown"
)

type assetHeaderResponseContext struct {
	warn     func(context.Context, string, ...any)
	ctx      context.Context
	filename string
}

func (r assetHeaderResponseContext) warnConflict(name, source, metadataValue, storageValue string) {
	r.warnHeader(
		assetHeaderConflictWarning,
		name,
		source,
		"metadata_value", metadataValue,
		"storage_value", storageValue,
	)
}

func (r assetHeaderResponseContext) warnUnknownContentLength(name string) {
	r.warnHeader(assetUnknownLengthWarning, name, "storage")
}

func (r assetHeaderResponseContext) warnHeader(message, name, source string, additionalAttributes ...any) {
	if r.warn == nil {
		return
	}
	attributes := []any{"filename", r.filename, "header", name, "source", source}
	attributes = append(attributes, additionalAttributes...)
	r.warn(r.ctx, message, attributes...)
}
