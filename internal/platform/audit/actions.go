package audit

// Acciones registradas en audit_log. Formato "<entidad>.<verbo>". Los códigos se
// guardan tal cual en la base: no los renombres (rompería el historial). Las
// etiquetas en español viven en web/lib/audit.ts; agrega allí la de cada acción
// nueva (un test lo verifica).
const (
	ActionMemberInvited      = "member.invited"
	ActionInvitationRevoked  = "invitation.revoked"
	ActionInvitationAccepted = "invitation.accepted"
	ActionMemberRemoved      = "member.removed"
	ActionMemberRoleChanged  = "member.role_changed"

	// Roles de la organización (RBAC). metadata lleva el nombre, el rol base y,
	// al cambiar permisos, las claves concedidas/revocadas.
	ActionRoleCreated            = "role.created"
	ActionRoleUpdated            = "role.updated"
	ActionRolePermissionsChanged = "role.permissions_changed"
	ActionRoleDeleted            = "role.deleted"

	ActionOrganizationUpdated     = "organization.updated"
	ActionOrganizationModuleSet   = "organization.module_changed"
	ActionOrganizationFlagSet     = "organization.flag_changed"
	ActionOrganizationLogoUpdated = "organization.logo_updated"
	ActionOrganizationLogoRemoved = "organization.logo_removed"
	// ActionOrganizationDeleted no llega a audit_log: la fila se borraría en cascada
	// con la organización. El servicio lo deja solo en el log de la aplicación.
	ActionOrganizationDeleted = "organization.deleted"

	ActionTaxRateCreated    = "tax_rate.created"
	ActionTaxRateUpdated    = "tax_rate.updated"
	ActionTaxRateDeleted    = "tax_rate.deleted"
	ActionTaxRateSetDefault = "tax_rate.default_set"

	ActionClientCreated  = "client.created"
	ActionClientUpdated  = "client.updated"
	ActionClientArchived = "client.archived"
	ActionClientRestored = "client.restored"

	ActionAPIKeyCreated = "api_key.created"
	ActionAPIKeyRevoked = "api_key.revoked"

	ActionStoreUpdated       = "store.updated"
	ActionStoreDomainAdded   = "store.domain_added"
	ActionStoreDomainRemoved = "store.domain_removed"
	ActionStoreKeyRotated    = "store.key_rotated"

	// Credenciales de pasarela. metadata lleva la pasarela y el modo
	// ("test" o "live"), nunca los valores.
	ActionPaymentCredentialsUpdated = "payment.credentials_updated"
	ActionPaymentGatewayEnabled     = "payment.gateway_enabled"
	ActionPaymentGatewayDisabled    = "payment.gateway_disabled"

	// Acciones de pedido en el panel. metadata lleva number y livemode;
	// en cancelación también was_paid. Nunca datos del comprador ni el motivo.
	ActionOrderCancelled       = "order.cancelled"
	ActionOrderFulfilled       = "order.fulfilled"
	ActionOrderTrackingUpdated = "order.tracking_updated"

	// Cupones de descuento. metadata lleva el código; nunca datos del comprador.
	ActionCouponCreated  = "coupon.created"
	ActionCouponUpdated  = "coupon.updated"
	ActionCouponEnabled  = "coupon.enabled"
	ActionCouponDisabled = "coupon.disabled"

	// Despacho por zonas. metadata lleva el modo o el nombre de la zona; nunca
	// datos del comprador.
	ActionShippingModeChanged = "shipping.mode_changed"
	ActionShippingZoneCreated = "shipping.zone_created"
	ActionShippingZoneUpdated = "shipping.zone_updated"
	ActionShippingZoneDeleted = "shipping.zone_deleted"

	// Webhooks salientes. metadata lleva el modo y, al guardar, enabled y el
	// host de la dirección; nunca el secreto ni la URL completa.
	ActionWebhookEndpointUpdated = "webhook.endpoint_updated"
	ActionWebhookSecretRotated   = "webhook.secret_rotated"
	ActionWebhookDeliveryRetried = "webhook.delivery_retried"

	// Enlaces públicos firmados (docs/enlaces-publicos.md). metadata lleva el tipo
	// de recurso, su id y la expiración; nunca el token ni su hash.
	ActionPublicLinkCreated = "public_link.created"
	ActionPublicLinkRevoked = "public_link.revoked"

	// Reintento manual de un mensaje saliente (outbox) desde /admin. Se registra
	// en la organización dueña del mensaje; metadata lleva canal, estado previo e
	// intentos, nunca el cuerpo.
	ActionPlatformOutboundMessageRetried = "platform.outbound_message_retried"
)

// Tipos de entidad usados por las acciones anteriores.
const (
	EntityMember          = "member"
	EntityRole            = "role"
	EntityInvitation      = "invitation"
	EntityOrganization    = "organization"
	EntityTaxRate         = "tax_rate"
	EntityClient          = "client"
	EntityAPIKey          = "api_key"
	EntityStore           = "store"
	EntityStoreDomain     = "store_domain"
	EntityStoreKey        = "store_publishable_key"
	EntityGateway         = "gateway"
	EntityPublicLink      = "public_link"
	EntityOrder           = "order"
	EntityWebhookEndpoint = "webhook_endpoint"
	EntityCoupon          = "coupon"
	EntityShippingZone    = "shipping_zone"

	EntityOutboundMessage = "outbound_message"
)

// AllActions lista las acciones que pueden aparecer en la UI de filtros.
func AllActions() []string {
	return []string{
		ActionMemberInvited, ActionInvitationRevoked, ActionInvitationAccepted,
		ActionMemberRemoved, ActionMemberRoleChanged,
		ActionRoleCreated, ActionRoleUpdated, ActionRolePermissionsChanged, ActionRoleDeleted,
		ActionOrganizationUpdated, ActionOrganizationModuleSet, ActionOrganizationFlagSet,
		ActionOrganizationLogoUpdated, ActionOrganizationLogoRemoved,
		ActionTaxRateCreated, ActionTaxRateUpdated, ActionTaxRateDeleted, ActionTaxRateSetDefault,
		// client.* quedó fuera de la UI tras f1a-11-retirar-ejemplos; las constantes
		// siguen existiendo para leer filas históricas en audit_log.
		ActionAPIKeyCreated, ActionAPIKeyRevoked,
		ActionStoreUpdated, ActionStoreDomainAdded, ActionStoreDomainRemoved, ActionStoreKeyRotated,
		ActionPaymentCredentialsUpdated, ActionPaymentGatewayEnabled, ActionPaymentGatewayDisabled,
		ActionOrderCancelled, ActionOrderFulfilled, ActionOrderTrackingUpdated,
		ActionCouponCreated, ActionCouponUpdated, ActionCouponEnabled, ActionCouponDisabled,
		ActionShippingModeChanged, ActionShippingZoneCreated, ActionShippingZoneUpdated, ActionShippingZoneDeleted,
		ActionWebhookEndpointUpdated, ActionWebhookSecretRotated, ActionWebhookDeliveryRetried,
		ActionPublicLinkCreated, ActionPublicLinkRevoked,
		ActionPlatformOutboundMessageRetried,
	}
}
