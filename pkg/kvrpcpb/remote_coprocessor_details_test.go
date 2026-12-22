package kvrpcpb

import (
	"bytes"
	"testing"
)

func TestRemoteCoprocessorBackoffWireContract(t *testing.T) {
	// Earlier senders report dispatch (4) and attempts (5) without backoff.
	var legacy RemoteCoprocessorDetails
	if err := legacy.Unmarshal([]byte{4 << 3, 100, 5 << 3, 2}); err != nil {
		t.Fatal(err)
	}
	if legacy.DispatchNanos != 100 || legacy.Attempts != 2 || legacy.DispatchBackoffNanos != 0 {
		t.Fatalf("unexpected legacy dispatch details %v", &legacy)
	}

	legacy.DispatchBackoffNanos = 80
	wire, err := legacy.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	// The varint for field 18 has a two-byte tag.
	if !bytes.Contains(wire, []byte{0x90, 0x01, 80}) {
		t.Fatalf("missing backoff on the wire %x", wire)
	}
	var decoded RemoteCoprocessorDetails
	if err := decoded.Unmarshal(wire); err != nil {
		t.Fatal(err)
	}
	if decoded.DispatchNanos != 100 || decoded.Attempts != 2 || decoded.DispatchBackoffNanos != 80 {
		t.Fatalf("unexpected dispatch details %v", &decoded)
	}
}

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
