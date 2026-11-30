const authPage = document.getElementById('auth-page');
const dashboardPage = document.getElementById('dashboard-page');
const loginForm = document.getElementById('login-form');
const registerForm = document.getElementById('register-form');
const message = document.getElementById('form-message');
const dashboardMessage = document.getElementById('dashboard-message');
const loginTab = document.getElementById('login-tab');
const registerTab = document.getElementById('register-tab');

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
  if (location.hash !== `#${route}`) location.hash = route;
  authPage.hidden = route === 'dashboard';
  dashboardPage.hidden = route !== 'dashboard';
  if (route !== 'dashboard') setRoute(route);
}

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
    loginForm.reset(); navigate('dashboard');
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
  try { await window.go.main.App.Logout(); navigate('login'); }
  catch (error) { showMessage(dashboardMessage, String(error)); }
  finally { setBusy(button, false, 'Sign out'); }
});

window.addEventListener('hashchange', () => setRoute(location.hash.slice(1) === 'register' ? 'register' : 'login'));

async function checkSession() {
  try {
    const active = await window.go.main.App.EnsureSession();
    if (!active && !dashboardPage.hidden) navigate('login');
  } catch (_) {
    if (!dashboardPage.hidden) { showMessage(dashboardMessage, 'Your session expired. Please sign in again.'); navigate('login'); }
  }
}

async function start() {
  try {
    const active = await window.go.main.App.EnsureSession();
    if (active) navigate('dashboard');
    else navigate(location.hash.slice(1) === 'register' ? 'register' : 'login');
  } catch (_) { navigate('login'); }
  window.setInterval(checkSession, 15000);
}
start();
