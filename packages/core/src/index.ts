export const VERSION = '0.0.0'

export {
  ITEM_ID_PATTERN,
  MAX_LINES,
  MAX_PRICE,
  MAX_QUANTITY,
  parseItemAttributes,
  validateItem,
} from './item'
export type { Item, ItemProblem, ParseResult } from './item'

export { addItem, count, emptyCart, removeItem, setQuantity, subtotal } from './cart'
export type { Cart, CartResult, Line } from './cart'

export { formatCLP } from './money'

export { STORAGE_VERSION, deserialize, serialize, storageKey } from './storage'

export { normalizeRut } from './rut'

export { REGIONS, isRegionCode } from './regions'
export type { RegionCode } from './regions'

export type {
  CartInvalidItem,
  Config,
  CreateOrderRequest,
  CreatedOrder,
  ErrorBody,
  Money,
  Order,
  OrderItem,
  OrderPreview,
  OrderStatus,
  OrderTotals,
  PaymentSession,
  PaymentStatus,
  Quote,
  QuoteRequest,
  Region,
} from './api-types'

export {
  applyCartProblems,
  applyPreview,
  buildOrderRequest,
  expectedTotal,
  isOrderToken,
  orderFingerprint,
  validateCheckout,
} from './checkout'
export type { Customer, FieldErrors, Shipping } from './checkout'
