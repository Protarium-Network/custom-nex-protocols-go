package justdance2015

import (
	"bytes"
	"testing"

	namedrmc "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/named-rmc"
)

func TestHandle(t *testing.T) {
	handlers := Handlers{PlaylistSendStarsV1: func(r *namedrmc.Reader, _ *namedrmc.Writer) uint32 { r.U32(); return 0 }}
	request := func(params ...byte) *namedrmc.Request {
		return &namedrmc.Request{Protocol: "PlaylistProtocol", Method: PlaylistSendStarsV1, Params: &namedrmc.Reader{Data: params}}
	}
	if res, ok := handlers.Handle(request(1, 0, 0, 0)); !ok || !bytes.Contains(res, []byte("SendStars_V1*\x00")) {
		t.Fatal("request not answered")
	}
	if _, ok := handlers.Handle(request(1)); ok {
		t.Fatal("truncated request accepted")
	}
}
