package channels

import (
	"context"
	"errors"
	"reflect"
	"testing"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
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

func TestCallOfferRejectTargetUsesCallCreator(t *testing.T) {
	from := types.JID{User: "caller-device", Server: "s.whatsapp.net"}
	creator := types.JID{User: "caller", Server: "s.whatsapp.net"}
	offer := &events.CallOffer{BasicCallMeta: types.BasicCallMeta{
		From:        from,
		CallCreator: creator,
		CallID:      "call-3",
	}}

	got, ok := callOfferRejectTarget(offer)
	if !ok {
		t.Fatal("expected a valid call rejection target")
	}
	if got != creator {
		t.Fatalf("reject target = %s, want CallCreator %s (not From %s)", got, creator, from)
	}
}

func TestCallOfferRejectTargetPrefersPhoneNumberForLIDCreator(t *testing.T) {
	lid := types.JID{User: "12345", Server: types.HiddenUserServer}
	pn := types.JID{User: "15551234567", Server: types.DefaultUserServer}
	offer := &events.CallOffer{BasicCallMeta: types.BasicCallMeta{
		CallCreator:    lid,
		CallCreatorAlt: pn,
		CallID:         "call-lid-1",
	}}

	got, ok := callOfferRejectTarget(offer)
	if !ok {
		t.Fatal("expected LID offer with PN alternate to have a valid reject target")
	}
	if got != pn {
		t.Fatalf("reject target = %s, want alternate PN %s", got, pn)
	}
}

func TestCallOfferRejectTargetRequiresCreatorAndCallID(t *testing.T) {
	validFrom := types.JID{User: "caller", Server: "s.whatsapp.net"}
	tests := []struct {
		name  string
		offer *events.CallOffer
	}{
		{name: "nil offer"},
		{name: "missing creator", offer: &events.CallOffer{BasicCallMeta: types.BasicCallMeta{From: validFrom, CallID: "call-4"}}},
		{name: "missing call id", offer: &events.CallOffer{BasicCallMeta: types.BasicCallMeta{CallCreator: validFrom}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, ok := callOfferRejectTarget(test.offer); ok {
				t.Fatal("expected invalid offer to have no reject target")
			}
		})
	}
}

func TestCallOfferAlreadyEnded(t *testing.T) {
	tests := []struct {
		name string
		data *waBinary.Node
		want bool
	}{
		{name: "nil data"},
		{name: "active offer", data: &waBinary.Node{Tag: "offer", Attrs: waBinary.Attrs{}}, want: false},
		{name: "ended flag", data: &waBinary.Node{Tag: "offer", Attrs: waBinary.Attrs{"is_call_ended": "1"}}, want: true},
		{name: "termination reason", data: &waBinary.Node{Tag: "offer", Attrs: waBinary.Attrs{"terminate_reason": "timeout"}}, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			offer := &events.CallOffer{Data: test.data}
			if got := callOfferAlreadyEnded(offer); got != test.want {
				t.Fatalf("callOfferAlreadyEnded() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestDispatchCallOfferHandlesDirectAndNoticeSynchronously(t *testing.T) {
	creator := types.JID{User: "caller", Server: "s.whatsapp.net"}
	eventsToTest := []struct {
		name string
		evt  interface{}
	}{
		{name: "direct offer", evt: &events.CallOffer{BasicCallMeta: types.BasicCallMeta{CallCreator: creator, CallID: "direct-1"}}},
		{name: "offer notice", evt: &events.CallOfferNotice{BasicCallMeta: types.BasicCallMeta{CallCreator: creator, CallID: "notice-1"}, Type: "group"}},
	}
	for _, test := range eventsToTest {
		t.Run(test.name, func(t *testing.T) {
			called := false
			var got *events.CallOffer
			if !dispatchCallOffer(test.evt, func(offer *events.CallOffer) {
				called = true
				got = offer
			}) {
				t.Fatal("event was not recognized as a call offer")
			}
			if !called {
				t.Fatal("call handler was not called before dispatch returned")
			}
			if got == nil || got.CallID == "" || got.CallCreator != creator {
				t.Fatalf("normalized offer missing call metadata: %#v", got)
			}
		})
	}
}

func TestDispatchCallOfferIgnoresUnrelatedEvents(t *testing.T) {
	called := false
	if dispatchCallOffer(&events.Message{}, func(*events.CallOffer) { called = true }) {
		t.Fatal("unrelated event was treated as a call offer")
	}
	if called {
		t.Fatal("call handler ran for an unrelated event")
	}
}

func TestDispatchCallOfferHandlesUnknownRawCallOffer(t *testing.T) {
	creator := types.JID{User: "caller", Server: "s.whatsapp.net"}
	root := &waBinary.Node{
		Tag:   "call",
		Attrs: waBinary.Attrs{"from": types.JID{User: "caller-device", Server: "s.whatsapp.net"}},
		Content: []waBinary.Node{{
			Tag:   "offer",
			Attrs: waBinary.Attrs{"call-creator": creator, "call-id": "raw-offer-1"},
		}},
	}
	evt := &events.UnknownCallEvent{Node: root}
	called := false
	if !dispatchCallOffer(evt, func(offer *events.CallOffer) {
		called = true
		if offer.CallCreator != creator || offer.CallID != "raw-offer-1" {
			t.Fatalf("decoded offer = creator %s / id %q", offer.CallCreator, offer.CallID)
		}
	}) {
		t.Fatal("unknown raw call/offer node was not dispatched")
	}
	if !called {
		t.Fatal("call handler was not called for unknown raw offer")
	}
}

func TestDispatchCallOfferIgnoresUnknownNonOfferCallNode(t *testing.T) {
	root := &waBinary.Node{
		Tag:     "call",
		Content: []waBinary.Node{{Tag: "terminate", Attrs: waBinary.Attrs{"call-id": "ended"}}},
	}
	called := false
	if dispatchCallOffer(&events.UnknownCallEvent{Node: root}, func(*events.CallOffer) { called = true }) {
		t.Fatal("non-offer call node was treated as incoming call offer")
	}
	if called {
		t.Fatal("handler ran for non-offer call node")
	}
}
