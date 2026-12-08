// Package protocol implements Just Dance 2014's PlaylistProtocol (World Dance Floor rounds).
// Layouts were read from the game's serializers; later titles add fields and are not covered.
package protocol

import namedrmc "github.com/ProtariumNetwork/nex-protocols-go/v2/quazal/named-rmc"

// ProtocolName is the name used on the wire
const ProtocolName = "PlaylistProtocol"

// SongChoice is a vote candidate
type SongChoice struct {
	SongID uint64
	Mojo   uint16
}

// VoteResult is the share of votes of a song
type VoteResult struct {
	SongID  uint64
	Percent uint8
}

// PlaylistData describes the current round. SongID is (JD version << 32) | StringID(MapName).
// The deltas are in units of 10 ms from IntroStartTime (Unix ms).
type PlaylistData struct {
	SongID                  uint64
	ThemeType               uint8
	VoteForSong             bool
	Mojo                    uint16
	ScoreRequestFrequency   uint8
	IntroStartTime          uint64
	StartSongDelta          uint16
	StopSongDelta           uint16
	RecapStartDelta         uint16
	SessionResultStartDelta uint16
	SessionToWorldDelta     uint16
	WorldResultStopDelta    uint16
	LastVoteDelta           uint16
	RequestUnlockDelta      uint16
	ResetScoreDelta         uint16
	RequestPlaylistDelta    uint16
	UnlockCurrent           uint32
	UnlockTarget            uint32
	UnlockLast              uint64
	VoteSelection           []SongChoice
	VoteResults             []VoteResult
	CommunityNames          []string
}

// WriteTo encodes the structure
func (d PlaylistData) WriteTo(w *namedrmc.Writer) {
	w.U64(d.SongID)
	w.U8(d.ThemeType)
	w.Bool(d.VoteForSong)
	w.U16(d.Mojo)
	w.U8(d.ScoreRequestFrequency)
	w.U64(d.IntroStartTime)
	for _, v := range []uint16{d.StartSongDelta, d.StopSongDelta, d.RecapStartDelta, d.SessionResultStartDelta, d.SessionToWorldDelta,
		d.WorldResultStopDelta, d.LastVoteDelta, d.RequestUnlockDelta, d.ResetScoreDelta, d.RequestPlaylistDelta} {
		w.U16(v)
	}
	w.U32(d.UnlockCurrent)
	w.U32(d.UnlockTarget)
	w.U64(d.UnlockLast)
	w.U32(uint32(len(d.VoteSelection)))
	for _, c := range d.VoteSelection {
		w.U64(c.SongID)
		w.U16(c.Mojo)
	}
	w.U32(uint32(len(d.VoteResults)))
	for _, v := range d.VoteResults {
		w.U64(v.SongID)
		w.U8(v.Percent)
	}
	w.U32(uint32(len(d.CommunityNames)))
	for _, name := range d.CommunityNames {
		w.String(name)
	}
}

// Protocol holds the method handlers
type Protocol struct {
	GetServerTime   func() uint64 // Unix ms
	GetPlaylistData func() PlaylistData
	VoteForNextSong func(index uint32)
	SendStars       func(stars uint32, country uint16)
}

// Handle answers a request of this protocol. ok is false if the method is not implemented.
func (p *Protocol) Handle(req *namedrmc.Request) (response []byte, ok bool) {
	r, w := req.Params, &namedrmc.Writer{}
	switch {
	case req.Method == ProtocolName+"::GetServerTime_V1" && p.GetServerTime != nil:
		w.U64(p.GetServerTime())
	case req.Method == ProtocolName+"::GetPlaylistData_V1" && p.GetPlaylistData != nil:
		p.GetPlaylistData().WriteTo(w)
	case req.Method == ProtocolName+"::VoteForNextSong_V1" && p.VoteForNextSong != nil:
		if index := r.U32(); r.Err == nil {
			p.VoteForNextSong(index)
		}
	case req.Method == ProtocolName+"::SendStars_V2" && p.SendStars != nil:
		if stars, country := r.U32(), r.U16(); r.Err == nil {
			p.SendStars(stars, country)
		}
	default:
		return nil, false
	}
	if r.Err != nil {
		return nil, false
	}
	return req.Success(w.Data), true
}
