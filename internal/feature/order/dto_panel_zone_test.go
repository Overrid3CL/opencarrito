package order

import (
	"encoding/json"
	"strings"
	"testing"
)

// Escenario «Detalle en el panel»: el DTO del pedido lleva zona y peso.
func TestPanelOrderDTO_ZonaYPeso(t *testing.T) {
	o := Order{ID: "o1", ShippingMethod: "delivery", ShippingZoneName: "Santiago", ShippingWeightGrams: 500}
	dto := toPanelOrder(o, nil, false)
	if dto.ShippingZone != "Santiago" || dto.ShippingGrams != 500 {
		t.Fatalf("dto %+v", dto)
	}
	raw, err := json.Marshal(dto)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"shippingZone":"Santiago"`) || !strings.Contains(string(raw), `"shippingWeightGrams":500`) {
		t.Fatalf("json %s", raw)
	}
	flat := toPanelOrder(Order{ID: "o2", ShippingMethod: "delivery"}, nil, false)
	if flat.ShippingZone != "" || flat.ShippingGrams != 0 {
		t.Fatalf("costo fijo %+v", flat)
	}
}
