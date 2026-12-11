import { CHECKOUT_CONTRACT } from './checkout-contract'
import { mountCheckout } from './checkout-mount'

// Punto de entrada de `opencarrito-checkout.js`: se registra para que la entrada lo encuentre.
window.__opencarritoCheckout = {
  contract: CHECKOUT_CONTRACT,
  mount: (container, deps) => mountCheckout(container, deps),
}
