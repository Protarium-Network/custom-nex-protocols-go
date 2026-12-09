// Package types implements all the types used by the Ranking protocol
package types

import (
	"fmt"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// CompetitionRankingInfo is a type within the Ranking protocol
type CompetitionRankingInfo struct {
	types.Structure
	ID                   types.UInt32
	NumberOfParticipants types.UInt32
	TeamScores           types.List[types.UInt32]
}

// WriteTo writes the CompetitionRankingInfo to the given writable
func (cri CompetitionRankingInfo) WriteTo(writable types.Writable) {
	contentWritable := writable.CopyNew()

	cri.ID.WriteTo(contentWritable)
	cri.NumberOfParticipants.WriteTo(contentWritable)
	cri.TeamScores.WriteTo(contentWritable)

	content := contentWritable.Bytes()

	cri.WriteHeaderTo(writable, uint32(len(content)))

	writable.Write(content)
}

// ExtractFrom extracts the CompetitionRankingInfo from the given readable
func (cri *CompetitionRankingInfo) ExtractFrom(readable types.Readable) error {
	if err := cri.ExtractHeaderFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingInfo header. %s", err.Error())
	}

	if err := cri.ID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingInfo.ID. %s", err.Error())
	}

	if err := cri.NumberOfParticipants.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingInfo.NumberOfParticipants. %s", err.Error())
	}

	if err := cri.TeamScores.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingInfo.TeamScores. %s", err.Error())
	}

	return nil
}

// Copy returns a new copied instance of CompetitionRankingInfo
func (cri CompetitionRankingInfo) Copy() types.RVType {
	copied := NewCompetitionRankingInfo()

	copied.StructureVersion = cri.StructureVersion
	copied.ID = cri.ID.Copy().(types.UInt32)
	copied.NumberOfParticipants = cri.NumberOfParticipants.Copy().(types.UInt32)
	copied.TeamScores = cri.TeamScores.Copy().(types.List[types.UInt32])

	return copied
}

// Equals checks if the given CompetitionRankingInfo contains the same data as the current CompetitionRankingInfo
func (cri CompetitionRankingInfo) Equals(o types.RVType) bool {
	if _, ok := o.(CompetitionRankingInfo); !ok {
		return false
	}

	other := o.(CompetitionRankingInfo)

	if cri.StructureVersion != other.StructureVersion {
		return false
	}

	if !cri.ID.Equals(other.ID) {
		return false
	}

	if !cri.NumberOfParticipants.Equals(other.NumberOfParticipants) {
		return false
	}

	return cri.TeamScores.Equals(other.TeamScores)
}

// CopyRef copies the current value of the CompetitionRankingInfo
// and returns a pointer to the new copy
func (cri CompetitionRankingInfo) CopyRef() types.RVTypePtr {
	copied := cri.Copy().(CompetitionRankingInfo)
	return &copied
}

// Deref takes a pointer to the CompetitionRankingInfo
// and dereferences it to the raw value.
// Only useful when working with an instance of RVTypePtr
func (cri *CompetitionRankingInfo) Deref() types.RVType {
	return *cri
}

// String returns the string representation of the CompetitionRankingInfo
func (cri CompetitionRankingInfo) String() string {
	return cri.FormatToString(0)
}

// FormatToString pretty-prints the CompetitionRankingInfo using the provided indentation level
func (cri CompetitionRankingInfo) FormatToString(indentationLevel int) string {
	indentationValues := strings.Repeat("\t", indentationLevel+1)
	indentationEnd := strings.Repeat("\t", indentationLevel)

	var b strings.Builder

	b.WriteString("CompetitionRankingInfo{\n")
	fmt.Fprintf(&b, "%sID: %s,\n", indentationValues, cri.ID)
	fmt.Fprintf(&b, "%sNumberOfParticipants: %s,\n", indentationValues, cri.NumberOfParticipants)
	fmt.Fprintf(&b, "%sTeamScores: %s,\n", indentationValues, cri.TeamScores)
	fmt.Fprintf(&b, "%s}", indentationEnd)

	return b.String()
}

// NewCompetitionRankingInfo returns a new CompetitionRankingInfo
func NewCompetitionRankingInfo() CompetitionRankingInfo {
	return CompetitionRankingInfo{
		ID:                   types.NewUInt32(0),
		NumberOfParticipants: types.NewUInt32(0),
		TeamScores:           types.NewList[types.UInt32](),
	}
}
Tous les anciens `Unknown`, `Unknown2` et `Unknown3` ont été supprimés. Le code utilise maintenant les trois champs déclarés dans ta structure.
