package request

import (
	"fmt"
	"net/http"
	"strconv"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

const (
	limitQueryParam  = "limit"
	offsetQueryParam = "offset"
)

func GetIntQueryParam(request *http.Request, key string) (*int, error) {
	strParam := request.URL.Query().Get(key)

	if strParam == "" {
		return nil, nil
	}

	intParam, err := strconv.Atoi(strParam)

	if err != nil {
		return nil, fmt.Errorf(
			"value=%s by key=%s must be integer: %w",
			strParam,
			key,
			errorsgo.ErrInvalidArgument,
		)
	}

	return &intParam, nil
}

func GetLimitOffsetQueryParam(request *http.Request) (*int, *int, error) {

	limit, err := GetIntQueryParam(request, limitQueryParam)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"get 'limit' query param: %w",
			err,
		)
	}

	offset, err := GetIntQueryParam(request, offsetQueryParam)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"get 'offset' query param: %w",
			err,
		)
	}

	return limit, offset, nil
}
