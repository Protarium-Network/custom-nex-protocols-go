// Package protocol implements the Privileges protocol
package protocol

import (
	"fmt"

	nex "github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	"github.com/ProtariumNetwork/nex-protocols-go/v2/globals"
)

func (protocol *Protocol) handleGetPrivileges(packet nex.PacketInterface) {
	if protocol.GetPrivileges == nil {
		err := nex.NewError(nex.ResultCodes.Core.NotImplemented, "Privileges::GetPrivileges not implemented")

		globals.Logger.Warning(err.Message)
		globals.RespondError(packet, ProtocolID, err)

		return
	}

	request := packet.RMCMessage()
	callID := request.CallID
	parameters := request.Parameters
	endpoint := packet.Sender().Endpoint()
	parametersStream := nex.NewByteStreamIn(parameters, endpoint.LibraryVersions(), endpoint.ByteStreamSettings())

	var localeCode types.String

	err := localeCode.ExtractFrom(parametersStream)
	if err != nil {
		_, rmcError := protocol.GetPrivileges(fmt.Errorf("failed to read localeCode from parameters. %s", err.Error()), packet, callID, localeCode)
		if rmcError != nil {
			globals.RespondError(packet, ProtocolID, rmcError)
		}

		return
	}

	rmcMessage, rmcError := protocol.GetPrivileges(nil, packet, callID, localeCode)
	if rmcError != nil {
		globals.RespondError(packet, ProtocolID, rmcError)
		return
	}

	globals.Respond(packet, rmcMessage)
}
