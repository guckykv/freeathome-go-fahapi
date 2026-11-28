package fahapi

import (
	"encoding/json"
	"testing"
)

// Firmware 3.6.2 adds a numeric functionId to every channel, next to the string
// functionID. Go matches object keys case-insensitively, so the number used to be
// decoded into functionID and the whole response failed.
func TestChannelAcceptsNumericFunctionId(t *testing.T) {
	tests := []struct {
		name       string
		json       string
		want       string // functionID as the string the constants use, "" if absent
		wantNumber bool   // functionId is set
	}{
		{name: "string only, up to 3.6.1", json: `{"functionID":"9"}`, want: "9"},
		{name: "both, as 3.6.2 sends them", json: `{"functionID":"9","functionId":9}`, want: "9", wantNumber: true},
		{name: "number only", json: `{"functionId":9}`, wantNumber: true},
		{name: "hex letter", json: `{"functionID":"f"}`, want: "f"},
		{name: "no function id", json: `{}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var ch Channel
			if err := json.Unmarshal([]byte(tc.json), &ch); err != nil {
				t.Fatalf("unmarshal %s: %v", tc.json, err)
			}

			got := ""
			if ch.FunctionID != nil {
				got = *ch.FunctionID
			}
			if got != tc.want {
				t.Errorf("FunctionID = %q, want %q", got, tc.want)
			}
			if present := ch.FunctionId != nil; present != tc.wantNumber {
				t.Errorf("FunctionId present = %v, want %v", present, tc.wantNumber)
			}
			if ch.FunctionId != nil && *ch.FunctionId != 9 {
				t.Errorf("FunctionId = %d, want 9", *ch.FunctionId)
			}
		})
	}
}
