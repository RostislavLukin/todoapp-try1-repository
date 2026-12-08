package request

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type Validateble interface {
	Validate() error
}

func DecodeAndValidateRequest(r *http.Request, dest any) error {

	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("decode request body: %w", err)
	}

	value, ok := dest.(Validateble)
	if ok {

		if err := value.Validate(); err != nil {
			return fmt.Errorf(
				"validate user patch: %w",
				err,
			)
		}

	} else {

		if err := validate.Struct(dest); err != nil {
			return err
		}

	}
	return nil
}
