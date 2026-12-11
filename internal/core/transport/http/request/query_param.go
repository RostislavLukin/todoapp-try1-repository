package request

import (
	"fmt"
	"net/http"
	"strconv"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

func getIntQueryParam(request *http.Request, key string) (*int, error) {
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
	const (
		limitQueryParam  = "limit"
		offsetQueryParam = "offset"
	)
	limit, err := getIntQueryParam(request, limitQueryParam)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"get 'limit' query param: %w",
			err,
		)
	}

	offset, err := getIntQueryParam(request, offsetQueryParam)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"get 'offset' query param: %w",
			err,
		)
	}

	return limit, offset, nil
}
