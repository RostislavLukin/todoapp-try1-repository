package userstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	id, err := request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			"failed get userID path value",
			err,
		)
		return
	}

	if err := h.usersService.DeleteUser(r.Context(), id); err != nil {
		responseHandler.ErrorResponse("failed delete user", err)
		return
	}

	responseHandler.NoContentResponse()
}
