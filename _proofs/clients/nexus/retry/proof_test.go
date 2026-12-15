//proof:target internal/clients/nexus

package nexus

import (
	"bytes"
	"context"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// retryOutcome is what the scripted base transport returns for one attempt.
type retryOutcome struct {
	status     int
	retryAfter string
	err        error
}

// retryTimeoutError is a net.Error reporting a timeout.
type retryTimeoutError struct{}

func (retryTimeoutError) Error() string   { return "i/o timeout" }
func (retryTimeoutError) Timeout() bool   { return true }
func (retryTimeoutError) Temporary() bool { return true }

// retryScriptedBase replays outcomes and records the body of every attempt.
type retryScriptedBase struct {
	outcomes []retryOutcome
	bodies   []string
}

func (b *retryScriptedBase) RoundTrip(req *http.Request) (*http.Response, error) {
	body := ""
	if req.Body != nil && req.Body != http.NoBody {
		data, _ := io.ReadAll(req.Body)
		body = string(data)
	}

	b.bodies = append(b.bodies, body)
	outcome := b.outcomes[len(b.bodies)-1]

	if outcome.err != nil {
		return nil, outcome.err
	}

	header := http.Header{}
	if outcome.retryAfter != "" {
		header.Set("Retry-After", outcome.retryAfter)
	}

	return &http.Response{StatusCode: outcome.status, Header: header, Body: io.NopCloser(bytes.NewReader(nil))}, nil
}

func TestProofRetryBoundedAndIdempotent(t *testing.T) {
	outcomes := []retryOutcome{
		{status: 200}, {status: 404}, {status: 429}, {status: 429, retryAfter: "0"},
		{status: 429, retryAfter: "1"}, {status: 503, retryAfter: "6"}, {status: 502}, {status: 503}, {status: 504},
		{err: &net.OpError{Op: "read", Err: syscall.ECONNRESET}},
		{err: &net.DNSError{IsNotFound: true}},
		{err: retryTimeoutError{}},
	}
	methods := []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete, http.MethodPost, http.MethodPatch}
	idempotent := map[string]bool{http.MethodGet: true, http.MethodHead: true, http.MethodOptions: true, http.MethodPut: true, http.MethodDelete: true}

	for _, method := range methods {
		for _, bodyKind := range []string{"none", "rewindable", "one-shot"} {
			for _, first := range outcomes {
				for _, second := range outcomes {
					for _, third := range outcomes {
						base := &retryScriptedBase{outcomes: []retryOutcome{first, second, third}}

						var sleeps []time.Duration

						transport := &retryTransport{
							base:   base,
							sleep:  func(_ context.Context, d time.Duration) error { sleeps = append(sleeps, d); return nil },
							jitter: spreadBackoff,
						}

						req, _ := http.NewRequestWithContext(context.Background(), method, "https://nexus.example/x", nil)

						switch bodyKind {
						case "rewindable":
							req, _ = http.NewRequestWithContext(context.Background(), method, "https://nexus.example/x", bytes.NewReader([]byte("payload")))
						case "one-shot":
							req.Body = io.NopCloser(bytes.NewReader([]byte("payload")))
						}

						resp, err := transport.RoundTrip(req)
						if err == nil && resp != nil {
							_ = resp.Body.Close()
						}

						attempts := len(base.bodies)

						if attempts > maxRequestAttempts {
							t.Fatalf("%s %s %v: %d attempts", method, bodyKind, base.outcomes, attempts)
						}

						if attempts > 1 && (!idempotent[method] || bodyKind == "one-shot") {
							t.Fatalf("%s %s %v: resent a non-replayable request", method, bodyKind, base.outcomes)
						}

						for _, d := range sleeps {
							if d > maxRetryDelay || d < 0 {
								t.Fatalf("%s %s %v: waited %v", method, bodyKind, base.outcomes, d)
							}
						}

						for i, body := range base.bodies {
							if bodyKind != "none" && body != "payload" {
								t.Fatalf("%s %s %v: attempt %d sent body %q", method, bodyKind, base.outcomes, i+1, body)
							}
						}
					}
				}
			}
		}
	}
}

func TestProofRetryAfterNoOverflow(t *testing.T) {
	maxSeconds := strconv.FormatInt(math.MaxInt64/int64(time.Second), 10)

	cases := []string{"", "x", "-1", "0", "1", "+5", maxSeconds, maxSeconds + "0", "9223372036854775807", "99999999999999999999"}
	for _, value := range cases {
		delay, set := parseRetryAfter(value)
		if delay < 0 {
			t.Fatalf("parseRetryAfter(%q) = %v", value, delay)
		}

		if !set && delay != 0 {
			t.Fatalf("parseRetryAfter(%q) = %v, unset", value, delay)
		}
	}

	if delay, _ := parseRetryAfter(maxSeconds + "0"); delay != math.MaxInt64 {
		t.Fatalf("huge Retry-After = %v, want MaxInt64", delay)
	}
}

func TestProofSpreadBackoffRange(t *testing.T) {
	for range 100000 {
		backoff := time.Duration(rand.Int64N(int64(time.Hour))) + 1
		half := backoff / 2

		got := spreadBackoff(backoff)
		if got < backoff-half || got > backoff+half {
			t.Fatalf("spreadBackoff(%v) = %v outside [%v, %v]", backoff, got, backoff-half, backoff+half)
		}
	}
}
