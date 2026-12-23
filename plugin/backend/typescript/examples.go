// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

// exampleView is what an example shows: a list (or a get) of the service.
type exampleView struct {
	Method *methodView
	List   bool
}

func (g *gen) exampleView(v *sdkView, s *svcView) *exampleView {
	for _, kind := range []string{"list", "get"} {
		for _, m := range s.Methods {
			if string(m.M.Kind) == kind && len(m.Required) == 0 {
				return &exampleView{Method: m, List: m.Paged}
			}
		}
	}
	return &exampleView{}
}
