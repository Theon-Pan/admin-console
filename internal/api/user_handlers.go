package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/storage"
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

func (h *handler) getUsersListWithPagination(w http.ResponseWriter, r *http.Request) {
	page := request.QueryIntParam(r, "current", 0)
	pageSize := request.QueryIntParam(r, "pageSize", 0)

	if page < 1 {
		page = 0
	}
	if pageSize < 1 || pageSize > 10000 {
		pageSize = 0
	}

	var queryCriterion storage.UserQueryCriterion
	if err := request.BindQuery(r.URL.Query(), &queryCriterion); err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}
	if queryCriterion.DeptID != nil && *queryCriterion.DeptID == 0 {
		queryCriterion.DeptID = nil
	}

	usersList, err := h.store.UsersByCriterionsContext(r.Context(), &queryCriterion, uint(page), uint(pageSize))
	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("rows", usersList)
	apiResult.SetExtra("total", len(usersList))
	RespondSuccess(w, r, apiResult)
}
