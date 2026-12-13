package ohdear

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/go-resty/resty/v2"
)

type Error struct {
	Response *resty.Response `json:"-"`
	Message  string
	Errors   map[string][]string
}

func (e Error) Error() string {
	if e.Message == "" {
		return e.Response.Status()
	}

	msg := e.Message
	for _, key := range slices.Sorted(maps.Keys(e.Errors)) {
		msg = fmt.Sprintf("%s\n%s: %s", msg, key, strings.Join(e.Errors[key], " "))
	}

	return msg
}

// IsNotFound reports whether the Oh Dear API answered 404. The API also does
// that for a monitor in a team the token cannot access. A 404 without the
// API's JSON message comes from something in between, such as a proxy, and
// does not count.
func IsNotFound(err error) bool {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		return false
	}

	if apiErr.Message == "" {
		return false
	}

	return apiErr.Response.StatusCode() == http.StatusNotFound
}

func errorFromResponse(_ *resty.Client, r *resty.Response) error {
	if !r.IsError() {
		return nil
	}

	// resty only fills the error object from a JSON or XML body. A proxy or
	// load balancer can answer with an HTML page instead.
	apiErr, ok := r.Error().(*Error)
	if !ok {
		apiErr = &Error{}
	}
	apiErr.Response = r

	return apiErr
}
