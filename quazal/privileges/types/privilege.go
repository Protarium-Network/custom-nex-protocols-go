// Package types implements all the types used by the Privileges protocol
package types

import (
	"fmt"
	"strings"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// Privilege is a type within the Privileges protocol
type Privilege struct {
	types.Structure
	ID          types.UInt32
	Description types.String
}

// WriteTo writes the Privilege to the given writable
func (p Privilege) WriteTo(writable types.Writable) {
	contentWritable := writable.CopyNew()

	p.ID.WriteTo(contentWritable)
	p.Description.WriteTo(contentWritable)

	content := contentWritable.Bytes()

	p.WriteHeaderTo(writable, uint32(len(content)))

	writable.Write(content)
}

// ExtractFrom extracts the Privilege from the given readable
func (p *Privilege) ExtractFrom(readable types.Readable) error {
	if err := p.ExtractHeaderFrom(readable); err != nil {
		return fmt.Errorf("failed to extract Privilege header. %s", err.Error())
	}

	if err := p.ID.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract Privilege.ID. %s", err.Error())
	}

	if err := p.Description.ExtractFrom(readable); err != nil {
		return fmt.Errorf("failed to extract Privilege.Description. %s", err.Error())
	}

	return nil
}

// Copy returns a new copied instance of Privilege
func (p Privilege) Copy() types.RVType {
	copied := NewPrivilege()

	copied.StructureVersion = p.StructureVersion
	copied.ID = p.ID.Copy().(types.UInt32)
	copied.Description = p.Description.Copy().(types.String)

	return copied
}

// Equals checks if the given Privilege contains the same data as the current Privilege
func (p Privilege) Equals(o types.RVType) bool {
	other, ok := o.(Privilege)

	return ok && p.StructureVersion == other.StructureVersion && p.ID.Equals(other.ID) && p.Description.Equals(other.Description)
}

// CopyRef copies the current value of the Privilege
// and returns a pointer to the new copy
func (p Privilege) CopyRef() types.RVTypePtr {
	copied := p.Copy().(Privilege)
	return &copied
}

// Deref takes a pointer to the Privilege
// and dereferences it to the raw value.
// Only useful when working with an instance of RVTypePtr
func (p *Privilege) Deref() types.RVType {
	return *p
}

// String returns the string representation of the Privilege
func (p Privilege) String() string {
	return p.FormatToString(0)
}

// FormatToString pretty-prints the Privilege using the provided indentation level
func (p Privilege) FormatToString(indentationLevel int) string {
	indentationValues := strings.Repeat("\t", indentationLevel+1)
	indentationEnd := strings.Repeat("\t", indentationLevel)

	return fmt.Sprintf("Privilege{\n%sID: %s,\n%sDescription: %s\n%s}", indentationValues, p.ID, indentationValues, p.Description, indentationEnd)
}

// NewPrivilege returns a new Privilege
func NewPrivilege() Privilege {
	return Privilege{
		ID:          types.NewUInt32(0),
		Description: types.NewString(""),
	}
}
