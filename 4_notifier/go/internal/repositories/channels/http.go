package channels

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// At most 64 KiB of an answer is read: we only need its error message
const maxAnswerBytes = 64 << 10

type httpAnswer struct {
	status int
	header http.Header
	body   []byte
}

// postJSON
// Sends value as JSON. A network error is returned without the URL: the URL of Telegram contains the bot token,
// and of Discord the webhook token, they must never end in a log or in last_error.
func postJSON(ctx context.Context, client *http.Client, name string, target string, value any) (*httpAnswer, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return nil, Permanent(fmt.Errorf("%s: cannot encode the message: %w", name, err))
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return nil, Permanent(fmt.Errorf("%s: invalid target", name))
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			err = urlError.Err // drops "Post <url>:" from the message
		}
		return nil, Retryable(DefaultRetryDelay, fmt.Errorf("%s unreachable: %w", name, err))
	}
	defer response.Body.Close()

	answer, _ := io.ReadAll(io.LimitReader(response.Body, maxAnswerBytes))
	return &httpAnswer{status: response.StatusCode, header: response.Header, body: answer}, nil
}

// secondsToDuration reads a number of seconds, possibly with decimals ("0.529"). 0 if it cannot.
func secondsToDuration(seconds string) time.Duration {
	value, err := strconv.ParseFloat(seconds, 64)
	if err != nil || value <= 0 {
		return 0
	}
	return time.Duration(value * float64(time.Second))
}

// isTemporaryStatus: overloaded (429) or the server has a problem (5xx), it may work later
func isTemporaryStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}
