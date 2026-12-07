package password

import "golang.org/x/crypto/bcrypt"

// Cost es el factor de trabajo de bcrypt para contraseñas reales.
//
// bcrypt.DefaultCost es 10 y lleva fijo desde 1999: el hardware de hoy prueba
// órdenes de magnitud más candidatos por segundo que entonces. 12 es el mínimo
// que se recomienda hoy y cuadruplica el costo de un ataque por fuerza bruta
// sobre la base filtrada, al precio de ~250 ms por verificación, que es
// imperceptible en un login.
//
// Subirlo no invalida las contraseñas existentes: bcrypt guarda el costo
// dentro del propio hash, así que los hashes viejos se siguen verificando con
// su costo original y se regraban al 12 la próxima vez que la persona cambie
// su contraseña.
const Cost = 12

// Hash es el único lugar donde se decide el costo de bcrypt.
func Hash(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), Cost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}
