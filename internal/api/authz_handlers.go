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

	var permissions []string
	// If User is admin, then he has full permissions.
	if loginUser.UserDetail.IsAdmin {
		permissions = append(permissions, "*:*:*")
	} else {
		permissions, err = h.store.GetPermissionsByUserIdContext(r.Context(), loginUser.UserID)
		if err != nil {
			RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
			return
		}
	}

	roles, err := h.store.GetRolesByUserId(loginUser.UserID)
	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("permissions", permissions)
	apiResult.SetExtra("roles", roles)
	apiResult.SetExtra("user", loginUser.UserDetail)
	RespondSuccess(w, r, apiResult)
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

	var routers model.Routers
	if loginUser.UserDetail.IsAdmin {
		routers, err = h.store.GetAllAvailableRoutersContext(r.Context())
	} else {
		routers, err = h.store.GetRouterListByUserIdContext(r.Context(), loginUser.UserID)
	}

	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("data", routers)
	RespondSuccess(w, r, apiResult)
}
