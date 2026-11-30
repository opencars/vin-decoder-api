package service

import (
	"context"
	"testing"

	"github.com/opencars/vin-decoder-api/pkg/domain/command"
	"github.com/opencars/vin-decoder-api/pkg/domain/model"
)

type stubManufacturers struct{}

func (stubManufacturers) Create(*model.Manufacturer) error { return nil }

func (stubManufacturers) FindByWMI(string) (*model.Manufacturer, error) {
	return nil, model.ErrManufacturerNotFound
}

func TestInternalService_Decode_UnknownCountry(t *testing.T) {
	svc := NewInternalService(stubManufacturers{})

	res, err := svc.Decode(context.Background(), &command.DecodeVINInternal{
		Items: []command.Item{{VIN: "AP1ZZZ4FX8N039867"}},
	})
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(res.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(res.Results))
	}

	if got := res.Results[0].Vehicle.Country; got != "" {
		t.Fatalf("country = %q, want empty", got)
	}
}
