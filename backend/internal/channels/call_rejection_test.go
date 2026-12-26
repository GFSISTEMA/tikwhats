package channels

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestCallRejectionEnabled(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "enabled", want: true},
		{value: " Enabled ", want: true},
		{value: "disabled", want: false},
		{value: "", want: false},
	}
	for _, test := range tests {
		if got := callRejectionEnabled(test.value); got != test.want {
			t.Errorf("callRejectionEnabled(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}

func TestRejectCallAndNotifyRejectsBeforeSendingMessage(t *testing.T) {
	var calls []string
	reject := func(context.Context, types.JID, string) error {
		calls = append(calls, "reject")
		return nil
	}
	send := func(_ context.Context, _ types.JID, text string) error {
		calls = append(calls, "message:"+text)
		return nil
	}

	err := rejectCallAndNotify(context.Background(), types.JID{}, "call-1", "Não posso atender; envie texto.", reject, send)
	if err != nil {
		t.Fatalf("rejectCallAndNotify returned error: %v", err)
	}
	want := []string{"reject", "message:Não posso atender; envie texto."}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("call order = %v, want %v", calls, want)
	}
}

func TestRejectCallAndNotifyDoesNotSendWhenRejectFails(t *testing.T) {
	wantErr := errors.New("reject failed")
	sent := false
	err := rejectCallAndNotify(
		context.Background(),
		types.JID{},
		"call-2",
		"mensagem",
		func(context.Context, types.JID, string) error { return wantErr },
		func(context.Context, types.JID, string) error { sent = true; return nil },
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	if sent {
		t.Fatal("message sent even though rejecting the call failed")
	}
}
