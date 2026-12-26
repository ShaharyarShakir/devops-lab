package lambdamicrovm

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/guest"
)

// guestAfter dials a guest that drops the first connections, as a restored one
// does, and then answers with set.
func guestAfter(drops int, set func(time.Time) error) (dial func() (net.Conn, error), dials *int) {
	dials = new(int)
	return func() (net.Conn, error) {
		*dials++
		host, agent := net.Pipe()
		if *dials <= drops {
			go func() {
				_, _ = guest.ReadLine(agent)
				agent.Close()
			}()
		} else {
			go (&guest.Handler{SetClock: set}).Serve(agent)
		}
		return host, nil
	}, dials
}

func TestSetClockSurvivesTheVsockReset(t *testing.T) {
	dial, dials := guestAfter(2, func(time.Time) error { return nil })
	if err := setClock(context.Background(), dial); err != nil || *dials != 3 {
		t.Errorf("setClock = %v after %d connections; want success after 3", err, *dials)
	}
}

func TestSetClockStops(t *testing.T) {
	dial, dials := guestAfter(0, func(time.Time) error { return errors.New("not permitted") })
	var refused guest.Refused
	if err := setClock(context.Background(), dial); !errors.As(err, &refused) || *dials != 1 {
		t.Errorf("setClock = %v after %d connections; want the guest's refusal after 1", err, *dials)
	}
	dial, _ = guestAfter(clockTries, nil)
	if err := setClock(context.Background(), dial); !errors.Is(err, io.EOF) {
		t.Errorf("setClock = %v; want EOF when the guest never answers", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dial, dials = guestAfter(clockTries, nil)
	if err := setClock(ctx, dial); !errors.Is(err, context.Canceled) || *dials != 1 {
		t.Errorf("setClock = %v after %d connections; want it to stop when cancelled", err, *dials)
	}
}
