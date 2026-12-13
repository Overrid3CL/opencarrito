package publicapi

import (
	"log/slog"
	"net/http"

	"github.com/Overrid3CL/opencarrito/internal/feature/store"
	"github.com/Overrid3CL/opencarrito/internal/platform/amount"
	"github.com/Overrid3CL/opencarrito/internal/platform/httpx"
)

type configResponse struct {
	Store struct {
		Name string `json:"name"`
	} `json:"store"`
	Livemode bool   `json:"livemode"`
	Currency string `json:"currency"`
	Shipping struct {
		Delivery struct {
			Enabled bool          `json:"enabled"`
			Mode    string        `json:"mode"`
			Cost    *amount.Minor `json:"cost"` // null con modo zones
		} `json:"delivery"`
		Pickup struct {
			Enabled      bool   `json:"enabled"`
			Instructions string `json:"instructions"`
		} `json:"pickup"`
	} `json:"shipping"`
	Gateways []GatewayInfo `json:"gateways"`
	Invoice  struct {
		Enabled bool `json:"enabled"`
	} `json:"invoice"`
}

// ServeConfig responde GET /api/public/v1/config.
func (f *Feature) ServeConfig(w http.ResponseWriter, r *http.Request) {
	p, ok := PrincipalFrom(r.Context())
	if !ok {
		httpx.WriteAPIInternalError(w, r)
		return
	}
	st, err := f.stores.Get(r.Context(), p.OrgID)
	if err != nil {
		slog.Error("public api config", "err", err, "org", p.OrgID)
		httpx.WriteAPIInternalError(w, r)
		return
	}
	gateways := []GatewayInfo{}
	if f.Gateways != nil {
		listed, err := f.Gateways.EnabledGateways(r.Context(), p.OrgID, p.Livemode)
		if err != nil {
			slog.Error("public api gateways", "err", err, "org", p.OrgID)
			httpx.WriteAPIInternalError(w, r)
			return
		}
		if listed != nil {
			gateways = listed
		}
	}
	var body configResponse
	body.Store.Name = st.PublicName
	body.Livemode = p.Livemode
	body.Currency = st.Currency
	body.Shipping.Delivery.Enabled = st.DeliveryEnabled
	body.Shipping.Delivery.Mode = st.ShippingMode
	if st.ShippingMode != store.ShippingModeZones {
		body.Shipping.Delivery.Mode = store.ShippingModeFlat
		cost := st.ShippingFlatCost
		body.Shipping.Delivery.Cost = &cost
	}
	body.Shipping.Pickup.Enabled = st.PickupEnabled
	body.Shipping.Pickup.Instructions = st.PickupInstructions
	body.Gateways = gateways
	body.Invoice.Enabled = st.InvoiceEnabled
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, body)
}
