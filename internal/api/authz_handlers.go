package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"log/slog"
	"net/http"
)

func (h *handler) getInfo(w http.ResponseWriter, r *http.Request) {
	if request.IsAuthenticated(r) == false {
		slog.Warn("Cannot get the login user's info due to not authenticated yet")
		return
	}

	loginUser, err := request.GetLoginUser(r)
	if err != nil {
		slog.Warn("Cannot find the login user")
		return
	}

	permissions, err := h.store.GetMenuPermission(loginUser.UserID)
	if err != nil {
		errorMessage := locale.NewLocalizedError("error.api.internal_server_error").Translate(request.GetLocale(r))
		apiResult := response.NewErrorResultWithMessage(errorMessage)
		apiResult.SetError(&err)
		response.JSON(w, r, apiResult)
	}

	successMessage := locale.NewLocalizedError("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("permissions", permissions)
	response.JSON(w, r, apiResult)
}
