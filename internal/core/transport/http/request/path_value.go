package request

import (
	"fmt"
	"net/http"
	"strconv"
	errorsgo "todoapp-try1/internal/core/errors.go"
)

func GetIntPathValue(r *http.Request, key string) (int, error) {
	value := r.PathValue(key)

	if value == "" {
		return 0, fmt.Errorf(
			"no key=%s in path values: %w",
			key,
			errorsgo.ErrInvalidArgument,
		)
	}

	intPathValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf(
			"path value=%s by key=%s not a valid integer: %v: %w",
			value,
			key,
			err,
			errorsgo.ErrInvalidArgument,
		)
	}

	return intPathValue, nil
}
