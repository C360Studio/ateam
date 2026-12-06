package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// maxBodyBytes caps every board mutation and webhook body (#474).
const maxBodyBytes = 1 << 20

// readBody reads the whole request body through a 1 MiB cap before the caller changes anything. Overflow answers 413.
// Any other read failure, such as a body that stopped arriving before the server's read deadline, answers 400: it is
// not an overflow, and the caller returns without a change.
func readBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body exceeds %d bytes", maxBodyBytes))
		return nil, false
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read request body: "+err.Error())
		return nil, false
	}
	return body, true
}

// decodeBody reads the whole bounded body and decodes exactly one JSON value into v; what names the value in errors.
func decodeBody(w http.ResponseWriter, r *http.Request, v any, what string) bool {
	body, ok := readBody(w, r)
	if !ok {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	err := dec.Decode(v)
	if err == nil {
		// A second value after the first would otherwise be ignored silently.
		if _, next := dec.Token(); next != io.EOF {
			err = errors.New("body holds more than one JSON value")
		}
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid "+what+" JSON: "+err.Error())
		return false
	}
	return true
}
