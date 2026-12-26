package channels

import (
	"sync"
	"testing"

	"go.mau.fi/whatsmeow/appstate"
	"go.mau.fi/whatsmeow/proto/waSyncAction"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func makeMissedCallRecord(result waSyncAction.CallLogRecord_CallResult, incoming bool, callID, caller string) *waSyncAction.CallLogRecord {
	return &waSyncAction.CallLogRecord{
		CallResult:     result.Enum(),
		IsIncoming:     proto.Bool(incoming),
		CallID:         proto.String(callID),
		CallCreatorJID: proto.String(caller),
	}
}

func TestAppStateCallLogRecordExtractsOnlyCallLogActions(t *testing.T) {
	record := makeMissedCallRecord(waSyncAction.CallLogRecord_MISSED, true, "call-1", "123456@s.whatsapp.net")
	evt := &events.AppState{
		Index: []string{appstate.IndexCallLog, "call-1"},
		SyncActionValue: &waSyncAction.SyncActionValue{
			CallLogAction: &waSyncAction.CallLogAction{CallLogRecord: record},
		},
	}
	if got := appStateCallLogRecord(evt); got != record {
		t.Fatalf("extracted record = %v, want original call-log record", got)
	}
	evt.Index = []string{"mute", "123456@s.whatsapp.net"}
	if got := appStateCallLogRecord(evt); got != nil {
		t.Fatal("non-call-log app-state mutation was accepted")
	}
}

func TestMissedCallReplyTargetOnlyAcceptsIncomingMissedCalls(t *testing.T) {
	tests := []struct {
		name    string
		record  *waSyncAction.CallLogRecord
		wantOK  bool
		wantID  string
		wantJID types.JID
	}{
		{
			name:    "incoming missed call",
			record:  makeMissedCallRecord(waSyncAction.CallLogRecord_MISSED, true, "call-2", "123456@s.whatsapp.net"),
			wantOK:  true,
			wantID:  "call-2",
			wantJID: types.JID{User: "123456", Server: "s.whatsapp.net"},
		},
		{name: "outgoing missed call", record: makeMissedCallRecord(waSyncAction.CallLogRecord_MISSED, false, "call-3", "123456@s.whatsapp.net")},
		{name: "answered call", record: makeMissedCallRecord(waSyncAction.CallLogRecord_CONNECTED, true, "call-4", "123456@s.whatsapp.net")},
		{name: "cancelled call", record: makeMissedCallRecord(waSyncAction.CallLogRecord_CANCELLED, true, "call-5", "123456@s.whatsapp.net")},
		{name: "missing caller", record: makeMissedCallRecord(waSyncAction.CallLogRecord_MISSED, true, "call-6", "")},
		{name: "missing call id", record: makeMissedCallRecord(waSyncAction.CallLogRecord_MISSED, true, "", "123456@s.whatsapp.net")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotJID, gotID, gotOK := missedCallReplyTarget(test.record)
			if gotOK != test.wantOK {
				t.Fatalf("accepted = %v, want %v", gotOK, test.wantOK)
			}
			if gotOK && (gotJID != test.wantJID || gotID != test.wantID) {
				t.Fatalf("target = (%s, %q), want (%s, %q)", gotJID, gotID, test.wantJID, test.wantID)
			}
		})
	}
}

func TestClaimMissedCallReplyIsPerChannelAndCallID(t *testing.T) {
	var seen sync.Map
	if !claimMissedCallReply(&seen, 7, "call-7") {
		t.Fatal("first reply claim was rejected")
	}
	if claimMissedCallReply(&seen, 7, "call-7") {
		t.Fatal("duplicate reply claim was accepted")
	}
	if !claimMissedCallReply(&seen, 8, "call-7") {
		t.Fatal("same call ID on another channel should be independent")
	}
}
