package cluster

import "testing"

func TestSingleErrorResponse(t *testing.T) {
	// Skynet cluster.packresponse(42, false, "example error") without the gate length.
	frame := []byte("\x2a\x00\x00\x00\x00example error")
	r, err := UnpackResponse(frame)
	if err != nil || r.Padding != RESPONSE_END || r.Ok || r.Session != 42 || string(r.Msg) != "example error" {
		t.Fatalf("unexpected single error: %+v, %v", r, err)
	}
	// The waiting Moon caller must see the original error, not a fragment error.
	sender := &skynetSender{}
	replies := make(chan Response, 1)
	sender.pendingRespChan.Store(uint32(42), replies)
	sender.dispatch(frame)
	select {
	case reply := <-replies:
		if reply.Ok || string(reply.Msg) != "example error" {
			t.Fatalf("wrong caller response: %+v", reply)
		}
	default:
		t.Fatal("caller did not receive the error")
	}
}

func TestMultipartEndResponse(t *testing.T) {
	r, err := UnpackResponse([]byte{42, 0, 0, 0, RESPONSE_MULTI_END, 'x'})
	if err != nil || r.Padding != RESPONSE_MULTI_END || string(r.Msg) != "x" {
		t.Fatalf("unexpected multipart end: %+v, %v", r, err)
	}
}
