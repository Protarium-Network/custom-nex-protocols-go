// Package types implements all the types used by the Ranking protocol
package types

import (
	"fmt"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// CompetitionRankingUploadScoreParam is a type within the Ranking protocol
type CompetitionRankingUploadScoreParam struct {
	types.Structure
	ID            types.UInt32
	SeasonID      types.UInt32
	Unknown       types.UInt32
	Score         types.UInt32
	TeamID        types.UInt8
	TeamScore     types.UInt32
	IsFirstUpload types.Bool
	Metadata      types.QBuffer
}

// WriteTo writes the CompetitionRankingUploadScoreParam to the given writable
func (crusp CompetitionRankingUploadScoreParam) WriteTo(writable types.Writable) {
	contentWritable := writable.CopyNew()

	crusp.ID.WriteTo(contentWritable)
	crusp.SeasonID.WriteTo(contentWritable)
	crusp.Unknown.WriteTo(contentWritable)
	crusp.Score.WriteTo(contentWritable)
	crusp.TeamID.WriteTo(contentWritable)
	crusp.TeamScore.WriteTo(contentWritable)
	crusp.IsFirstUpload.WriteTo(contentWritable)
	crusp.Metadata.WriteTo(contentWritable)

	content := contentWritable.Bytes()

	crusp.WriteHeaderTo(writable, uint32(len(content)))

	writable.Write(content)
}

// ExtractFrom extracts the CompetitionRankingUploadScoreParam from the given readable
func (crusp *CompetitionRankingUploadScoreParam) ExtractFrom(readable types.Readable) error {
	if err := crusp.ExtractHeaderFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam header. %s", err.Error())
	}

	if err := crusp.ID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.ID. %s", err.Error())
	}

	if err := crusp.SeasonID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.SeasonID. %s", err.Error())
	}

	if err := crusp.Unknown.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.Unknown. %s", err.Error())
	}

	if err := crusp.Score.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.Score. %s", err.Error())
	}

	if err := crusp.TeamID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.TeamID. %s", err.Error())
	}

	if err := crusp.TeamScore.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.TeamScore. %s", err.Error())
	}

	if err := crusp.IsFirstUpload.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.IsFirstUpload. %s", err.Error())
	}

	if err := crusp.Metadata.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract CompetitionRankingUploadScoreParam.Metadata. %s", err.Error())
	}

	return nil
}

// Copy returns a new copied instance of CompetitionRankingUploadScoreParam
func (crusp CompetitionRankingUploadScoreParam) Copy() types.RVType {
	copied := NewCompetitionRankingUploadScoreParam()

	copied.StructureVersion = crusp.StructureVersion
	copied.ID = crusp.ID.Copy().(types.UInt32)
	copied.SeasonID = crusp.SeasonID.Copy().(types.UInt32)
	copied.Unknown = crusp.Unknown.Copy().(types.UInt32)
	copied.Score = crusp.Score.Copy().(types.UInt32)
	copied.TeamID = crusp.TeamID.Copy().(types.UInt8)
	copied.TeamScore = crusp.TeamScore.Copy().(types.UInt32)
	copied.IsFirstUpload = crusp.IsFirstUpload.Copy().(types.Bool)
	copied.Metadata = crusp.Metadata.Copy().(types.QBuffer)

	return copied
}

// Equals checks if the given CompetitionRankingUploadScoreParam contains the same data
func (crusp CompetitionRankingUploadScoreParam) Equals(o types.RVType) bool {
	if _, ok := o.(CompetitionRankingUploadScoreParam); !ok {
		return false
	}

	other := o.(CompetitionRankingUploadScoreParam)

	if crusp.StructureVersion != other.StructureVersion {
		return false
	}

	if !crusp.ID.Equals(other.ID) {
		return false
	}

	if !crusp.SeasonID.Equals(other.SeasonID) {
		return false
	}

	if !crusp.Unknown.Equals(other.Unknown) {
		return false
	}

	if !crusp.Score.Equals(other.Score) {
		return false
	}

	if !crusp.TeamID.Equals(other.TeamID) {
		return false
	}

	if !crusp.TeamScore.Equals(other.TeamScore) {
		return false
	}

	if !crusp.IsFirstUpload.Equals(other.IsFirstUpload) {
		return false
	}

	return crusp.Metadata.Equals(other.Metadata)
}

// CopyRef copies the current value and returns a pointer to the new copy
func (crusp CompetitionRankingUploadScoreParam) CopyRef() types.RVTypePtr {
	copied := crusp.Copy().(CompetitionRankingUploadScoreParam)
	return &copied
}

// Deref takes a pointer and dereferences it to the raw value
func (crusp *CompetitionRankingUploadScoreParam) Deref() types.RVType {
	return *crusp
}

// String returns the string representation
func (crusp CompetitionRankingUploadScoreParam) String() string {
	return crusp.FormatToString(0)
}

// FormatToString pretty-prints the CompetitionRankingUploadScoreParam
func (crusp CompetitionRankingUploadScoreParam) FormatToString(indentationLevel int) string {
	indentationValues := strings.Repeat("\t", indentationLevel+1)
	indentationEnd := strings.Repeat("\t", indentationLevel)

	var b strings.Builder

	b.WriteString("CompetitionRankingUploadScoreParam{\n")
	fmt.Fprintf(&b, "%sID: %s,\n", indentationValues, crusp.ID)
	fmt.Fprintf(&b, "%sSeasonID: %s,\n", indentationValues, crusp.SeasonID)
	fmt.Fprintf(&b, "%sUnknown: %s,\n", indentationValues, crusp.Unknown)
	fmt.Fprintf(&b, "%sScore: %s,\n", indentationValues, crusp.Score)
	fmt.Fprintf(&b, "%sTeamID: %s,\n", indentationValues, crusp.TeamID)
	fmt.Fprintf(&b, "%sTeamScore: %s,\n", indentationValues, crusp.TeamScore)
	fmt.Fprintf(&b, "%sIsFirstUpload: %s,\n", indentationValues, crusp.IsFirstUpload)
	fmt.Fprintf(&b, "%sMetadata: %s,\n", indentationValues, crusp.Metadata)
	fmt.Fprintf(&b, "%s}", indentationEnd)

	return b.String()
}

// NewCompetitionRankingUploadScoreParam returns a new CompetitionRankingUploadScoreParam
func NewCompetitionRankingUploadScoreParam() CompetitionRankingUploadScoreParam {
	return CompetitionRankingUploadScoreParam{
		ID:            types.NewUInt32(0),
		SeasonID:      types.NewUInt32(0),
		Unknown:       types.NewUInt32(0),
		Score:         types.NewUInt32(0),
		TeamID:        types.NewUInt8(0),
		TeamScore:     types.NewUInt32(0),
		IsFirstUpload: types.NewBool(false),
		Metadata:      types.NewQBuffer(nil),
	}
}
