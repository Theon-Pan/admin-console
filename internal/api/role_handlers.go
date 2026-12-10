package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/storage"
	"net/http"
)

func (h *handler) getRoleListWithPagination(w http.ResponseWriter, r *http.Request) {
	page := request.QueryIntParam(r, "current", 0)
	pageSize := request.QueryIntParam(r, "pageSize", 0)

	if page < 0 || pageSize < 0 || pageSize < 10000 {
		page = 0
		pageSize = 0
	}

	var queryCriterion storage.RoleQueryCriterion
	if err := request.BindQuery(r.URL.Query(), &queryCriterion); err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	roleList, err := h.store.RolesByCriterionsContext(r.Context(), &queryCriterion, uint(page), uint(pageSize))
	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("rows", roleList)
	apiResult.SetExtra("total", len(roleList))
	RespondSuccess(w, r, apiResult)
}
