// Este go.mod existe a proposito y esta vacio de dependencias.
// web/ es el frontend (bun); node_modules puede traer paquetes Go de terceros
// (p. ej. flatted/golang). Sin este archivo, esos paquetes entran en ./... del
// modulo principal (build, vet, tests, linter, govulncheck). Con el, web/ es un
// modulo aparte y el raiz lo ignora. No borrar: sobrevive a `bun install`.
module example.invalid/opencarrito-web-frontend

go 1.25.0
