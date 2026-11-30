const authPage = document.getElementById('auth-page');
const dashboardPage = document.getElementById('dashboard-page');
const loginForm = document.getElementById('login-form');
const registerForm = document.getElementById('register-form');
const message = document.getElementById('form-message');
const dashboardMessage = document.getElementById('dashboard-message');
const loginTab = document.getElementById('login-tab');
const registerTab = document.getElementById('register-tab');
const productList = document.getElementById('product-list');
const cartItems = document.getElementById('cart-items');
const cart = new Map();
let products = [];
let signedIn = false;

function showMessage(target, text, success = false) {
  target.textContent = text || '';
  target.classList.toggle('success', success);
}

function setBusy(button, busy, label) {
  button.disabled = busy;
  button.textContent = busy ? 'Please wait…' : label;
}

function setRoute(route) {
  const registering = route === 'register';
  loginForm.hidden = registering;
  registerForm.hidden = !registering;
  loginTab.classList.toggle('active', !registering);
  registerTab.classList.toggle('active', registering);
  loginTab.setAttribute('aria-selected', String(!registering));
  registerTab.setAttribute('aria-selected', String(registering));
  document.getElementById('page-title').textContent = registering ? 'Create your account' : 'Welcome back';
  showMessage(message, '');
}

function navigate(route) {
  if (location.hash !== `#${route}`) { location.hash = route; return; }
  renderRoute(route);
}

function renderRoute(route) {
  const authenticatedPage = signedIn && (route === 'products' || route === 'orders');
  authPage.hidden = authenticatedPage;
  dashboardPage.hidden = !authenticatedPage;
  if (!authenticatedPage) { setRoute(route === 'register' ? 'register' : 'login'); return; }
  const ordersPage = route === 'orders';
  document.getElementById('products-page').hidden = ordersPage;
  document.getElementById('orders-page').hidden = !ordersPage;
  document.getElementById('dashboard-title').textContent = ordersPage ? 'Your orders' : 'Good things, ready to order';
  document.getElementById('dashboard-copy').textContent = ordersPage ? 'Review your purchases and cancel pending orders.' : 'Pick items from the shelf and place an order in a few clicks.';
  document.querySelectorAll('.page-link').forEach(link => {
    const active = link.dataset.page === route;
    link.classList.toggle('active', active);
    if (active) link.setAttribute('aria-current', 'page'); else link.removeAttribute('aria-current');
  });
  if (ordersPage) loadOrders(); else loadProducts();
}

function money(amount) { return new Intl.NumberFormat('vi-VN').format(amount) + ' ₫'; }
function escapeHTML(value) { return String(value).replace(/[&<>"']/g, char => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[char])); }

async function loadProducts() {
  const empty = document.getElementById('products-empty');
  try {
    products = await window.go.main.App.Products() || [];
    for (const [id, quantity] of cart) {
      const product = products.find(item => item.id === id);
      if (!product || product.stock < quantity) cart.set(id, Math.max(0, product ? product.stock : 0));
      if (cart.get(id) === 0) cart.delete(id);
    }
    productList.innerHTML = products.map((product, index) => `<article class="product-card"><div class="product-art art-${index % 5}" aria-hidden="true"><span></span><span></span><span></span></div><div class="product-info"><div><h3>${escapeHTML(product.product_name)}</h3><p>${product.stock > 0 ? `${product.stock} in stock` : 'Out of stock'}</p></div><strong>${money(product.price)}</strong></div><button class="add-button" type="button" data-add="${escapeHTML(product.id)}" ${product.stock < 1 ? 'disabled' : ''}>＋ Add to basket</button></article>`).join('');
    empty.hidden = products.length > 0;
    renderCart();
  } catch (error) { productList.innerHTML = ''; empty.hidden = true; showMessage(dashboardMessage, `Could not load products: ${error}`); }
}

function renderCart() {
  const entries = [...cart.entries()].filter(([, quantity]) => quantity > 0);
  if (!entries.length) cartItems.innerHTML = '<p class="muted">Your basket is empty. Add something from the shelf.</p>';
  else cartItems.innerHTML = entries.map(([id, quantity]) => {
    const product = products.find(item => item.id === id);
    if (!product) return '';
    return `<div class="cart-row"><div><strong>${escapeHTML(product.product_name)}</strong><small>${money(product.price)} each</small></div><div class="quantity-control"><button type="button" data-quantity="${escapeHTML(id)}" data-step="-1" aria-label="Remove one ${escapeHTML(product.product_name)}">−</button><span>${quantity}</span><button type="button" data-quantity="${escapeHTML(id)}" data-step="1" aria-label="Add one ${escapeHTML(product.product_name)}" ${quantity >= product.stock ? 'disabled' : ''}>＋</button></div></div>`;
  }).join('');
  const quantity = entries.reduce((sum, [, count]) => sum + count, 0);
  const total = entries.reduce((sum, [id, count]) => sum + (products.find(p => p.id === id)?.price || 0) * count, 0);
  document.getElementById('cart-count').textContent = `${quantity} ${quantity === 1 ? 'item' : 'items'}`;
  document.getElementById('cart-total').textContent = money(total);
  document.getElementById('place-order').disabled = quantity === 0;
}

async function loadOrders() {
  const list = document.getElementById('orders-list');
  try {
    const orders = await window.go.main.App.Orders() || [];
    list.innerHTML = orders.length ? orders.map(order => `<article class="order-card"><div class="order-top"><span class="order-date">${new Date(order.created_at).toLocaleString()}</span><span class="status status-${escapeHTML(order.status)}">${escapeHTML(order.status)}</span></div><div class="order-lines">${(order.items || []).map(item => `<div><span>${escapeHTML(item.product_name)} <small>× ${item.quantity}</small></span><span>${money(item.unit_price * item.quantity)}</span></div>`).join('')}</div><div class="order-total"><span>Order total</span><strong>${money(order.total_amount)}</strong></div>${order.status === 'pending' ? `<button class="cancel-order" type="button" data-cancel-order="${escapeHTML(order.id)}">Cancel order</button>` : ''}</article>`).join('') : '<p class="muted">No orders yet. Your purchases will appear here.</p>';
  } catch (error) { list.innerHTML = `<p class="inline-error">Could not load orders: ${escapeHTML(error)}</p>`; }
}

productList.addEventListener('click', event => {
  const button = event.target.closest('[data-add]'); if (!button) return;
  const product = products.find(item => item.id === button.dataset.add); if (!product) return;
  cart.set(product.id, Math.min(product.stock, (cart.get(product.id) || 0) + 1)); renderCart();
});
cartItems.addEventListener('click', event => {
  const button = event.target.closest('[data-quantity]'); if (!button) return;
  const id = button.dataset.quantity, next = (cart.get(id) || 0) + Number(button.dataset.step);
  if (next <= 0) cart.delete(id); else cart.set(id, next);
  renderCart();
});
document.getElementById('place-order').addEventListener('click', async event => {
  const button = event.currentTarget; button.disabled = true; button.textContent = 'Placing order…';
  try {
    await window.go.main.App.CreateOrder([...cart].map(([product_id, quantity]) => ({ product_id, quantity })));
    cart.clear(); await Promise.all([loadProducts(), loadOrders()]);
    showMessage(dashboardMessage, 'Order placed. It’s now in your order history.', true);
  } catch (error) { showMessage(dashboardMessage, `Could not place order: ${error}`); }
  finally { button.textContent = 'Place order'; renderCart(); }
});
document.getElementById('refresh-products').addEventListener('click', loadProducts);
document.getElementById('refresh-orders').addEventListener('click', loadOrders);
document.getElementById('product-form').addEventListener('submit', async event => {
  event.preventDefault();
  const form = event.currentTarget;
  if (!form.reportValidity()) return;
  const name = form.elements.name.value.trim();
  const price = Number(form.elements.price.value);
  const stock = Number(form.elements.stock.value);
  if (!name || !Number.isSafeInteger(price) || price < 1 || !Number.isSafeInteger(stock) || stock < 0 || stock > 2147483647) {
    showMessage(dashboardMessage, 'Enter a product name, a positive whole-number price, and a valid stock amount.'); return;
  }
  const button = document.getElementById('product-submit');
  button.disabled = true; button.textContent = 'Adding product…';
  try {
    await window.go.main.App.CreateProduct(name, price, stock);
    form.reset();
    showMessage(dashboardMessage, 'Product added to the shelf.', true);
    await loadProducts();
  } catch (error) { showMessage(dashboardMessage, `Could not add product: ${error}`); }
  finally { button.disabled = false; button.textContent = 'Add product'; }
});
document.getElementById('orders-list').addEventListener('click', async event => {
  const button = event.target.closest('[data-cancel-order]');
  if (!button) return;
  button.disabled = true; button.textContent = 'Cancelling…';
  try {
    await window.go.main.App.CancelOrder(button.dataset.cancelOrder);
    showMessage(dashboardMessage, 'Order cancelled and stock returned.', true);
    await Promise.all([loadOrders(), loadProducts()]);
  } catch (error) {
    showMessage(dashboardMessage, `Could not cancel order: ${error}`);
    button.disabled = false; button.textContent = 'Cancel order';
  }
});

function validForm(form) {
  if (!form.reportValidity()) return false;
  const email = form.elements.email.value.trim();
  const password = form.elements.password.value;
  if (password.length > 72) { showMessage(message, 'Password must be at most 72 characters.'); return false; }
  if (!email.includes('@')) { showMessage(message, 'Enter a valid email address.'); return false; }
  return true;
}

loginForm.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (!validForm(loginForm)) return;
  const button = document.getElementById('login-submit');
  setBusy(button, true, 'Sign in'); showMessage(message, '');
  try {
    await window.go.main.App.Login(loginForm.elements.email.value.trim(), loginForm.elements.password.value);
    signedIn = true; loginForm.reset(); navigate('products');
  } catch (error) { showMessage(message, String(error)); }
  finally { setBusy(button, false, 'Sign in'); }
});

registerForm.addEventListener('submit', async (event) => {
  event.preventDefault();
  if (!validForm(registerForm)) return;
  const button = document.getElementById('register-submit');
  setBusy(button, true, 'Create account'); showMessage(message, '');
  try {
    await window.go.main.App.Register(registerForm.elements.email.value.trim(), registerForm.elements.password.value);
    registerForm.reset();
    navigate('login');
    showMessage(message, 'Account created. Sign in to continue.', true);
  } catch (error) { showMessage(message, String(error)); }
  finally { setBusy(button, false, 'Create account'); }
});

document.getElementById('logout-button').addEventListener('click', async () => {
  const button = document.getElementById('logout-button');
  setBusy(button, true, 'Sign out'); showMessage(dashboardMessage, '');
  try { await window.go.main.App.Logout(); signedIn = false; navigate('login'); }
  catch (error) { showMessage(dashboardMessage, String(error)); }
  finally { setBusy(button, false, 'Sign out'); }
});

window.addEventListener('hashchange', () => {
  const route = location.hash.slice(1);
  renderRoute(['products', 'orders', 'register'].includes(route) ? route : 'login');
});

async function checkSession() {
  try {
    const active = await window.go.main.App.EnsureSession();
    signedIn = active;
    if (!active && !dashboardPage.hidden) navigate('login');
  } catch (_) {
    signedIn = false;
    if (!dashboardPage.hidden) { showMessage(dashboardMessage, 'Your session expired. Please sign in again.'); navigate('login'); }
  }
}

async function start() {
  try {
    const active = await window.go.main.App.EnsureSession();
    signedIn = active;
    if (active) navigate(location.hash.slice(1) === 'orders' ? 'orders' : 'products');
    else navigate(location.hash.slice(1) === 'register' ? 'register' : 'login');
  } catch (_) { navigate('login'); }
  window.setInterval(checkSession, 15000);
}
start();
