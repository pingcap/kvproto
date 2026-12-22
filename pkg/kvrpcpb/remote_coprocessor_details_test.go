package kvrpcpb

import (
	"bytes"
	"testing"
)

func TestRemoteCoprocessorDecodeTimingsWireContract(t *testing.T) {
	// A sender that only reports wait (13) and run (14) omits total.
	var legacy RemoteCoprocessorDetails
	if err := legacy.Unmarshal([]byte{13 << 3, 5, 14 << 3, 7}); err != nil {
		t.Fatal(err)
	}
	if legacy.ResponseDecodeWaitNanos != 5 || legacy.ResponseDecodeRunNanos != 7 || legacy.ResponseDecodeTotalNanos != 0 {
		t.Fatalf("unexpected legacy timings %v", &legacy)
	}

	// Field 17 is a separate varint. An inline decode can have zero wait
	// even when copying the body and resuming the request take time.
	inline := RemoteCoprocessorDetails{ResponseDecodeTotalNanos: 29, ResponseDecodeRunNanos: 7}
	wire, err := inline.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(wire, []byte{0x88, 0x01, 29}) {
		t.Fatalf("unexpected inline timings on the wire %x", wire)
	}
	var decoded RemoteCoprocessorDetails
	if err := decoded.Unmarshal(wire); err != nil {
		t.Fatal(err)
	}
	if decoded.ResponseDecodeTotalNanos != 29 || decoded.ResponseDecodeWaitNanos != 0 || decoded.ResponseDecodeRunNanos != 7 {
		t.Fatalf("unexpected inline timings %v", &decoded)
	}
}
