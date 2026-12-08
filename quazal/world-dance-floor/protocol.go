// Package protocol implements Just Dance 2014's WorldDanceFloorProtocol (live scores).
// Layouts were read from the game's serializers; later titles differ.
package protocol

import namedrmc "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/named-rmc"

// ProtocolName is the name used on the wire
const ProtocolName = "WorldDanceFloorProtocol"

// Poll is the request of UpdateAndPoll. The meaning of Unknown1 and Unknown2 is not known.
type Poll struct {
	Unknown1          uint32
	ScoreIncrement    uint32
	Unknown2          uint32
	StarScore         uint32 // guessed
	EnableCommunities bool
	EnableTop         bool
}

// Member is a dancer of the session
type Member struct {
	PID       [16]byte
	Rank      uint32
	Community int32 // -1 for none
	Score     uint32
}

// Community is a community total
type Community struct{ ID, Size, Score uint32 }

// TopEntry is a line of the world ranking
type TopEntry struct {
	PID         [16]byte
	Rank, Score uint32
}

// DanceFloor is the response of UpdateAndPoll
type DanceFloor struct {
	Players     uint32 // guessed
	Rank        uint32 // guessed
	Members     []Member
	Unknown     uint32
	Communities []Community
	Top         []TopEntry
}

// WriteTo encodes the structure
func (d DanceFloor) WriteTo(w *namedrmc.Writer) {
	w.U32(d.Players)
	w.U32(d.Rank)
	w.U32(uint32(len(d.Members)))
	for _, m := range d.Members {
		w.PID(m.PID)
		w.U32(m.Rank)
		w.U32(uint32(m.Community))
		w.U32(m.Score)
	}
	w.U32(d.Unknown)
	w.U32(uint32(len(d.Communities)))
	for _, c := range d.Communities {
		w.U32(c.ID)
		w.U32(c.Size)
		w.U32(c.Score)
	}
	w.U32(uint32(len(d.Top)))
	for _, t := range d.Top {
		w.PID(t.PID)
		w.U32(t.Rank)
		w.U32(t.Score)
	}
}

// Protocol holds the method handlers
type Protocol struct {
	UpdateAndPoll      func(poll Poll) DanceFloor
	GetNumberOfPlayers func() uint32
}

// Handle answers a request of this protocol. ok is false if the method is not implemented.
func (p *Protocol) Handle(req *namedrmc.Request) (response []byte, ok bool) {
	r, w := req.Params, &namedrmc.Writer{}
	switch {
	case req.Method == ProtocolName+"::UpdateAndPoll_V1" && p.UpdateAndPoll != nil:
		poll := Poll{r.U32(), r.U32(), r.U32(), r.U32(), r.Bool(), r.Bool()}
		if r.Err != nil {
			return nil, false
		}
		p.UpdateAndPoll(poll).WriteTo(w)
	case req.Method == ProtocolName+"::GetNumberOfPlayersAcrossPlatforms_V1" && p.GetNumberOfPlayers != nil:
		w.U32(p.GetNumberOfPlayers())
	default:
		return nil, false
	}
	return req.Success(w.Data), true
}
