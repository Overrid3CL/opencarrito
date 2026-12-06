## Change

`openspec/changes/<id>/` — cierra #<issue>

## Tareas

<!-- Copia la lista de tasks.md con sus casillas. Todas deben estar marcadas. -->

## Verificaciones

<!-- Pega la salida de cada comando de la sección «Listo» de tasks.md. -->

```
```

## Escenarios y tests

<!-- Para cada escenario de specs/, el nombre del test que lo cubre. -->

| Escenario | Test |
|---|---|
| | |

## Dudas y supuestos

<!-- Todo lo que el change no decía y tuviste que decidir. Si no hubo nada, escribe «Ninguno». -->

## Procedencia del código (ADR-0011)

- [ ] No copié código, SQL, estilos, textos ni datos de repositorios privados.
- [ ] No copié código, estilos, plantillas ni textos de Snipcart ni de otro producto propietario.
- [ ] Toda dependencia nueva está nombrada en el `design.md` del change y su licencia es MIT, BSD, Apache-2.0, ISC o MPL-2.0.
- [ ] Todo dato de una API externa que usé está respaldado por su documentación oficial, enlazada en el repositorio.

## Reglas del repositorio

- [ ] El PR implementa un solo change y no toca archivos fuera de su alcance.
- [ ] No modifiqué `docs/contracts/`, interfaces Go ni esquemas SQL congelados sin aprobación.
- [ ] No desactivé, salté ni borré tests para que CI pase.
- [ ] No hay secretos en el código, los tests, los logs ni este PR.
- [ ] No archivé el change.
