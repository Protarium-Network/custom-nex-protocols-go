package nexproto

import (
	"testing"

	nex "github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	datastore "github.com/ProtariumNetwork/nex-protocols-go/v2/nintendo/datastore"
	ticket_granting "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/ticket-granting"
)

// newTestServer builds a bare PRUDPServer + PRUDPEndPoint pair, without
// listening on any socket, for use in protocol registration tests.
func newTestServer() (*nex.PRUDPServer, *nex.PRUDPEndPoint) {
	server := nex.NewPRUDPServer()

	endpoint := nex.NewPRUDPEndPoint(1)
	endpoint.ServerAccount = nex.NewAccount(types.NewPID(1), "Quazal Authentication", "password", false)

	server.BindPRUDPEndPoint(endpoint)
	server.LibraryVersions.SetDefault(nex.NewLibraryVersion(1, 1, 0))
	server.SessionKeyLength = 16
	server.AccessKey = "ridfebb9"

	return server, endpoint
}

// TestQuazalProtocolServer builds a NEX server and registers a Quazal
// (core) protocol on it, using the Ticket Granting protocol as an example.
func TestQuazalProtocolServer(t *testing.T) {
	_, endpoint := newTestServer()

	protocol := ticket_granting.NewProtocol()

	protocol.Login = func(err error, packet nex.PacketInterface, callID uint32, strUserName types.String) (*nex.RMCMessage, *nex.Error) {
		return nil, nil
	}

	endpoint.RegisterServiceProtocol(protocol)

	if protocol.Endpoint() != endpoint {
		t.Fatalf("expected TicketGranting protocol to be bound to the test endpoint")
	}
}

// TestNintendoProtocolServer builds a NEX server and registers a
// Nintendo-only protocol on it, using the DataStore protocol as an example.
func TestNintendoProtocolServer(t *testing.T) {
	_, endpoint := newTestServer()

	protocol := datastore.NewProtocol()

	endpoint.RegisterServiceProtocol(protocol)

	if protocol.Endpoint() != endpoint {
		t.Fatalf("expected DataStore protocol to be bound to the test endpoint")
	}
}
