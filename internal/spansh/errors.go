package spansh

import (
	"context"
	"errors"
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// sourceName names Spansh in the errors this package returns.
const sourceName = "spansh"

// statusTooManyRequests is HTTP 429. This package may not import net/http,
// so it names the one status it treats apart from the classes below.
const statusTooManyRequests = 429

// contractError reports that Spansh broke an assumption.
func contractError(detail string, err error) *search.SourceContractError {
	return &search.SourceContractError{Source: sourceName, Detail: detail, Err: err}
}

// unavailable reports that Spansh could not answer.
func unavailable(retryLater bool, err error) *search.SourceUnavailableError {
	return &search.SourceUnavailableError{Source: sourceName, RetryLater: retryLater, Err: err}
}

// failure turns an error from a call to Spansh into the domain's errors. what
// names the call, for the detail of a contract error.
//
//   - No response, a 5xx or a 429: unavailable, and worth trying later. The
//     caller's own context ending counts as no response.
//   - A response too large: unavailable, and the same call will not succeed
//     later.
//   - Any other status: Spansh refused a request built for it. The one
//     request that depends on the caller's input, the reference system, was
//     resolved before the search, so this is a contract error.
//   - A response that is not JSON, or does not decode: a contract error.
//
// An error that is already one of the domain's is returned as it is. Any
// other error is a bug in this package, such as a URL that does not parse,
// and is returned unchanged.
func failure(what string, err error) error {
	var (
		contract *search.SourceContractError
		unavail  *search.SourceUnavailableError
		status   *upstream.StatusError
		network  *upstream.NetworkError
		tooLarge *upstream.TooLargeError
		decode   *upstream.DecodeError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &contract), errors.As(err, &unavail):
		return err
	case errors.As(err, &status):
		if status.Code == statusTooManyRequests || status.Code >= 500 {
			return unavailable(true, err)
		}
		return contractError(fmt.Sprintf("%s refused with HTTP status %d", what, status.Code), err)
	case errors.As(err, &network):
		return unavailable(true, err)
	case errors.As(err, &tooLarge):
		return unavailable(false, err)
	case errors.As(err, &decode):
		return contractError(what+" answer is not JSON", err)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return unavailable(true, err)
	default:
		return err
	}
}
