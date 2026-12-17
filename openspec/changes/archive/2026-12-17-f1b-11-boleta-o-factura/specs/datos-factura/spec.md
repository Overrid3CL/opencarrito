## REMOVED Requirements

### Requirement: Factura en el checkout del widget

**Reason**: La casilla «Necesito factura» no nombraba la boleta, que es el documento de quien no pide factura. La reemplaza el selector del requisito «Boleta o factura en el checkout del widget».

**Migration**: Ninguna. El widget guarda y envía lo mismo: una visita empezada con la casilla marcada se lee como «Factura» elegida.

## ADDED Requirements

### Requirement: Boleta o factura en el checkout del widget

Cuando la tienda ofrece factura, el paso Datos MUST mostrar el grupo «Tipo de documento» con dos opciones excluyentes, «Boleta» y «Factura», con «Boleta» elegida al entrar. Con «Factura» elegida MUST mostrar los campos de razón social, RUT de la empresa, giro, dirección, región y comuna, validados antes de avanzar con el error junto a cada campo. El widget MUST enviar `invoice` solo con «Factura» elegida. Cuando la tienda no ofrece factura, MUST NOT mostrar el grupo.

#### Scenario: Tienda sin factura

- **WHEN** `config.invoice.enabled` es `false`
- **THEN** el paso Datos no muestra «Tipo de documento», «Boleta» ni «Factura»

#### Scenario: Boleta por defecto

- **WHEN** la tienda ofrece factura y el comprador llega al paso Datos por primera vez
- **THEN** el grupo «Tipo de documento» tiene «Boleta» elegida y no se ven los campos de factura

#### Scenario: Grupo con nombre

- **WHEN** una tecnología de asistencia llega al selector
- **THEN** lo encuentra como un grupo llamado «Tipo de documento» con dos botones de opción, «Boleta» y «Factura», de los que uno solo está elegido

#### Scenario: Elegir Factura

- **WHEN** el comprador elige «Factura»
- **THEN** aparecen los seis campos, cada uno con su etiqueta

#### Scenario: Campos incompletos

- **WHEN** el comprador elige «Factura», deja el giro vacío, escribe un RUT inválido y pulsa «Continuar»
- **THEN** no se avanza, «Giro» y «RUT de la empresa» muestran su error y el foco va al primero

#### Scenario: Enviar con factura

- **WHEN** el comprador elige «Factura», completa los datos y paga
- **THEN** `POST /orders` lleva `invoice` con los seis datos

#### Scenario: Enviar con boleta

- **WHEN** el comprador deja «Boleta» elegida y paga
- **THEN** `POST /orders` no lleva `invoice`

#### Scenario: Volver a Boleta

- **WHEN** el comprador completa los datos de factura, elige «Boleta» y paga
- **THEN** `POST /orders` no lleva `invoice`

#### Scenario: Volver a Factura conserva lo escrito

- **WHEN** el comprador completa los datos de factura, elige «Boleta» y vuelve a elegir «Factura»
- **THEN** los seis campos muestran lo que había escrito

#### Scenario: Con retiro en tienda

- **WHEN** el comprador eligió retiro y elige «Factura»
- **THEN** el widget carga la lista de comunas y el selector de comuna de la factura funciona

#### Scenario: No quedan en el navegador

- **WHEN** el comprador cierra la pestaña
- **THEN** los datos de factura no quedan guardados en `localStorage`
