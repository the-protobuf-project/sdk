// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// declared.go answers whether kiln's graph declares a name at all, so a
// service that sdk.yaml names but that is a message, a field or a method is
// refused as "not a service" and not as missing.

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
)

// declares reports whether the graph declares name: a message, a field, a
// oneof, an extension, an enum, an enum value or a method.
func (k *kiln) declares(name string) bool {
	if k.names == nil {
		k.names = map[string]bool{}
		for i := range k.ir.Files {
			f := &k.ir.Files[i]
			for j := range f.Enums {
				k.addEnum(&f.Enums[j])
			}
			for j := range f.Extensions {
				k.names[f.Extensions[j].Name] = true
			}
			for _, s := range f.Services {
				for j := range s.Methods {
					k.names[s.Methods[j].Name] = true
				}
			}
			walkGraph(f.Messages, func(m *irv1.Message) {
				k.names[m.Name] = true
				for _, fd := range m.Fields {
					k.names[fd.Name] = true
				}
				for _, fd := range m.Extensions {
					k.names[fd.Name] = true
				}
				for _, o := range m.Oneofs {
					k.names[m.Name+"."+o.Name] = true
				}
				for j := range m.Enums {
					k.addEnum(&m.Enums[j])
				}
			})
		}
	}
	return k.names[name]
}

// addEnum records an enum and its values (named in the scope of the enum).
func (k *kiln) addEnum(e *irv1.Enum) {
	k.names[e.Name] = true
	for _, v := range e.Values {
		k.names[v.Name] = true
	}
}
