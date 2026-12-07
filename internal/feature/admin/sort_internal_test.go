package admin

import "testing"

func TestAppliedSort(t *testing.T) {
	cases := []struct {
		name string
		spec func() ListSortDTO
		want ListSortDTO
	}{
		{"organizaciones: columna válida", func() ListSortDTO {
			return appliedSort(orgSortSpec, ListFilter{Sort: "members", SortDir: "asc"})
		}, ListSortDTO{By: "members", Dir: "asc"}},
		{"organizaciones: dirección rara es desc", func() ListSortDTO {
			return appliedSort(orgSortSpec, ListFilter{Sort: "name", SortDir: "zzz"})
		}, ListSortDTO{By: "name", Dir: "desc"}},
		{"organizaciones: clave de usuarios no vale", func() ListSortDTO {
			return appliedSort(orgSortSpec, ListFilter{Sort: "email", SortDir: "asc"})
		}, ListSortDTO{}},
		{"usuarios: columna válida", func() ListSortDTO {
			return appliedSort(userSortSpec, ListFilter{Sort: "email", SortDir: "asc"})
		}, ListSortDTO{By: "email", Dir: "asc"}},
		{"usuarios: sin orden", func() ListSortDTO {
			return appliedSort(userSortSpec, ListFilter{})
		}, ListSortDTO{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.spec(); got != tc.want {
				t.Errorf("got %+v want %+v", got, tc.want)
			}
		})
	}
}
