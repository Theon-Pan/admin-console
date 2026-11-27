package api // import "admin-console/internal/api"
import (
	"admin-console/internal/http/request"
	"admin-console/internal/http/response"
	"admin-console/internal/locale"
	"admin-console/internal/model"
	"admin-console/internal/utils"
	json_parser "encoding/json"
	"log/slog"
	"net/http"
	"time"
)

func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	var loginRequest model.LoginRequest

	// Decode the json data in request body.
	if err := json_parser.NewDecoder(r.Body).Decode(&loginRequest); err != nil {
		response.JSONBadRequest(w, r, err)
		return
	}

	ip := request.ClientIP(r)
	userAgent := r.UserAgent()

	loginInfoRequest := &model.LoginInfoCreationRequest{
		Username: loginRequest.Username,
	}
	if ip != "" {
		loginInfoRequest.IP = &ip
	}
	loginInfoRequest.Browser = &userAgent

	// Check captcha code.
	matched, err := h.store.VerifyCaptchaCode(r.Context(), loginRequest.Uuid, loginRequest.Code)
	if err != nil {
		RespondInternalServerError(w, r, "error.api.invalid_captcha_code", &err)
		return
	}
	if !matched {
		errorMessage := RespondInternalServerError(w, r, "error.api.invalid_captcha_code", nil)
		// Recording login information asynchronously.
		login_at := time.Now().UTC()
		loginInfoRequest.Status = model.LoginFailed
		loginInfoRequest.Message = &errorMessage
		loginInfoRequest.LoginAt = &login_at
		h.EnqueueJob(loginInfoRequest)
		return
	}

	// Check password.
	if err := h.store.CheckPassword(loginRequest.Username, loginRequest.Password); err != nil {
		errorMessage := RespondInternalServerError(w, r, "error.api.incorrect_username_or_password", &err)
		// Recording login information asynchronously.
		login_at := time.Now().UTC()
		loginInfoRequest.Status = model.LoginFailed
		loginInfoRequest.Message = &errorMessage
		loginInfoRequest.LoginAt = &login_at
		h.EnqueueJob(loginInfoRequest)
		return
	}

	// Retrieve the user detail info.
	user, err := h.store.UserByUsername(loginRequest.Username)
	if err != nil {
		RespondInternalServerError(w, r, "error.api.incorrect_username_or_password", &err)
		return
	}

	if user == nil {
		RespondInternalServerError(w, r, "error.api.incorrect_username_or_password", nil)
		return
	}

	loginInfoRequest.UserID = user.UserID

	// Generate a token.
	uuid := utils.UUIDNewString()

	// Save login user info for verification in future.
	loginUser := model.NewLoginUser(user, uuid)
	if err := h.store.StoreLoginUser(r.Context(), loginUser); err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	tokenClaims := utils.TokenClaims{
		UUID: uuid,
	}

	token, err := utils.GenerateToken(tokenClaims)
	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	tokenClaimsForValidation, err := utils.ValidateToken(token)
	if err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
		return
	}

	slog.Debug("The token including:",
		slog.String("user_id", tokenClaimsForValidation.UserID),
		slog.String("username", tokenClaimsForValidation.UserName),
		slog.String("uuid", tokenClaimsForValidation.UUID),
		slog.String("Subject", tokenClaimsForValidation.Subject),
		slog.String("Issuer", tokenClaimsForValidation.Issuer),
		slog.String("ID", tokenClaimsForValidation.ID))

	successMessage := locale.NewLocalizedMessage("api.login.success").Translate(request.GetLocale(r))
	// Recording login information asynchronously.
	login_at := time.Now().UTC()
	loginInfoRequest.Status = model.LoginSuccess
	loginInfoRequest.Message = &successMessage
	loginInfoRequest.LoginAt = &login_at
	go h.EnqueueJob(loginInfoRequest)

	apiResult := response.NewSucceesResultWithMessage(successMessage)
	apiResult.SetExtra("token", token)
	RespondSuccess(w, r, apiResult)
}

func (h *handler) Logout(w http.ResponseWriter, r *http.Request) {
	if request.IsAuthenticated(r) == false {
		slog.Warn("Cannot logout due to not authenticated yet")
		return
	}
	loginUser, err := request.GetLoginUser(r)
	if err != nil {
		slog.Warn("Cannot find the login user")
		return
	}

	ip := request.ClientIP(r)
	userAgent := r.UserAgent()

	loginInfoRequest := &model.LoginInfoCreationRequest{
		Username: loginUser.Username,
	}
	if ip != "" {
		loginInfoRequest.IP = &ip
	}
	loginInfoRequest.Browser = &userAgent

	// Remove the login user
	if err = h.store.RemoveLoginUser(r.Context(), loginUser); err != nil {
		RespondInternalServerError(w, r, "error.api.internal_server_error", &err)
	}

	// Recording logout infor asynchronously.
	at := time.Now().UTC()
	successMessage := locale.NewLocalizedMessage("api.logout.success").Translate(request.GetLocale(r))
	loginInfoRequest.LoginAt = &at
	loginInfoRequest.Message = &successMessage
	loginInfoRequest.Status = model.LoginSuccess
	go h.EnqueueJob(loginInfoRequest)

	apiResult := response.NewErrorResultWithMessage(successMessage)
	RespondSuccess(w, r, apiResult)
}
