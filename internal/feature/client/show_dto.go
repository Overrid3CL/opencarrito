package client

type ClientPermissionsDTO struct {
	CanCreate            bool `json:"canCreate"`
	CanEdit              bool `json:"canEdit"`
	CanArchive           bool `json:"canArchive"`
	CanRestore           bool `json:"canRestore"`
	CanViewInternalNotes bool `json:"canViewInternalNotes"`
}

func toPermissionsDTO(p ClientPermissions) ClientPermissionsDTO {
	return ClientPermissionsDTO{
		CanCreate: p.CanCreate, CanEdit: p.CanEdit, CanArchive: p.CanArchive, CanRestore: p.CanRestore,
		CanViewInternalNotes: p.CanViewInternalNotes,
	}
}
