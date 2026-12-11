package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/model"
	"admin-console/internal/storage"
	"admin-console/internal/worker"
	"fmt"
	"log/slog"
	"net/http"
)

type handler struct {
	store *storage.Storage
	pool  *worker.Pool
}

// NewHandler returns a http.Handler that handles API calls.
// The returned handler expects the base path to be stripped from the request URL.
func NewHandler(store *storage.Storage, pool *worker.Pool) http.Handler {
	handler := &handler{store: store, pool: pool}
	middleware := newMiddleware(store)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/captchaImage", handler.captchaImg)
	mux.HandleFunc("POST /api/login", handler.Login)
	mux.HandleFunc("GET /api/logout", handler.Logout)
	mux.HandleFunc("GET /api/getInfo", handler.getInfo)
	mux.HandleFunc("GET /api/getRouters", handler.getRouters)
	mux.HandleFunc("GET /api/system/user/deptTree", handler.getDepartmentsTree)
	mux.HandleFunc("GET /api/system/user/list", handler.getUsersListWithPagination)
	mux.HandleFunc("GET /api/system/role/list", handler.getRoleListWithPagination)
	mux.HandleFunc("GET /api/system/post/list", handler.getPostListWithPagination)

	return middleware.withCORSHeaders(middleware.validateJWTokenAuth(mux))
}

// RespondError returns HTTP response with error
func RespondError(w http.ResponseWriter, r *http.Request, msgLocaleId string, err *error) string {
	errorMessage := locale.NewLocalizedMessage(msgLocaleId).Translate(request.GetLocale(r))
	apiResult := response.NewErrorResultWithMessage(errorMessage)
	if err != nil {
		apiResult.SetError(err)
	}
	response.JSON(w, r, apiResult)

	return errorMessage
}

// RespondInternalServerError returns HTTP response with InternalServerError.
func RespondInternalServerError(w http.ResponseWriter, r *http.Request, err *error) string {
	return RespondError(w, r, "error.api.internal_server_error", err)
}

// RespondSuccess returns HTTP response with success status.
func RespondSuccess(w http.ResponseWriter, r *http.Request, apiResult *response.ApiResult) {
	if apiResult == nil {
		successMessage := locale.NewLocalizedMessage("api.common.success").Translate(request.GetLocale(r))
		apiResult = response.NewSucceesResultWithMessage(successMessage)
	}
	response.JSON(w, r, apiResult)
}

// EnqueueJob put a request to the pool to do the job according to the type of the request.
func (h *handler) EnqueueJob(jobRequest any) {
	if jobRequest == nil {
		slog.Warn("Cannot enqueue job: nil request")
		return
	}
	var job model.Job
	switch request := jobRequest.(type) {
	case *model.LoginInfoCreationRequest:
		job.Type = model.JobTypeRecordLogin
		job.UserID = request.UserID
	case *model.MockJobRequest:
		job.Type = model.JobTypeMock
	default:
		slog.Warn("Cannot enqueue job: unsupported request type",
			slog.String("type", fmt.Sprintf("%T", jobRequest)))
		return
	}
	job.JobArg = &jobRequest
	h.pool.Push(model.JobList{job})
}

// GetLoginUser checks if the request is authenticated and retrieve LoginUser.
func (h *handler) GetLoginUser(r *http.Request) (loginUser *model.LoginUser, err error) {
	if request.IsAuthenticated(r) == false {
		return nil, fmt.Errorf("Cannot get the login user's info due to not authenticated yet")
	}

	loginUser, err = request.GetLoginUser(r)
	if err != nil {
		slog.Warn("Cannot find the login user")
		return nil, err
	}

	return loginUser, nil
}
