// Package dbenv fija contra qué base de datos corren los tests.
package dbenv

import "os"

// Default apunta DB_DATABASE a opencarrito_test cuando el entorno no la trae.
//
// El default de config.Load es `opencarrito`, la base de desarrollo, así que un test
// que arma su configuración con config.Load terminaba escribiendo en la base
// con la que se trabaja: dejaba tablas (tasks_test, users_test_col), filas
// test-% en schema_migrations y usuarios de prueba. En CI el entorno sí fija
// DB_DATABASE, y ahí todo apunta a la misma base a propósito, por lo que un
// valor explícito siempre manda; lo que cambia es el silencio.
func Default() {
	if os.Getenv("DB_DATABASE") == "" {
		_ = os.Setenv("DB_DATABASE", "opencarrito_test")
	}
}
