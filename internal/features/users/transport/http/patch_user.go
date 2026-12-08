package userstransporthttp

import (
	"fmt"
	"net/http"
	"regexp"
	"todoapp-try1/internal/core/domain"
	errorsgo "todoapp-try1/internal/core/errors.go"
	"todoapp-try1/internal/core/logger"
	"todoapp-try1/internal/core/transport/http/request"
	"todoapp-try1/internal/core/transport/http/response"
	"todoapp-try1/internal/core/transport/http/types"
	"todoapp-try1/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	FullName    types.Nullable[string] `json:"full_name"`
	PhoneNumber types.Nullable[string] `json:"phone_number"`
}

func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	responseHandler := response.NewHTTPResponseHandler(rw, log)

	userID, err := utils.GetIntPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(
			"failed get userID path value: %w",
			err,
		)
		return
	}

	user, err := h.usersService.GetUser(r.Context(), userID)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to get user: %w",
			err,
		)
		return
	}

	var req PatchUserRequest

	if err := request.DecodeAndValidateRequest(r, &req); err != nil {
		responseHandler.ErrorResponse(
			"failed decode or validate request: %w",
			err,
		)
		return
	}

	userPatch := userPatchFromRequest(req)

	if err := user.ApplyPatch(userPatch); err != nil {
		responseHandler.ErrorResponse(
			"failed to aplly user patch",
			err,
		)
		return
	}
	patchedUser, err := h.usersService.PatchUser(r.Context(), userID, user)

	if err != nil {
		responseHandler.ErrorResponse(
			"failed to patch user",
			err,
		)
		return
	}

	responseHandler.JSONResponse(
		patchedUser,
		http.StatusOK,
	)
}

func userPatchFromRequest(p PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		p.FullName.Nullable,
		p.PhoneNumber.Nullable,
	)
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set && r.FullName.Value == nil {
		return fmt.Errorf(
			"'FullName' can't be null: %w",
			errorsgo.ErrInvalidArgument,
		)
	}

	if r.FullName.Set {
		fullNameLength := len(*r.FullName.Value)

		if fullNameLength < 3 || fullNameLength > 100 {
			return fmt.Errorf(
				"'fullName' length=%d must be between 3 and 100 symbols: %w",
				fullNameLength,
				errorsgo.ErrInvalidArgument,
			)
		}

	}

	if r.PhoneNumber.Set && r.PhoneNumber.Value != nil {
		phoneNumberLength := len(*r.PhoneNumber.Value)

		if phoneNumberLength < 10 || phoneNumberLength > 15 {
			return fmt.Errorf(
				"'phoneNumber' length=%d must be between 10 and 15 symbols: %w",
				phoneNumberLength,
				errorsgo.ErrInvalidArgument,
			)
		}

		re := regexp.MustCompile(`^\+[0-9]+$`)
		if !re.MatchString(*r.PhoneNumber.Value) {
			return fmt.Errorf(
				"invalid 'phoneNumber' format: %w",
				errorsgo.ErrInvalidArgument,
			)
		}
	}

	return nil
}
