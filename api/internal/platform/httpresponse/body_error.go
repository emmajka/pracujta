package httpresponse

import (
	"errors"
	"net/http"
)

func BodyError(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)

		return
	}
	http.Error(w, "invalid request body", http.StatusBadRequest)
}
