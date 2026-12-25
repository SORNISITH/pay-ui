const app = document.getElementById('app'), api = app.dataset.api, login = app.dataset.login, company = app.dataset.company;
const $ = id => document.getElementById(id);
const plans = [...document.querySelectorAll('.plan')];
const words = { active: 'Active', paused: 'Card failed, please check it', ended: 'Ended' };

function note(text, bad = false) {
  $('note').textContent = text;
  $('note').hidden = !text;
  $('note').classList.toggle('bad', bad);
}

// load: returns the payments, null when signed out.
async function load() {
  const response = await fetch(api + '/me', { headers: { Accept: 'application/json' } });
  if (response.status === 401) return null;
  if (!response.ok) throw new Error('Could not read your payments. Please try again.');
  return response.json();
}

// open: asks the API for a page of the payment company and goes there.
async function open(path, body) {
  const response = await fetch(api + path, { method: 'POST', headers: { Accept: 'application/json', 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  if (response.status === 401) return signIn();
  const out = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(out.error || 'Something went wrong. Please try again.');
  location.assign(out.url);
}

function signIn() {
  if (login) location.assign(login);
  else note('Please sign in first.', true);
}

function click(button, run) {
  button.onclick = async () => {
    button.disabled = true;
    note('');
    try { await run(); } catch (err) { note(err.message, true); }
    button.disabled = false;
  };
}

function show(payments) {
  const subscribed = !('many' in app.dataset) && plans.some(plan => 'subscription' in plan.dataset && (payments || []).some(p => p.product === plan.dataset.id && p.status !== 'ended'));
  for (const plan of plans) {
    const button = plan.querySelector('.buy'), title = plan.dataset.title;
    const mine = (payments || []).filter(p => p.product === plan.dataset.id && p.status !== 'ended');
    const current = 'subscription' in plan.dataset && mine.length > 0;
    const change = subscribed && !current && 'subscription' in plan.dataset;
    button.textContent = current ? 'Your plan' : change ? 'Change plan' : (mine.length ? 'Buy again' : 'Buy') + (company && ' with ' + company);
    button.setAttribute('aria-label', button.textContent + ': ' + title);
    click(button, async () => {
      if (!payments) return signIn();
      if (change && 'noPlanChange' in app.dataset) return note(`Cancel your plan at ${company || 'the payment company'} first, then buy this one.`, true);
      if (change) return open('/portal', {});
      sessionStorage.setItem('pay-ui', JSON.stringify(payments));
      try { await open('/checkout', { product: plan.dataset.id }); } catch (err) { sessionStorage.removeItem('pay-ui'); throw err; }
    });
    button.disabled = current;
    plan.classList.toggle('current', current);
  }
  $('mine').hidden = $('mine_link').hidden = !payments || payments.length === 0;
  $('payments').replaceChildren(...(payments || []).map(p => {
    const item = document.createElement('tr'), [name, cell, day] = ['td', 'td', 'td'].map(tag => item.appendChild(document.createElement(tag))), state = cell.appendChild(document.createElement('span'));
    name.textContent = plans.find(plan => plan.dataset.id === p.product)?.dataset.title || p.product;
    state.textContent = words[p.status] || p.status;
    name.className = 'wrap';
    state.className = 'badge ' + ({ active: 'ok', paused: 'bad' }[p.status] || '');
    day.textContent = new Date(p.updated_at).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
    day.className = 'num';
    return item;
  }));
}

// waitForPayment: after the payment page, the news comes a few seconds later.
async function waitForPayment(before, payments) {
  // Buttons stay off, so nobody pays twice.
  for (const plan of plans) plan.querySelector('.buy').disabled = true;
  for (let i = 0; i < 10 && payments && JSON.stringify(payments) === before; i++) {
    note('Checking your payment...');
    await new Promise(done => setTimeout(done, 2000));
    payments = await load();
  }
  show(payments);
  if (!payments) return note('You are signed out. Sign in to see your payments.', true);
  note(JSON.stringify(payments) === before ? 'No new payment yet. If you paid, open this page again in a minute.' : 'Thank you! Your payment arrived.');
}

const menu = document.querySelector('.menu'), openMenu = open => { $('nav').classList.toggle('open', open); menu.setAttribute('aria-expanded', $('nav').classList.contains('open')); };
menu.onclick = () => openMenu();
$('nav').onclick = event => { if (event.target.tagName === 'A') openMenu(false); };
if ($('manage')) click($('manage'), () => open('/portal', {}));
addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
try {
  const payments = await load(), before = sessionStorage.getItem('pay-ui');
  show(payments);
  const own = document.querySelector('.current .pick');
  if (own) own.checked = true;
  sessionStorage.removeItem('pay-ui');
  if (before && payments) await waitForPayment(before, payments);
} catch (err) {
  note(err.message, true);
}
