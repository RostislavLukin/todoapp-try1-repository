package userstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required=true,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
}

type CreateUserResponse UserResponse

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	log := logger.FromContext(r.Context())

	responseHandler := response.NewHTTPResponseHandler(rw, log)

	if err := request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(
			"decode and validate HTTP request",
			err,
		)
		return
	}
	// пофиксить отсутствие записи статус кода в response writer
	// а так же пофиксить неверный стату код в ответе клиенту
	userDomain := domainFromDTO(req)

	userDomain, err := h.usersService.CreateUser(r.Context(), userDomain)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed create user",
			err,
		)
		return
	}

	response := CreateUserResponse(dtoFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)

}
