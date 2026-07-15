package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"flowchestra/internal/platform/apperror"
)

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"reason,omitempty"`
}

type Mapper func(err error) (status int, body ErrorBody, handled bool)

func WriteError(w http.ResponseWriter, err error, mappers ...Mapper) {
	status := http.StatusInternalServerError
	body := ErrorBody{Message: "internal server error", Code: "INTERNAL_ERROR"}

	for _, mapper := range mappers {
		if mappedStatus, mappedBody, handled := mapper(err); handled {
			status = mappedStatus
			body = mappedBody
			break
		}
	}

	if body.Code == "INTERNAL_ERROR" {
		var appErr *apperror.Error
		if errors.As(err, &appErr) {
			body.Code = string(appErr.Code)
			body.Message = appErr.Message
			status = http.StatusBadRequest
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
