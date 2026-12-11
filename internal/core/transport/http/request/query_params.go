package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	core_errors "github.com/nullsafety/GoStudy_ToDoApp/internal/core/errors"
)

func GetUUIDQueryParam(r *http.Request, key string) (*uuid.UUID, error) {
	return getQueryParam(
		r,
		key,
		uuid.Parse,
		"not a valid uuid",
	)
}

func GetIntQueryParam(r *http.Request, key string) (*int, error) {
	return getQueryParam(
		r,
		key,
		strconv.Atoi,
		"not a valid integer",
	)
}

func GetDateQueryParam(r *http.Request, key string) (*time.Time, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return nil, nil
	}

	layout := "2006-01-02"

	date, err := time.Parse(layout, param)
	if err != nil {
		return nil, fmt.Errorf(
			"param='%s' by key='%s' not a valid date: %v: %w",
			param,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &date, nil
}

func getQueryParam[T any](
	r *http.Request,
	key string,
	parse func(string) (T, error),
	notValidMsg string,
) (*T, error) {
	param := r.URL.Query().Get(key)
	if param == "" {
		return nil, nil
	}

	val, err := parse(param)
	if err != nil {
		return nil, fmt.Errorf(
			"param='%s' by key='%s' %s: %v: %w",
			param,
			key,
			notValidMsg,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &val, nil
}
