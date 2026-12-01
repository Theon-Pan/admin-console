package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"net/http"
)

func (h *handler) getDepartmentsTree(w http.ResponseWriter, r *http.Request) {
	departmentsTree, err := h.store.GetDepartmentTreeSelectContext(r.Context())

	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("data", departmentsTree)
	RespondSuccess(w, r, apiResult)
}
