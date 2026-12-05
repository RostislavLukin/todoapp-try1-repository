package userstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/response"
	"todoapp-try1/internal/core/transport/http/utils"
)

type GetUserResponse UserResponse

func (h *UsersHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	// get user by id
	// id in path value /users/{id}

	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	userID, err := utils.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed get userID path value",
			err,
		)
		return
	}

	user, err := h.usersService.GetUser(r.Context(), userID)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed get user",
			err,
		)
		return
	}

	response := GetUserResponse(dtoFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusOK)
}
