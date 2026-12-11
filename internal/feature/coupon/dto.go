package coupon

import "time"

// panelZone es la zona en que el panel ingresa y muestra fechas (la misma que
// usa el registro de auditoría y web/lib/format-datetime.ts).
const panelZone = "America/Santiago"

const inputLayout = "2006-01-02T15:04"

type couponDTO struct {
	ID            string `json:"id"`
	Code          string `json:"code"`
	Kind          string `json:"kind"`
	Value         int64  `json:"value"`
	MinSubtotal   int64  `json:"minSubtotal"`
	MaxUses       *int   `json:"maxUses"`
	StartsAt      string `json:"startsAt"`
	EndsAt        string `json:"endsAt"`
	StartsAtInput string `json:"startsAtInput"`
	EndsAtInput   string `json:"endsAtInput"`
	Enabled       bool   `json:"enabled"`
	Status        string `json:"status"`
	Uses          int    `json:"uses"`
	TestUses      int    `json:"testUses"`
}

func panelLocation() *time.Location {
	loc, err := time.LoadLocation(panelZone)
	if err != nil {
		return time.UTC
	}
	return loc
}

func toDTO(it Item) couponDTO {
	c := it.Coupon
	loc := panelLocation()
	out := couponDTO{
		ID: c.ID, Code: c.Code, Kind: c.Kind, Value: c.Value, MinSubtotal: c.MinSubtotal,
		MaxUses: c.MaxUses, Enabled: c.Enabled, Status: it.Status,
		Uses: it.Usage.Live, TestUses: it.Usage.Test,
	}
	if c.StartsAt != nil {
		out.StartsAt = c.StartsAt.UTC().Format(time.RFC3339)
		out.StartsAtInput = c.StartsAt.In(loc).Format(inputLayout)
	}
	if c.EndsAt != nil {
		out.EndsAt = c.EndsAt.UTC().Format(time.RFC3339)
		out.EndsAtInput = c.EndsAt.In(loc).Format(inputLayout)
	}
	return out
}

func toDTOs(items []Item) []couponDTO {
	out := make([]couponDTO, len(items))
	for i, it := range items {
		out[i] = toDTO(it)
	}
	return out
}
