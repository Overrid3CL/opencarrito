package search

import "context"

// Source es lo único que este slice necesita de cada feature: buscar por texto
// dentro del alcance del contexto y devolver filas ya formateadas.
//
// Reglas para quien implemente una fuente:
//   - Obtén el scope con scope.RequireOrg(ctx) y filtra por organización en el
//     SQL (la misma consulta que usa el listado de la feature). Nunca recibas
//     un org_id por parámetro.
//   - Respeta los permisos de lectura de tu feature: si el usuario no puede ver
//     el listado, devuelve nil, nil y el grupo simplemente no aparece.
//   - Devuelve como mucho `limit` filas; Service igual las recorta.
//   - Respeta ctx: el servicio lo cancela al vencer el timeout.
type Source interface {
	// Key identifica la fuente y el grupo en la respuesta ("clients").
	Key() string
	// Label es el encabezado del grupo en la UI ("Clientes"). Recibe el ctx de la
	// petición para que una fuente pueda hablar el vocabulario de la organización
	// (terminology.T(ctx, ...): "Pacientes" en un rubro de salud).
	Label(ctx context.Context) string
	// Search devuelve las coincidencias de `query` (ya recortada, con al menos
	// MinQueryLen caracteres).
	Search(ctx context.Context, query string, limit int) ([]Hit, error)
}
