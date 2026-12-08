package protocol

import (
	"bytes"
	"testing"

	namedrmc "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/named-rmc"
)

func TestUpdateAndPoll(t *testing.T) {
	w := &namedrmc.Writer{}
	w.String(ProtocolName)
	w.U8(1)
	w.U32(7)
	w.String(ProtocolName + "::UpdateAndPoll_V1")
	w.U32(0)
	for _, v := range []uint32{1, 369, 1, 0} {
		w.U32(v)
	}
	w.Bool(false)
	w.Bool(false)

	req, err := namedrmc.Parse(w.Data)
	if err != nil {
		t.Fatal(err)
	}
	var got Poll
	p := &Protocol{UpdateAndPoll: func(poll Poll) DanceFloor {
		got = poll
		return DanceFloor{Members: []Member{{Rank: 1, Community: -1, Score: 369}}}
	}}
	res, ok := p.Handle(req)
	if !ok || got.ScoreIncrement != 369 {
		t.Fatalf("ok=%v poll=%+v", ok, got)
	}
	// header, then 2 counters, 1 member (16+12), unknown and 2 empty lists
	if want := len(req.Success(nil)) + 8 + 4 + 28 + 12; len(res) != want || !bytes.Contains(res, []byte("UpdateAndPoll_V1*\x00")) {
		t.Fatalf("len=%d want=%d", len(res), want)
	}

	short, _ := namedrmc.Parse(w.Data[:len(w.Data)-3])
	if _, ok := p.Handle(short); ok {
		t.Fatal("truncated request accepted")
	}
}
