// Package types implements all the types used by the MatchmakeExtension protocol
package types

import (
	"fmt"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// SimpleSearchParam is a type within the MatchmakeExtension protocol
type SimpleSearchParam struct {
	types.Structure
	ObjectID    types.UInt32
	OwnerPID    types.PID
	Conditions  types.List[SimpleSearchCondition]
	Code        types.String
	ResultRange types.ResultRange
	Datetime    types.DateTime
}

// WriteTo writes the SimpleSearchParam to the given writable
func (ssp SimpleSearchParam) WriteTo(writable types.Writable) {
	contentWritable := writable.CopyNew()

	ssp.ObjectID.WriteTo(contentWritable)
	ssp.OwnerPID.WriteTo(contentWritable)
	ssp.Conditions.WriteTo(contentWritable)
	ssp.Code.WriteTo(contentWritable)
	ssp.ResultRange.WriteTo(contentWritable)
	ssp.Datetime.WriteTo(contentWritable)

	content := contentWritable.Bytes()

	ssp.WriteHeaderTo(writable, uint32(len(content)))

	writable.Write(content)
}

// ExtractFrom extracts the SimpleSearchParam from the given readable
func (ssp *SimpleSearchParam) ExtractFrom(readable types.Readable) error {
	if err := ssp.ExtractHeaderFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam header. %s", err.Error())
	}

	if err := ssp.ObjectID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.ObjectID. %s", err.Error())
	}

	if err := ssp.OwnerPID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.OwnerPID. %s", err.Error())
	}

	if err := ssp.Conditions.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.Conditions. %s", err.Error())
	}

	if err := ssp.Code.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.Code. %s", err.Error())
	}

	if err := ssp.ResultRange.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.ResultRange. %s", err.Error())
	}

	if err := ssp.Datetime.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract SimpleSearchParam.Datetime. %s", err.Error())
	}

	return nil
}

// Copy returns a new copied instance of SimpleSearchParam
func (ssp SimpleSearchParam) Copy() types.RVType {
	copied := NewSimpleSearchParam()

	copied.StructureVersion = ssp.StructureVersion
	copied.ObjectID = ssp.ObjectID.Copy().(types.UInt32)
	copied.OwnerPID = ssp.OwnerPID.Copy().(types.PID)
	copied.Conditions = ssp.Conditions.Copy().(types.List[SimpleSearchCondition])
	copied.Code = ssp.Code.Copy().(types.String)
	copied.ResultRange = ssp.ResultRange.Copy().(types.ResultRange)
	copied.Datetime = ssp.Datetime.Copy().(types.DateTime)

	return copied
}

// Equals checks if the given SimpleSearchParam contains the same data as the current SimpleSearchParam
func (ssp SimpleSearchParam) Equals(o types.RVType) bool {
	if _, ok := o.(SimpleSearchParam); !ok {
		return false
	}

	other := o.(SimpleSearchParam)

	if ssp.StructureVersion != other.StructureVersion {
		return false
	}

	if !ssp.ObjectID.Equals(other.ObjectID) {
		return false
	}

	if !ssp.OwnerPID.Equals(other.OwnerPID) {
		return false
	}

	if !ssp.Conditions.Equals(other.Conditions) {
		return false
	}

	if !ssp.Code.Equals(other.Code) {
		return false
	}

	if !ssp.ResultRange.Equals(other.ResultRange) {
		return false
	}

	return ssp.Datetime.Equals(other.Datetime)
}

// CopyRef copies the current value of the SimpleSearchParam
// and returns a pointer to the new copy
func (ssp SimpleSearchParam) CopyRef() types.RVTypePtr {
	copied := ssp.Copy().(SimpleSearchParam)
	return &copied
}

// Deref takes a pointer to the SimpleSearchParam
// and dereferences it to the raw value.
// Only useful when working with an instance of RVTypePtr
func (ssp *SimpleSearchParam) Deref() types.RVType {
	return *ssp
}

// String returns the string representation of the SimpleSearchParam
func (ssp SimpleSearchParam) String() string {
	return ssp.FormatToString(0)
}

// FormatToString pretty-prints the SimpleSearchParam using the provided indentation level
func (ssp SimpleSearchParam) FormatToString(indentationLevel int) string {
	indentationValues := strings.Repeat("\t", indentationLevel+1)
	indentationEnd := strings.Repeat("\t", indentationLevel)

	var b strings.Builder

	b.WriteString("SimpleSearchParam{\n")
	fmt.Fprintf(&b, "%sObjectID: %s,\n", indentationValues, ssp.ObjectID)
	fmt.Fprintf(&b, "%sOwnerPID: %s,\n", indentationValues, ssp.OwnerPID.FormatToString(indentationLevel+1))
	fmt.Fprintf(&b, "%sConditions: %s,\n", indentationValues, ssp.Conditions)
	fmt.Fprintf(&b, "%sCode: %s,\n", indentationValues, ssp.Code)
	fmt.Fprintf(&b, "%sResultRange: %s,\n", indentationValues, ssp.ResultRange.FormatToString(indentationLevel+1))
	fmt.Fprintf(&b, "%sDatetime: %s,\n", indentationValues, ssp.Datetime.FormatToString(indentationLevel+1))
	fmt.Fprintf(&b, "%s}", indentationEnd)

	return b.String()
}

// NewSimpleSearchParam returns a new SimpleSearchParam
func NewSimpleSearchParam() SimpleSearchParam {
	return SimpleSearchParam{
		ObjectID:    types.NewUInt32(0),
		OwnerPID:    types.NewPID(0),
		Conditions:  types.NewList[SimpleSearchCondition](),
		Code:        types.NewString(""),
		ResultRange: types.NewResultRange(),
		Datetime:    types.NewDateTime(0),
	}

}
