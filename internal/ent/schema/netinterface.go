package schema

import "entgo.io/ent"

// NetInterface holds the schema definition for the NetInterface entity.
type NetInterface struct {
	ent.Schema
}

// Fields of the NetInterface.
func (NetInterface) Fields() []ent.Field {
	return nil
}

// Edges of the NetInterface.
func (NetInterface) Edges() []ent.Edge {
	return nil
}
