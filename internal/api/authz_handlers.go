package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/model"
	"log/slog"
	"net/http"
)

func (h *handler) getInfo(w http.ResponseWriter, r *http.Request) {
	loginUser, err := h.GetLoginUser(r)
	if err != nil {
		slog.Warn("Check authentication failed",
			slog.Any("error", err),
		)
		return
	}

	permissions, err := h.store.GetPermissionsByUserId(loginUser.UserID)
	if err != nil {
		errorMessage := locale.NewLocalizedError("error.api.internal_server_error").Translate(request.GetLocale(r))
		apiResult := response.NewErrorResultWithMessage(errorMessage)
		apiResult.SetError(&err)
		response.JSON(w, r, apiResult)
	}

	roles, err := h.store.GetRolesByUserId(loginUser.UserID)
	if err != nil {
		errorMessage := locale.NewLocalizedError("error.api.internal_server_error").Translate(request.GetLocale(r))
		apiResult := response.NewErrorResultWithMessage(errorMessage)
		apiResult.SetError(&err)
		response.JSON(w, r, apiResult)
	}

	successMessage := locale.NewLocalizedError("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("permissions", permissions)
	apiResult.SetExtra("roles", roles)
	apiResult.SetExtra("user", loginUser.UserDetail)
	response.JSON(w, r, apiResult)
}

func (h *handler) getRouters(w http.ResponseWriter, r *http.Request) {
	var err error
	loginUser, err := h.GetLoginUser(r)
	if err != nil {
		slog.Warn("Check authentication failed",
			slog.Any("error", err),
		)
		return
	}

	var routers []model.Router
	if loginUser.UserDetail.IsAdmin {
		routers, err = h.store.GetAllAvailableRoutersContext(r.Context())
	} else {
		routers, err = h.store.GetRouterListByUserIdContext(r.Context(), loginUser.UserID)
	}

	if err != nil {
		errorMessage := locale.NewLocalizedError("error.api.internal_server_error").Translate(request.GetLocale(r))
		apiResult := response.NewErrorResultWithMessage(errorMessage)
		apiResult.SetError(&err)
		response.JSON(w, r, apiResult)
	}

	successMessage := locale.NewLocalizedError("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("data", routers)
	response.JSON(w, r, apiResult)
}
