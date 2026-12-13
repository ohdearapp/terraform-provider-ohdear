package ohdear

import (
	"net/http"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {
	t.Run("error with message and errors", func(t *testing.T) {
		err := &Error{
			Message: "test error",
			Errors: map[string][]string{
				"url":  {"bar", "baz"},
				"type": {"qux"},
			},
		}

		require.EqualError(t, err, "test error\ntype: qux\nurl: bar baz")
	})

	t.Run("error with no errors", func(t *testing.T) {
		err := &Error{
			Message: "test error",
		}

		require.EqualError(t, err, "test error")
	})

	t.Run("error with no message", func(t *testing.T) {
		err := &Error{
			Response: &resty.Response{
				RawResponse: &http.Response{
					Status:     "401 Unauthorized",
					StatusCode: 401,
				},
			},
		}

		require.EqualError(t, err, "401 Unauthorized")
	})
}

func TestErrorFromResponse(t *testing.T) {
	_, reset := mocklog()
	t.Cleanup(reset)
	t.Cleanup(httpmock.DeactivateAndReset)

	resp, err := httpmock.NewJsonResponder(404, map[string]any{"message": "Not found"})
	require.NoError(t, err)
	httpmock.RegisterResponder("GET", "https://ohdear.test/api/monitors/1", resp)

	client := NewClient("https://ohdear.test", "")
	httpmock.ActivateNonDefault(client.GetClient())

	_, err = client.R().Get("/api/monitors/1")
	require.Error(t, err)

	var e *Error
	require.ErrorAs(t, err, &e)
	assert.Equal(t, 404, e.Response.StatusCode())
}

func TestErrorFromResponseWithoutJSONBody(t *testing.T) {
	_, reset := mocklog()
	t.Cleanup(reset)
	t.Cleanup(httpmock.DeactivateAndReset)

	httpmock.RegisterResponder("GET", "https://ohdear.test/api/monitors/1",
		httpmock.NewStringResponder(http.StatusBadGateway, "<html>502 Bad Gateway</html>").
			HeaderSet(http.Header{"Content-Type": {"text/html"}}))

	client := NewClient("https://ohdear.test", "")
	httpmock.ActivateNonDefault(client.GetClient())

	_, err := client.R().Get("/api/monitors/1")

	var e *Error
	require.ErrorAs(t, err, &e)
	assert.Equal(t, http.StatusBadGateway, e.Response.StatusCode())
}

func TestIsNotFoundIgnoresA404FromAProxy(t *testing.T) {
	_, reset := mocklog()
	t.Cleanup(reset)
	t.Cleanup(httpmock.DeactivateAndReset)

	httpmock.RegisterResponder("GET", "https://ohdear.test/api/monitors/1",
		httpmock.NewJsonResponderOrPanic(http.StatusNotFound, map[string]any{"message": "Not found."}))
	httpmock.RegisterResponder("GET", "https://ohdear.test/api/monitors/2",
		httpmock.NewStringResponder(http.StatusNotFound, "<html>404</html>").
			HeaderSet(http.Header{"Content-Type": {"text/html"}}))

	client := NewClient("https://ohdear.test", "")
	httpmock.ActivateNonDefault(client.GetClient())

	_, err := client.GetMonitor(t.Context(), 1)
	assert.True(t, IsNotFound(err))

	_, err = client.GetMonitor(t.Context(), 2)
	require.Error(t, err)
	assert.False(t, IsNotFound(err))
}
