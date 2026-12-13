export const VERSION = '0.0.0'

export {
  ITEM_ID_PATTERN,
  MAX_LINES,
  MAX_OPTIONS,
  MAX_OPTION_NAME,
  MAX_OPTION_VALUES,
  MAX_PRICE,
  MAX_QUANTITY,
  parseItemAttributes,
  validateItem,
} from './item'
export type { Item, ItemOption, ItemProblem, OptionValue, ParseResult } from './item'

export {
  addItem,
  count,
  emptyCart,
  isComplete,
  lineKey,
  removeItem,
  selectOption,
  setQuantity,
  subtotal,
  unitPrice,
} from './cart'
export type { Cart, CartResult, Line } from './cart'

export { formatCLP } from './money'

export { STORAGE_VERSION, deserialize, serialize, storageKey } from './storage'

export { normalizeRut } from './rut'

export { EMPTY_INVOICE, invoiceRequest, validateInvoice } from './invoice'
export type { InvoiceForm } from './invoice'

export { REGIONS, isRegionCode } from './regions'
export type { RegionCode } from './regions'

export type {
  CartInvalidItem,
  Comunas,
  Config,
  CreateOrderRequest,
  CreatedOrder,
  ErrorBody,
  InvoiceRequest,
  Money,
  Order,
  OrderItem,
  OrderItemOption,
  OrderPreview,
  OrderStatus,
  OrderTotals,
  PaymentSession,
  PaymentStatus,
  Quote,
  QuoteCoupon,
  QuoteRequest,
  Region,
  RequestItem,
} from './api-types'

export {
  applyCartProblems,
  applyPreview,
  buildOrderRequest,
  isOrderToken,
  orderFingerprint,
  requestItems,
  validateCheckout,
} from './checkout'
export type { Customer, FieldErrors, Shipping } from './checkout'
