// Package protocol implements the Privileges protocol
package protocol

import (
	"fmt"
	"slices"

	nex "github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/ProtariumNetwork/nex-protocols-go/v2/globals"
)

// Method IDs follow the order of the DDL embedded in the client (OnlineSDK 1.4.12).
// Only GetPrivileges and GetPrivilegeRemainDuration have handlers: the layouts of PrivilegeGroup and PrivilegeEx are not known yet.
const (
	// ProtocolID is the protocol ID for the Privileges protocol
	ProtocolID = 0x23

	// MethodGetPrivileges is the method ID for the method GetPrivileges
	MethodGetPrivileges = 0x1

	// MethodActivateKey is the method ID for the method ActivateKey
	MethodActivateKey = 0x2

	// MethodActivateKeyWithExpectedPrivileges is the method ID for the method ActivateKeyWithExpectedPrivileges
	MethodActivateKeyWithExpectedPrivileges = 0x3

	// MethodGetPrivilegeRemainDuration is the method ID for the method GetPrivilegeRemainDuration
	MethodGetPrivilegeRemainDuration = 0x4

	// MethodGetExpiredPrivileges is the method ID for the method GetExpiredPrivileges
	MethodGetExpiredPrivileges = 0x5

	// MethodGetPrivilegesEx is the method ID for the method GetPrivilegesEx
	MethodGetPrivilegesEx = 0x6
)

// Protocol stores all the RMC method handlers for the Privileges protocol and listens for requests
type Protocol struct {
	endpoint                   nex.EndpointInterface
	GetPrivileges              func(err error, packet nex.PacketInterface, callID uint32, localeCode types.String) (*nex.RMCMessage, *nex.Error)
	GetPrivilegeRemainDuration func(err error, packet nex.PacketInterface, callID uint32, privilegeID types.UInt32) (*nex.RMCMessage, *nex.Error)
	Patches                    nex.ServiceProtocol
	PatchedMethods             []uint32
}

// Interface implements the methods present on the Privileges protocol struct
type Interface interface {
	Endpoint() nex.EndpointInterface
	SetEndpoint(endpoint nex.EndpointInterface)
	SetHandlerGetPrivileges(handler func(err error, packet nex.PacketInterface, callID uint32, localeCode types.String) (*nex.RMCMessage, *nex.Error))
	SetHandlerGetPrivilegeRemainDuration(handler func(err error, packet nex.PacketInterface, callID uint32, privilegeID types.UInt32) (*nex.RMCMessage, *nex.Error))
}

// Endpoint returns the endpoint implementing the protocol
func (protocol *Protocol) Endpoint() nex.EndpointInterface {
	return protocol.endpoint
}

// SetEndpoint sets the endpoint implementing the protocol
func (protocol *Protocol) SetEndpoint(endpoint nex.EndpointInterface) {
	protocol.endpoint = endpoint
}

// SetHandlerGetPrivileges sets the handler for the GetPrivileges method
func (protocol *Protocol) SetHandlerGetPrivileges(handler func(err error, packet nex.PacketInterface, callID uint32, localeCode types.String) (*nex.RMCMessage, *nex.Error)) {
	protocol.GetPrivileges = handler
}

// SetHandlerGetPrivilegeRemainDuration sets the handler for the GetPrivilegeRemainDuration method
func (protocol *Protocol) SetHandlerGetPrivilegeRemainDuration(handler func(err error, packet nex.PacketInterface, callID uint32, privilegeID types.UInt32) (*nex.RMCMessage, *nex.Error)) {
	protocol.GetPrivilegeRemainDuration = handler
}

// HandlePacket sends the packet to the correct RMC method handler
func (protocol *Protocol) HandlePacket(packet nex.PacketInterface) {
	message := packet.RMCMessage()

	if !message.IsRequest || message.ProtocolID != ProtocolID {
		return
	}

	if protocol.Patches != nil && slices.Contains(protocol.PatchedMethods, message.MethodID) {
		protocol.Patches.HandlePacket(packet)
		return
	}

	switch message.MethodID {
	case MethodGetPrivileges:
		protocol.handleGetPrivileges(packet)
	case MethodGetPrivilegeRemainDuration:
		protocol.handleGetPrivilegeRemainDuration(packet)
	default:
		errMessage := fmt.Sprintf("Unsupported Privileges method ID: %#v\n", message.MethodID)
		err := nex.NewError(nex.ResultCodes.Core.NotImplemented, errMessage)

		globals.RespondError(packet, ProtocolID, err)
		globals.Logger.Warning(err.Message)
	}
}

// NewProtocol returns a new Privileges protocol
func NewProtocol() *Protocol {
	return &Protocol{}
}
