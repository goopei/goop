package githubapp

import (
	"errors"
	"net/http"
	"testing"

	"github.com/google/go-github/v93/github"
	"go.temporal.io/sdk/temporal"
)

func TestClassify(t *testing.T) {
	resp := func(code int) *http.Response { return &http.Response{StatusCode: code, Request: &http.Request{}} }
	for name, c := range map[string]struct {
		err       error
		permanent bool
	}{
		"nil":        {nil, false},
		"network":    {errors.New("connection reset"), false},
		"401":        {&github.ErrorResponse{Response: resp(401)}, true},
		"403":        {&github.ErrorResponse{Response: resp(403)}, true},
		"422":        {&github.ErrorResponse{Response: resp(422)}, true},
		"408":        {&github.ErrorResponse{Response: resp(408)}, false},
		"429":        {&github.ErrorResponse{Response: resp(429)}, false},
		"500":        {&github.ErrorResponse{Response: resp(500)}, false},
		"rate limit": {&github.RateLimitError{Response: resp(403)}, false},
		"abuse":      {&github.AbuseRateLimitError{Response: resp(403)}, false},
	} {
		err := Classify(c.err)
		var appErr *temporal.ApplicationError
		if permanent := errors.As(err, &appErr) && appErr.NonRetryable(); permanent != c.permanent {
			t.Errorf("%s: non-retryable = %v, want %v (%v)", name, permanent, c.permanent, err)
		}
		if !c.permanent && err != c.err {
			t.Errorf("%s: a retryable error must pass through unchanged, got %v", name, err)
		}
	}
}
