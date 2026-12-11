package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/storage"
	"net/http"
)

func (h *handler) getPostListWithPagination(w http.ResponseWriter, r *http.Request) {
	pagination := request.QueryPaginationInfo(r)
	var page, pageSize uint
	if pagination == nil {
		page = 0
		pageSize = 0
	} else {
		page = pagination.Page
		pageSize = pagination.PageSize
	}

	var queryCriterion storage.PostQueryCriterion

	if err := request.BindQuery(r.URL.Query(), &queryCriterion); err != nil {
		RespondInternalServerError(w, r, &err)
		return
	}

	postList, err := h.store.PostsByCriterionsContext(r.Context(), &queryCriterion, uint(page), uint(pageSize))
	if err != nil {
		RespondInternalServerError(w, r, &err)
		return
	}

	successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("rows", postList)
	apiResult.SetExtra("total", len(postList))
	RespondSuccess(w, r, apiResult)
}
