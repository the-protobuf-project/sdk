// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// select.go selects the services of the SDK: sdk.yaml's, or those of the
// files to generate.

import (
	"errors"
	"fmt"

	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// selectServices resolves sdk.yaml's services (from any file of the input,
// reference images included), or, without any, every service of the files
// to generate.
func (b *builder) selectServices(toGenerate []string) error {
	k, err := b.kiln()
	if err != nil {
		return err
	}
	if len(b.cfg.Services) == 0 {
		for _, p := range toGenerate {
			f := k.files[p]
			if f == nil {
				continue
			}
			for i := range f.Services {
				b.services = append(b.services, &f.Services[i])
			}
		}
		if len(b.services) == 0 {
			return errors.New("sdk: no services: the files generated declare none; list them under services: in sdk.yaml (services of reference images too)")
		}
		for _, s := range b.services {
			b.cfg.Services = append(b.cfg.Services, config.Service{Proto: s.Name})
		}
		return nil
	}
	for _, s := range b.cfg.Services {
		gs := k.services[s.Proto]
		if gs == nil {
			if k.declares(s.Proto) {
				return fmt.Errorf("sdk: services: %s is not a service", s.Proto)
			}
			return fmt.Errorf("sdk: services: %s is not in the input; generate its module, or add the module's image under source.references", s.Proto)
		}
		b.services = append(b.services, gs)
	}
	return nil
}

// serviceFile is the file that declares a service.
func (k *kiln) serviceFile(s *irv1.Service) *irv1.File { return k.files[k.fileOf[s.Name]] }
