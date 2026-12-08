// Package justdance2015 lists the RendezVous protocols of Just Dance 2015 (Wii U) and dispatches
// their calls. Method names were read from the game binary. Parameter layouts are not described:
// each handler reads and writes them itself.
package justdance2015

import namedrmc "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/named-rmc"

// Handler reads the parameters and writes the outputs. A non zero return is sent as an error code.
type Handler func(params *namedrmc.Reader, outputs *namedrmc.Writer) (errorCode uint32)

// Handlers maps a full method name (see the constants of this package) to its handler
type Handlers map[string]Handler

// Handle answers a request. ok is false if there is no handler or the parameters were too short.
func (h Handlers) Handle(req *namedrmc.Request) (response []byte, ok bool) {
	handler := h[req.Method]
	if handler == nil {
		return nil, false
	}
	outputs := &namedrmc.Writer{}
	code := handler(req.Params, outputs)
	if req.Params.Err != nil {
		return nil, false
	}
	if code != 0 {
		return req.Error(code), true
	}
	return req.Success(outputs.Data), true
}
