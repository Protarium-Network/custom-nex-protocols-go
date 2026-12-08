// Package types implements all the types used by the PrivilegeEx protocol
package types

import (
	"fmt"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// PrivilegeEx is a type within the PrivilegeEx protocol
type PrivilegeEx struct {
	types.Structure
	ID          types.UInt32
	Description types.String
	Duration    types.SInt32
}

// WriteTo writes the PrivilegeEx to the given writable
func (p PrivilegeEx) WriteTo(writable types.Writable) {
	contentWritable := writable.CopyNew()

	p.ID.WriteTo(contentWritable)
	p.Description.WriteTo(contentWritable)
	p.Duration.WriteTo(contentWritable)

	content := contentWritable.Bytes()

	p.WriteHeaderTo(writable, uint32(len(content)))

	writable.Write(content)
}

// ExtractFrom extracts the PrivilegeEx from the given readable
func (p *PrivilegeEx) ExtractFrom(readable types.Readable) error {
	if err := p.ExtractHeaderFrom(readable); err != nil {
		return fmt.Errorf("failed to extract PrivilegeEx header. %s", err.Error())
	}

	if err := p.ID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract PrivilegeEx.ID. %s", err.Error())
	}

	if err := p.Description.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract PrivilegeEx.Description. %s", err.Error())
	}

	if err := p.Duration.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract PrivilegeEx.Duration. %s", err.Error())
	}

	return nil
}

// Copy returns a new copied instance of PrivilegeEx
func (p PrivilegeEx) Copy() types.RVType {
	copied := NewPrivilegeEx()

	copied.StructureVersion = p.StructureVersion
	copied.ID = p.ID.Copy().(types.UInt32)
	copied.Description = p.Description.Copy().(types.String)
	copied.Duration = p.Duration.Copy().(types.SInt32)

	return copied
}

// Equals checks if the given PrivilegeEx contains the same data as the current PrivilegeEx
func (p PrivilegeEx) Equals(o types.RVType) bool {
	other, ok := o.(PrivilegeEx)

	return ok &&
		p.StructureVersion == other.StructureVersion &&
		p.ID.Equals(other.ID) &&
		p.Description.Equals(other.Description) &&
		p.Duration.Equals(other.Duration)
}

// CopyRef copies the current value of the PrivilegeEx
// and returns a pointer to the new copy
func (p PrivilegeEx) CopyRef() types.RVTypePtr {
	copied := p.Copy().(PrivilegeEx)
	return &copied
}

// Deref takes a pointer to the PrivilegeEx
// and dereferences it to the raw value.
// Only useful when working with an instance of RVTypePtr
func (p *PrivilegeEx) Deref() types.RVType {
	return *p
}

// String returns the string representation of the PrivilegeEx
func (p PrivilegeEx) String() string {
	return p.FormatToString(0)
}

// FormatToString pretty-prints the PrivilegeEx using the provided indentation level
func (p PrivilegeEx) FormatToString(indentationLevel int) string {
	indentationValues := strings.Repeat("\t", indentationLevel+1)
	indentationEnd := strings.Repeat("\t", indentationLevel)

	return fmt.Sprintf("PrivilegeEx{\n%sID: %s,\n%sDescription: %s,\n%sDuration: %s\n%s}", indentationValues, p.ID, indentationValues, p.Description, indentationValues, p.Duration, indentationEnd,
	)
}

// NewPrivilegeEx returns a new PrivilegeEx
func NewPrivilegeEx() PrivilegeEx {
	return PrivilegeEx{
		ID:          types.NewUInt32(0),
		Description: types.NewString(""),
		Duration:    types.NewSInt32(0),
	}
}
