package catalog

import "time"

type productDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Price       int64  `json:"price"`
	URL         string `json:"url"`
	ImageURL    string `json:"imageUrl"`
	Description string `json:"description"`
	MaxQuantity *int   `json:"maxQuantity"`
	ArchivedAt  string `json:"archivedAt"`
	UpdatedAt   string `json:"updatedAt"`
	Active      bool   `json:"active"`
}

type syncDTO struct {
	Created   int    `json:"created"`
	Updated   int    `json:"updated"`
	Unchanged int    `json:"unchanged"`
	Archived  int    `json:"archived"`
	Total     int    `json:"total"`
	CreatedAt string `json:"createdAt"`
}

type pageDTO struct {
	Items        []productDTO `json:"items"`
	Total        int          `json:"total"`
	Page         int          `json:"page"`
	PageSize     int          `json:"pageSize"`
	Query        string       `json:"query"`
	Status       string       `json:"status"`
	Synced       bool         `json:"synced"`
	LastSync     *syncDTO     `json:"lastSync"`
	APIKeysURL   string       `json:"apiKeysUrl"`
	EmptyMessage string       `json:"emptyMessage"`
}

func toProductDTO(p Product) productDTO {
	d := productDTO{
		ID: p.ID, Name: p.Name, Price: int64(p.Price),
		URL: p.URL, ImageURL: p.ImageURL, Description: p.Description,
		MaxQuantity: p.MaxQuantity, UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
		Active: p.ArchivedAt == nil,
	}
	if p.ArchivedAt != nil {
		d.ArchivedAt = p.ArchivedAt.UTC().Format(time.RFC3339)
	}
	return d
}

func toPageDTO(p Page) pageDTO {
	items := make([]productDTO, 0, len(p.Items))
	for _, it := range p.Items {
		items = append(items, toProductDTO(it))
	}
	out := pageDTO{
		Items: items, Total: p.Total, Page: p.Page, PageSize: p.PageSize,
		Query: p.Query, Status: p.Status, Synced: p.LastSync != nil,
		APIKeysURL: "/settings/api-keys",
	}
	if p.LastSync == nil {
		out.EmptyMessage = "El catálogo se sincroniza desde tu sitio. Crea una API key en Configuración → API keys."
	}
	if p.LastSync != nil {
		out.LastSync = &syncDTO{
			Created: p.LastSync.Created, Updated: p.LastSync.Updated, Unchanged: p.LastSync.Unchanged,
			Archived: p.LastSync.Archived, Total: p.LastSync.Total,
			CreatedAt: p.LastSync.CreatedAt.UTC().Format(time.RFC3339),
		}
	}
	return out
}
