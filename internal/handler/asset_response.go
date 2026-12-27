package handler

import (
	"net/http"

	"github.com/nawaphonOHM/resume-assets/internal/domain"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
	"github.com/nawaphonOHM/whatever/v3/pkg/rest"
)

func buildAssetResponse(
	request assetRequest,
	asset *domain.StaticAsset,
	document *domain.AssetDocument,
) rest.Response {
	if !hasAssetBody(asset) {
		return rest.InternalServerError(codeInternalError, "the server failed to serve the requested asset")
	}
	headers := assetResponseHeaders(
		assetHeaderResponseContext{ctx: request.ctx, filename: request.filename, warn: logging.WarnContext},
		asset,
		document,
	)
	if request.conditions.notModified(headers) {
		closeAssetStream(request.ctx, asset)
		return withAssetHeaders(bodylessResponse(http.StatusNotModified), notModifiedResponseHeaders(headers))
	}
	return withAssetHeaders(rest.Stream(http.StatusOK, asset.Body), headers)
}
