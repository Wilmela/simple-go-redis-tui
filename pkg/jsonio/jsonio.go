package jsonio

import (
	"encoding/json"
	"net/http"
)

func Read(w http.ResponseWriter, r *http.Request, data any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576) // 1Mb

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}

func Write(w http.ResponseWriter, statuscode int, data any) error {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(statuscode)

	return json.NewEncoder(w).Encode(data)
}

func ReturnedJson(w http.ResponseWriter, statuscode int, data any) error {
	if statuscode == http.StatusNoContent {
		w.WriteHeader(http.StatusNoContent)

		return nil
	}

	type wrapprer struct {
		Data any `json:"data"`
	}

	return Write(w, statuscode, &wrapprer{Data: data})
}

func BadRequest(w http.ResponseWriter, statuscode int, message any) error {
	type wrapprer struct {
		Data any `json:"data"`
	}

	return Write(w, statuscode, &wrapprer{Data: message})
}
