package userstransporthttp

import (
	"net/http"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/response"
	"todoapp-try1/internal/core/transport/http/utils"
)

type GetUsersResponse []UserResponse

func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {

	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	limit, offset, err := utils.GetLimitOffsetQueryParam(r)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get limit/offset query params",
			err,
		)
		return
	}

	users, err := h.usersService.GetUsers(
		r.Context(),
		limit,
		offset,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get users",
			err,
		)
		return
	}

	response := GetUsersResponse(
		usersResponseFromDomains(
			users,
		),
	)

	responseHandler.JSONResponse(
		response,
		http.StatusOK,
	)

}
