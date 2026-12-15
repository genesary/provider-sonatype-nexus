//proof:target internal/helpers

package helpers

import (
	"math"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
)

// pollEffectiveInterval mirrors effectivePollInterval of crossplane-runtime
// v2.4.3: an annotation below the minimum is raised to it, and a resource
// without one gets the poll interval.
func pollEffectiveInterval(annotation *time.Duration, pollInterval, minimum time.Duration) time.Duration {
	if annotation == nil {
		return pollInterval
	}

	if *annotation >= minimum {
		return *annotation
	}

	return minimum
}

func TestProofMinPollIntervalCap(t *testing.T) {
	values := []time.Duration{-time.Second, 0, time.Second, 10 * time.Second, 30 * time.Second, time.Minute}

	for _, poll := range values {
		for _, minimum := range values {
			opts := Options{Options: controller.Options{PollInterval: poll}, MinPollInterval: minimum}
			got := minPollInterval(opts)

			if poll > 0 && got > poll {
				t.Fatalf("minPollInterval(P=%v, M=%v) = %v exceeds P", poll, minimum, got)
			}

			if (poll <= 0 || poll >= minimum) && got != minimum {
				t.Fatalf("minPollInterval(P=%v, M=%v) = %v, want M", poll, minimum, got)
			}
		}
	}
}

func TestProofPollJitterBounds(t *testing.T) {
	percentages := []int{1, 33, 50, 51, 100, math.MaxInt}
	edges := []time.Duration{
		-1, 0, 1, 2, 3, time.Second, 30 * time.Second,
		1 << 62, math.MaxInt64 - 1<<10, math.MaxInt64 - 1, math.MaxInt64,
	}

	for _, percentage := range percentages {
		fraction := float64(min(percentage, MaxPollJitterPercentage)) / percent

		for _, poll := range []time.Duration{-time.Second, 0, time.Second, 10 * time.Minute, math.MaxInt64} {
			for _, minimum := range []time.Duration{0, time.Millisecond, 30 * time.Second, math.MaxInt64} {
				opts := Options{Options: controller.Options{PollInterval: poll}, MinPollInterval: minimum}
				floor := minPollInterval(opts)
				hook := pollJitterHook(percentage, floor)

				annotations := []*time.Duration{nil}
				for _, edge := range edges {
					annotations = append(annotations, &edge)
				}

				for range 200 {
					random := time.Duration(rand.Int64())
					annotations = append(annotations, &random)
				}

				for _, annotation := range annotations {
					interval := pollEffectiveInterval(annotation, poll, floor)
					spread := time.Duration(float64(interval) * fraction)

					for range 20 {
						got := hook(nil, interval)

						if spread <= 0 {
							if got != interval {
								t.Fatalf("pct=%d p=%v: got %v, want p unchanged", percentage, interval, got)
							}

							continue
						}

						lowest := max(interval-spread, floor)
						highest := interval + min(spread, math.MaxInt64-interval)

						if got < lowest || got > highest || got < floor || got <= 0 {
							t.Fatalf("pct=%d p=%v m=%v: got %v outside [%v, %v]", percentage, interval, floor, got, lowest, highest)
						}
					}
				}
			}
		}
	}
}

func TestCounterexamplePollJitterNegativePercentage(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("pollJitterHook(-10, 0)(nil, -1s) no longer panics: update the proof")
		}
	}()

	pollJitterHook(-10, 0)(nil, -time.Second)
}
