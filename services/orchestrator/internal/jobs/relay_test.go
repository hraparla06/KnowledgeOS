package jobs

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type relayFixture struct {
	calls   []string
	sendErr error
	ackErr  error
}

func (f *relayFixture) Pending(context.Context, int) ([]Registration, error) {
	f.calls = append(f.calls, "read")
	return []Registration{{EventID: "event-1"}, {EventID: "event-2"}}, nil
}

func (f *relayFixture) Ack(_ context.Context, eventID string) error {
	f.calls = append(f.calls, "ack:"+eventID)
	return f.ackErr
}

func (f *relayFixture) Deliver(_ context.Context, registration Registration) error {
	f.calls = append(f.calls, "deliver:"+registration.EventID)
	return f.sendErr
}

func TestRelayAcknowledgesOnlyDurableDeliveries(t *testing.T) {
	f := &relayFixture{}
	if err := Relay(context.Background(), f, f, 10); err != nil {
		t.Fatal(err)
	}
	want := []string{"read", "deliver:event-1", "ack:event-1", "deliver:event-2", "ack:event-2"}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
}

func TestRelayLeavesFailedDeliveryPending(t *testing.T) {
	failure := errors.New("job store unavailable")
	f := &relayFixture{sendErr: failure}
	if err := Relay(context.Background(), f, f, 10); !errors.Is(err, failure) {
		t.Fatalf("error = %v, want %v", err, failure)
	}
	if want := []string{"read", "deliver:event-1"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
}

func TestRelaySurfacesAcknowledgmentFailure(t *testing.T) {
	failure := errors.New("catalog unavailable")
	f := &relayFixture{ackErr: failure}
	if err := Relay(context.Background(), f, f, 10); !errors.Is(err, failure) {
		t.Fatalf("error = %v, want %v", err, failure)
	}
	if want := []string{"read", "deliver:event-1", "ack:event-1"}; !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("calls = %v, want %v", f.calls, want)
	}
}
