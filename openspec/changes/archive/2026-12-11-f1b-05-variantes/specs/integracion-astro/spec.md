# Spec Delta

## Purpose

La integración de Astro extrae las opciones de los botones y las sincroniza.

## ADDED Requirements

### Requirement: Opciones extraídas del HTML compilado

La integración MUST leer `data-item-options` de cada botón de compra, validarlo con las mismas reglas que el widget e incluir `options` en el producto que sincroniza. MUST detener la compilación, nombrando el archivo y el producto, cuando el atributo es inválido o cuando dos botones del mismo producto declaran opciones distintas. MUST NOT sincronizar `data-item-selected`.

#### Scenario: Producto con opciones

- **WHEN** una página tiene el botón de `poleron-gris` con `data-item-options={JSON.stringify([{ name: 'Talla', values: ['S', { name: 'XL', price_delta: 2000 }] }])}`
- **THEN** el catálogo generado trae `poleron-gris` con `options` `[{"name":"Talla","values":[{"name":"S","price_delta":0},{"name":"XL","price_delta":2000}]}]`

#### Scenario: Opciones contradictorias

- **WHEN** el botón de `poleron-gris` en la portada declara `XL` con `price_delta` 2000 y el de su página de producto con 2500
- **THEN** la compilación falla y el mensaje nombra `poleron-gris`, `options` y los dos archivos

#### Scenario: JSON ilegible

- **WHEN** un botón tiene `data-item-options="Talla: S, M"`
- **THEN** la compilación falla y el mensaje nombra el archivo, el producto y `data-item-options`

#### Scenario: Selección distinta en cada página

- **WHEN** dos botones del mismo producto tienen las mismas opciones y distinto `data-item-selected`
- **THEN** la compilación termina bien y el producto se sincroniza una vez

#### Scenario: Producto sin opciones

- **WHEN** un botón no tiene `data-item-options`
- **THEN** el producto se sincroniza sin el campo `options`
