package server

import (
	"go.einride.tech/aip/fieldbehavior"
	"google.golang.org/protobuf/proto"
)

func validatorFunc(req any) error {
	if msg, ok := req.(proto.Message); ok {
		if err := fieldbehavior.ValidateRequiredFields(msg); err != nil {
			return err
		}
	}
	return nil
}
