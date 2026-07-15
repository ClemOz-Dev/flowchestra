package http

import (
	"errors"
	"net/http"

	"flowchestra/internal/auth/domain"
	"flowchestra/internal/platform/apperror"
	"flowchestra/internal/platform/http/response"
)

func mapAuthError(err error) (int, response.ErrorBody, bool) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		return 0, response.ErrorBody{}, false
	}

	body := response.ErrorBody{
		Code:    string(appErr.Code),
		Message: appErr.Message,
	}

	var blocked *domain.BlockedError
	if errors.As(err, &blocked) {
		body.Reason = blocked.Workflow.BlockingReason()
		body.Code = string(blocked.AppError.Code)
		body.Message = blocked.AppError.Message
	}

	return mapStatus(appErr.Code), body, true
}

func mapStatus(code apperror.Code) int {
	switch code {
	case domain.CodeEmailAlreadyUsed:
		return http.StatusConflict
	case domain.CodeInvalidCredentials:
		return http.StatusUnauthorized
	case domain.CodeOTPExpired:
		return http.StatusBadRequest
	case domain.CodeUserBlocked:
		return http.StatusForbidden
	default:
		return http.StatusBadRequest
	}
}
