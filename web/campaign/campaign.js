// Poland 1921 — campaign UI. Talks to the REST API at /api/campaign.
'use strict';

const API = '/api/campaign';
let state = null;
let budgetDraft = null; // budget being edited, null when in sync with the server
let activeTab = 'map';
let mapView = null;
let selectedRegion = 0;
let mapReady = null; // resolves when the world map has loaded
let mapFx = null;    // animated effects over the map

const BUDGET_LINES = [
    ['military', 'Military'],
    ['industry', 'Industry (state investment)'],
    ['infrastructure', 'Infrastructure'],
    ['education', 'Education'],
    ['science', 'Science'],
    ['administration', 'Administration & social'],
];
const BRANCHES = ['industry', 'agriculture', 'infrastructure', 'science', 'military'];

// ---------- helpers ----------

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const num = (v, d = 0) => ((v ?? 0) + 0).toLocaleString('en-US', { minimumFractionDigits: d, maximumFractionDigits: d });
const pct = (v, d = 1) => `${num((v ?? 0) * 100, d)}%`;
const signed = (v, d = 1) => `<span class="${v >= 0 ? 'pos' : 'neg'}">${v >= 0 ? '+' : ''}${num(v * 100, d)}%</span>`;
// The nation played (Poland in the original campaign).
const me = () => state?.player || 'POL';
const meInfo = () => state?.derived?.player || { id: 'POL', name: 'Poland', adjective: 'Polish', capital_city: 'Warsaw' };
// Poland as an AI power keeps its name through loc() (a zero-width joiner).
const nationName = (id) => {
    const n = state.nations[id]?.name ?? id;
    return id === 'POL' && me() !== 'POL' ? n.replace('Poland', 'Pol\u200dand') : n;
};
// loc rewrites UI text written for Poland for the nation played.
function loc(s) {
    if (me() === 'POL' || typeof s !== 'string') return s;
    const p = meInfo();
    return s.replace(/Poland/g, p.name).replace(/Polish/g, p.adjective).replace(/Warsaw/g, p.capital_city).replace(/Gdynia/g, 'home');
}
// One line on each playable nation (the New game screen).
const NATION_TAGLINE = {
    POL: 'The original campaign, with its own events, goals and walkthroughs.',
    SOV: 'Ruined by civil war: the NEP, the Five-Year Plans, the pact with Hitler, Barbarossa.',
    GER: 'Weimar under Versailles: reparations, inflation and every road from there.',
    FRA: 'The victor of 1918, guarding the peace with allies in the east.',
    GBR: 'An empire in debt with the largest navy in the world.',
    USA: 'The largest economy in the world, outside the League of Nations.',
    ITA: 'A "mutilated victory", occupied factories and Mussolini\'s squads.',
};
// The stable currency each nation can introduce.
const CURRENCY = { POL: 'złoty', SOV: 'chervonets', GER: 'Rentenmark', FRA: 'Poincaré franc', GBR: 'gold standard', USA: 'gold dollar', ITA: 'quota novanta lira' };
// Home view of each nation: longitude, latitude, zoom.
const HOME_VIEW = { POL: [22.5, 52.0, 14], SOV: [45, 55, 4], GER: [10.5, 51.2, 12], FRA: [2.5, 46.6, 10],
    GBR: [-2.5, 54, 10], USA: [-97, 39, 4], ITA: [12.5, 42.5, 10] };

async function api(path, body) {
    const opts = body === undefined ? { method: 'GET' } :
        { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
    const res = await fetch(API + path, opts);
    const data = await res.json();
    if (!res.ok) throw new Error(data.error || res.statusText);
    return data;
}

async function act(path, body) {
    try {
        const data = await api(path, body);
        if (data && data.nations) setState(data);
        return data;
    } catch (e) {
        toast(e.message);
        return null;
    }
}

function toast(msg) {
    const t = $('toast');
    t.textContent = msg;
    t.classList.remove('hidden');
    clearTimeout(toast.timer);
    toast.timer = setTimeout(() => t.classList.add('hidden'), 4500);
}

function setState(s) {
    const prev = state;
    state = s;
    render();
    if (prev && (s.turn === prev.turn + 1 || (s.turn === prev.turn && (s.week || 0) > (prev.week || 0)))) mapNews(prev, s);
}

// ---------- rendering ----------

function render() {
    syncMapFx();
    // The nation played: title, map, home view.
    if (render.player !== me()) {
        const first = render.player === undefined;
        render.player = me();
        const n = meInfo();
        document.title = `${n.name} 1921`;
        document.querySelector('.brand').innerHTML = `${esc(n.name)} <span>1921</span>`;
        $('map-home').textContent = n.name;
        if (mapView) {
            mapView.me = me();
            if (!first || me() !== 'POL') mapReady?.then(() => $('map-home').click());
        }
    }
    const p = state.nations[me()];
    $('date').textContent = `${['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'][state.date.month - 1]} ${state.date.year}`;
    if (state.week) $('date').insertAdjacentHTML('beforeend', ` <span class="week-badge" title="Weeks of this month already fought">week ${state.week}/4</span>`);
    $('date').insertAdjacentHTML('beforeend', state.free ? ' <span class="free-badge" title="Free history: war with anyone, any war joined, every conquest kept, no research dates">free history</span>' : '');
    renderIndicators(p);
    renderEconomy(p);
    if (!budgetDraft) renderBudgetForm(p.budget);
    renderBudgetReport();
    renderOffers();
    renderAgreements();
    renderLenders();
    renderResearch();
    renderPolitics();
    renderMilitary();
    renderIndustry();
    renderWar();
    renderWorld();
    if (activeTab === 'charts') renderCharts();
    renderLog();
    renderProvincePanel();
    renderEvent();
    const blocked = state.pending_events.length > 0 || state.game_over;
    $('btn-end-turn').disabled = blocked;
    const atWar = state.wars.length > 0;
    $('btn-end-week').classList.toggle('hidden', !atWar && !state.week);
    $('btn-end-week').disabled = blocked;
    $('btn-end-week').textContent = `Week ${(state.week || 0) + 1}/4 ▶`;
    $('btn-end-turn').textContent = state.week ? 'Rest of month ▶' : 'End month ▶';
    $('btn-end-turn').classList.toggle('primary', !atWar);
    $('btn-end-year').disabled = blocked;
}

function renderIndicators(p) {
    const d = state.derived;
    const items = [
        ['GDP', `${num(p.gdp)} mln zł`],
        ['Per capita', `${num(p.gdp / p.population)} zł`],
        ['Growth', signed(p.gdp_growth)],
        ['Treasury', `${num(p.treasury)} mln zł`],
        ['Inflation', `<span class="${p.inflation > 0.2 ? 'neg' : ''}">${pct(p.inflation)}</span>`],
        ['Stability', `<span class="${p.stability < 35 ? 'neg' : ''}">${num(p.stability)}</span>`],
        ['Rating', p.rating],
        ['Foreign debt', `${num(d.foreign_debt)} (${pct(d.debt_ratio, 0)} GDP)`],
        ['Research', `${num(state.tech.last_points)} RP/mo`],
    ];
    $('indicators').innerHTML = items.map(([l, v]) =>
        `<div class="indicator"><span class="label">${l}</span><span class="value">${v}</span></div>`).join('');
}

function renderEconomy(p) {
    const d = state.derived;
    const rows = [
        ['Population', `${num(p.population, 1)} mln`],
        ['Capital stock', `${num(p.capital)} mln zł`],
        ['Human capital', num(p.human_capital, 3)],
        ['Infrastructure', num(p.infrastructure, 3)],
        [me() === 'POL' ? 'Integration of partitions' : 'Administrative integration', pct(p.integration, 0)],
        ['Capacity utilisation', pct(p.utilization, 0)],
        ['Unemployment', pct(p.unemployment)],
        ['Trade factor', num(d.trade_factor, 3)],
        ['World economy', num(d.world_cycle, 3)],
        ['Military strength', num(p.military_stock)],
        ['Currency', me() !== 'POL' ? (p.currency_reformed ? 'stable' : 'unstable (inflation)') : p.currency_reformed ? 'złoty (stable)' : 'Polish mark (unstable)'],
    ];
    if (state.flags.customs_war_germany) rows.push(['Customs war', '<span class="neg">with Germany</span>']);
    $('economy-table').innerHTML = rows.map(([k, v]) => `<tr><td>${k}</td><td>${v}</td></tr>`).join('');

    const box = $('reform-box');
    if (p.currency_reformed) {
        box.innerHTML = '';
    } else {
        box.innerHTML = `<div class="card"><div class="title">Currency reform</div>
            <div class="note">${d.can_reform ? 'Conditions met: a new currency can be introduced (costs 200 mln zł of reserves).' : esc(d.reform_reason)}</div>
            <button id="btn-reform" class="ok" ${d.can_reform ? '' : 'disabled'} style="margin-top:6px">Introduce the ${CURRENCY[me()] || 'złoty'}</button></div>`;
        $('btn-reform').onclick = () => act('/reform', {});
    }
}

function renderBudgetForm(b) {
    const draft = budgetDraft ?? JSON.parse(JSON.stringify(b));
    const adviser = state.derived.adviser_active;
    const revenue = state.last_budget.revenue || 0;
    const spending = revenue * draft.spending_ratio;
    let html = slider('tax_rate', 'Tax rate (% of GDP)', draft.tax_rate * 100, 5, 25, 0.5, `${num(draft.tax_rate * 100, 1)}%`);
    html += slider('spending_ratio', 'Spending vs revenue', draft.spending_ratio * 100, 50, adviser ? 100 : 200, 1,
        `${num(draft.spending_ratio * 100)}%`);
    if (adviser) html += '<div class="note">The foreign financial adviser forbids deficits.</div>';
    const total = BUDGET_LINES.reduce((s, [k]) => s + draft.shares[k], 0) || 1;
    for (const [k, label] of BUDGET_LINES) {
        const share = draft.shares[k] / total;
        html += slider('share-' + k, label, draft.shares[k] * 100, 0, 80, 1,
            `${num(share * 100)}% · ${num(spending * share, 1)} mln/mo`);
    }
    html += budgetProjection(draft, b);
    html += `<div class="budget-buttons">
        <button id="btn-budget-apply" class="ok" ${budgetDraft ? '' : 'disabled'}>Apply budget</button>
        <button id="btn-budget-reset" ${budgetDraft ? '' : 'disabled'}>Reset</button></div>
        <div class="note">Deficits are covered from the treasury, then by printing money (inflation).</div>`;
    $('budget-form').innerHTML = loc(html);

    const onInput = (key, value) => {
        budgetDraft = budgetDraft ?? JSON.parse(JSON.stringify(state.nations[me()].budget));
        if (key === 'tax_rate' || key === 'spending_ratio') budgetDraft[key] = value / 100;
        else budgetDraft.shares[key.slice(6)] = value / 100;
        renderBudgetForm(state.nations[me()].budget);
    };
    $('budget-form').querySelectorAll('input[type=range]').forEach((el) => {
        el.oninput = () => onInput(el.dataset.key, parseFloat(el.value));
    });
    $('btn-budget-apply').onclick = async () => {
        const draftCopy = budgetDraft;
        budgetDraft = null;
        if (!(await act('/budget', draftCopy))) budgetDraft = draftCopy;
        render();
    };
    $('btn-budget-reset').onclick = () => { budgetDraft = null; render(); };
}

// budgetProjection estimates next month's balance under the draft budget.
function budgetProjection(draft, b) {
    const r = state.last_budget;
    const p = state.nations[me()];
    const revenue = (r.revenue || 0) + (r.tax_revenue || 0) * (draft.tax_rate / Math.max(b.tax_rate, 0.01) - 1);
    const spending = Math.max(0, revenue) * draft.spending_ratio;
    const balance = revenue - spending - (r.projects || 0) - (r.debt_service || 0);
    const months = balance < 0 ? (p.treasury || 0) / -balance : Infinity;
    let verdict;
    if (balance >= 0) verdict = `<span class="pos">surplus ${num(balance, 1)} mln/mo</span>`;
    else if (months >= 12) verdict = `deficit ${num(-balance, 1)} mln/mo — the treasury lasts over a year`;
    else if (months >= 1) verdict = `<span class="neg">deficit ${num(-balance, 1)} mln/mo — treasury empty in ${num(months)} months, then printing</span>`;
    else verdict = `<span class="neg">deficit ${num(-balance, 1)} mln/mo will be printed — inflation will rise</span>`;
    return `<div class="note">Projected (with projects and debt service): ${verdict}</div>`;
}

function slider(key, label, value, min, max, step, shown) {
    return `<div class="slider-row"><div class="head"><span>${label}</span><span>${shown}</span></div>
        <input type="range" data-key="${key}" min="${min}" max="${max}" step="${step}" value="${value}"></div>`;
}

function renderBudgetReport() {
    const r = state.last_budget;
    const rows = [
        ['Tax revenue', r.tax_revenue],
        ['− tariff cuts', -r.customs_loss],
        ['− concessions abroad', -r.concession_cost],
        ['Spending', -r.spending],
        ['Province projects', -(r.projects || 0)],
        ['Raw-material trade (vs 1921)', r.raw_trade || 0],
        ['Foreign debt service', -r.debt_service],
        ['Money printed', r.printed],
        ['Balance', r.balance],
    ];
    $('budget-report').innerHTML = rows.map(([k, v]) =>
        `<tr><td>${k}</td><td class="${v < -0.05 ? 'neg' : ''}">${num(Math.abs(v) < 0.05 ? 0 : v, 1)}</td></tr>`).join('') +
        '<tr><td colspan="2" class="note">mln zł per month</td></tr>';
}

function termsText(type, t) {
    let s;
    if (type === 'loan') {
        s = `${num(t.amount)} mln zł at ${num(t.interest_rate * 100, 2)}% for ${num(t.duration_months / 12, 0)} yrs` +
            (t.grace_months ? `, ${t.grace_months} months grace` : '');
    } else if (type === 'arms') {
        const u = state.derived.unit_types.find((x) => x.id === t.sector);
        s = `${t.quantity} × ${esc(u?.name)} for ${num(t.amount)} mln zł` + (t.duration_months ? ` on credit at ${num(t.interest_rate * 100, 2)}% for ${num(t.duration_months / 12)} yrs` : ' (cash)');
    } else if (type === 'licence') {
        s = `${esc(state.derived.techs.find((x) => x.id === t.sector)?.name)} for ${num(t.amount)} mln zł`;
    } else if (type === 'trade') {
        s = `tariffs −${num(t.tariff_cut * 100)}% for ${num(t.duration_months / 12, 0)} yrs`;
    } else {
        s = `${esc(state.derived.sectors[t.sector] || t.sector)}: ${num(t.amount)} mln zł, ${num(t.interest_rate * 100, 1)}%/yr to the investor, ${num(t.duration_months / 12, 0)} yrs`;
    }
    const conds = (t.conditions || []).map((c) =>
        `<span class="tag cond" title="${esc(state.derived.conditions[c]?.description)}">${esc(state.derived.conditions[c]?.name || c)}</span>`).join(' ');
    return s + (conds ? ' ' + conds : '');
}

function renderOffers() {
    const offers = state.proposals || [];
    if (!offers.length) {
        $('offers').innerHTML = loc('<div class="muted">No offers. Lenders and trading partners approach Poland from time to time; you can also negotiate below.</div>');
        return;
    }
    $('offers').innerHTML = offers.map((o) => `<div class="card">
        <div class="row"><div><span class="title">${esc(nationName(o.partner))}</span>
            <span class="tag">${o.kind === 'counter' ? 'counter-offer' : 'offer'} · ${o.type}</span></div>
            <div><button class="small ok" data-accept="${o.id}">Accept</button>
            <button class="small danger" data-decline="${o.id}">Decline</button></div></div>
        <div>${termsText(o.type, o.terms)}</div>
        <div class="note">${esc(o.message)} Expires after ${o.expires_turn - state.turn} month(s).</div></div>`).join('');
    $('offers').querySelectorAll('[data-accept]').forEach((b) => b.onclick = () => act('/respond', { id: b.dataset.accept, accept: true }));
    $('offers').querySelectorAll('[data-decline]').forEach((b) => b.onclick = () => act('/respond', { id: b.dataset.decline, accept: false }));
}

function renderAgreements() {
    const list = [...state.agreements].sort((a, b) => (a.status === 'active' ? 0 : 1) - (b.status === 'active' ? 0 : 1));
    if (!list.length) { $('agreements').innerHTML = '<div class="muted">None.</div>'; return; }
    $('agreements').innerHTML = `<table class="grid"><tr><th>Agreement</th><th>Terms</th><th class="num">Outstanding</th>
        <th class="num">Paid/mo</th><th>Status</th><th></th></tr>` + list.map((a) => {
        const active = a.status === 'active';
        const debt = a.type === 'loan' || (a.type === 'arms' && a.terms.duration_months > 0);
        let actions = '';
        if (active && debt) {
            actions = `<button class="small" data-repay="${a.id}" ${state.nations[me()].treasury >= a.outstanding ? '' : 'disabled'}>Repay</button>
                <button class="small danger" data-cancel="${a.id}" title="Stop paying: default">Suspend</button>`;
        } else if (active) {
            actions = `<button class="small danger" data-cancel="${a.id}">${a.type === 'trade' ? 'Denounce' : 'Nationalise'}</button>`;
        }
        const left = debt ? '' : ` <span class="muted">(${a.terms.duration_months - a.months_elapsed} mo left)</span>`;
        return `<tr class="${active ? '' : 'muted'}"><td>${esc(a.name)}<br><span class="muted">${esc(a.signed_date)}</span></td>
            <td>${termsText(a.type, a.terms)}${left}</td>
            <td class="num">${debt ? num(a.outstanding) : '—'}</td>
            <td class="num">${debt && active ? num(a.last_payment, 1) : '—'}</td>
            <td>${a.status}${a.missed_in_a_row ? ` <span class="neg">(${a.missed_in_a_row} missed)</span>` : ''}</td>
            <td>${actions}</td></tr>`;
    }).join('') + '</table>';
    $('agreements').querySelectorAll('[data-repay]').forEach((b) => b.onclick = () => act('/agreement/repay', { id: b.dataset.repay }));
    $('agreements').querySelectorAll('[data-cancel]').forEach((b) => b.onclick = () => {
        if (confirm('Are you sure? This will damage relations (and suspending a loan is a default).')) {
            act('/agreement/cancel', { id: b.dataset.cancel });
        }
    });
}

function renderLenders() {
    const rows = state.derived.lenders.map((l) => {
        const n = state.nations[l.id];
        const cond = l.condition ? `${esc(state.derived.conditions[l.condition].name)} (above ${num(l.condition_above)})` : '—';
        return `<tr><td>${esc(l.name)}</td><td class="num">${num(n.relations)}</td><td class="num">${num(l.limit)}</td>
            <td class="num">${num(l.exposure)}</td><td class="num">${num(Math.max(0, l.free))}</td>
            <td class="num">${num(l.indicative_rate * 100, 2)}%</td><td>${cond}</td>
            <td>${(l.sectors || []).map((s) => esc(state.derived.sectors[s])).join(', ') || '—'}</td></tr>`;
    }).join('');
    $('lenders').innerHTML = `<table class="grid"><tr><th>Lender</th><th class="num">Relations</th><th class="num">Limit</th>
        <th class="num">Exposure</th><th class="num">Free</th><th class="num">Indicative rate*</th><th>Asks for large loans</th>
        <th>Concession interest</th></tr>${rows}</table>
        <div class="note">* for a 100 mln zł, 15-year loan without conditions. Rates depend on your credit rating, relations,
        the lender's strategic interest and the conditions you accept. Lending dries up in a depression.</div>`;
}

function buildProposeForm() {
    const partners = state.nation_order.filter((id) => id !== me());
    const condBoxes = Object.values(state.derived.conditions).map((c) =>
        `<label title="${esc(c.description)}"><input type="checkbox" name="cond" value="${c.id}"> ${esc(c.name)}</label>`).join('');
    $('propose-form').innerHTML = `<div class="form-grid">
        <label>Partner<select id="p-partner">${partners.map((id) => `<option value="${id}">${esc(nationName(id))}</option>`).join('')}</select></label>
        <label>Type<select id="p-type"><option value="loan">Loan</option><option value="trade">Trade treaty</option>
            <option value="concession">Concession</option></select></label>
        <label class="f-amount">Amount (mln zł)<input id="p-amount" type="number" value="200" min="10" step="10"></label>
        <label class="f-rate">Interest % / yr<input id="p-rate" type="number" value="7" min="0" max="30" step="0.25"></label>
        <label>Duration (years)<input id="p-years" type="number" value="15" min="1" max="40"></label>
        <label class="f-grace">Grace (months)<input id="p-grace" type="number" value="12" min="0" max="60"></label>
        <label class="f-tariff hidden">Tariff cut %<input id="p-tariff" type="number" value="20" min="5" max="50" step="5"></label>
        <label class="f-sector hidden">Sector<select id="p-sector">${Object.entries(state.derived.sectors).map(([k, v]) =>
            `<option value="${k}">${esc(v)}</option>`).join('')}</select></label>
        <div class="wide"><div class="note">Conditions you offer (each lowers the rate the partner asks):</div>
            <div class="conds">${condBoxes}</div></div>
        <div class="wide"><button id="btn-propose" class="primary">Propose</button>
            <span id="p-hint" class="note"></span></div></div>`;
    const sync = () => {
        const t = $('p-type').value;
        document.querySelectorAll('.f-amount,.f-rate').forEach((e) => e.classList.toggle('hidden', t === 'trade'));
        document.querySelector('.f-grace').classList.toggle('hidden', t !== 'loan');
        document.querySelector('.f-tariff').classList.toggle('hidden', t !== 'trade');
        document.querySelector('.f-sector').classList.toggle('hidden', t !== 'concession');
        document.querySelector('.f-rate').firstChild.textContent = t === 'concession' ? 'Revenue share % / yr' : 'Interest % / yr';
        const left = state.negotiations?.[$('p-partner').value] ?? 0;
        $('p-hint').textContent = `Rounds of talks this month: ${left}/3`;
    };
    $('p-type').onchange = sync;
    $('p-partner').onchange = sync;
    sync();
    $('btn-propose').onclick = propose;
}

async function propose() {
    const type = $('p-type').value;
    const terms = {
        amount: parseFloat($('p-amount').value) || 0,
        interest_rate: (parseFloat($('p-rate').value) || 0) / 100,
        duration_months: Math.round((parseFloat($('p-years').value) || 0) * 12),
        grace_months: type === 'loan' ? parseInt($('p-grace').value, 10) || 0 : 0,
        tariff_cut: (parseFloat($('p-tariff').value) || 0) / 100,
        sector: type === 'concession' ? $('p-sector').value : '',
        conditions: [...document.querySelectorAll('input[name=cond]:checked')].map((e) => e.value),
    };
    const data = await act('/propose', { partner: $('p-partner').value, type, terms });
    if (!data) return;
    setState(data.state);
    const r = data.result;
    $('propose-result').innerHTML = `<div class="result ${r.outcome}"><b>${r.outcome.toUpperCase()}</b> — ${esc(r.message)}
        ${r.outcome === 'countered' ? '<div class="note">The counter-offer is listed above under offers; it is valid until the end of next month.</div>' : ''}</div>`;
    $('p-partner').onchange();
}

function renderMilitary() {
    const m = state.military;
    m.queue = m.queue || [];
    m.units = m.units || {};
    const d = state.derived;
    const p = state.nations[me()];
    const ger = state.nations.GER, sov = state.nations.SOV;
    const ratio = (x) => (p.military_stock > 0 ? x.military_stock / p.military_stock : 0);
    let html = `<div class="card"><div class="row"><div><b>Military strength ${num(m.power)}</b>
        · Germany ${num(ger.military_stock)} (${num(ratio(ger), 1)}×) · Soviet Union ${num(sov.military_stock)} (${num(ratio(sov), 1)}×)</div></div>
        <div class="note">Military budget last month: ${num(state.last_budget.lines.military, 1)} mln zł · upkeep ${num(m.upkeep, 1)}
        · free for training & production ${num(m.free, 1)} · reserves ${num(m.reserves, 2)} mln men · spare equipment ${num(m.stockpile)} mln zł</div>
        ${m.free < 0 ? '<div class="neg">Upkeep exceeds the military budget: formations are being disbanded.</div>' : ''}</div>`;

    if (state.tech.researched.nuclear_weapon) {
        const bombers = m.units.bomber || 0;
        html += `<h3>☢ Atomic bombs</h3><div class="card nuke"><div class="row"><div><b>Bombs ready: ${m.nukes || 0}</b>
            · bomber squadrons to carry them: ${num(bombers, bombers % 1 ? 1 : 0)}</div>
            <div>${m.nuke_build ? `<span class="muted">Next bomb in ${m.nuke_build} month(s)</span>` :
            `<button id="btn-nuke-build" class="small">Build an atomic bomb · 300 mln zł, 6 months</button>`}</div></div>
            <div class="note">Paid from the treasury. A bomb is dropped from the War tab on an enemy army or capital; ${bombers < 1 ? '<span class="neg">without a bomber squadron it cannot be delivered</span>' : 'a bomber squadron carries it'}.
            The bomb also deters: a nuclear Poland is rarely attacked.</div></div>`;
    }
    html += `<h3>Doctrine & training</h3><div class="form-grid">
        <label>Doctrine<select id="m-doctrine">${Object.entries(d.doctrines).map(([k, v]) =>
            `<option value="${k}" ${k === m.doctrine ? 'selected' : ''}>${esc(v.name)}</option>`).join('')}</select></label>
        <label>Training share of free money (%)<input id="m-training" type="number" min="0" max="100" step="5" value="${Math.round(m.training_share * 100)}"></label>
        <div><button id="m-policy">Apply</button></div>
        <div class="note" id="m-doc-desc">${esc(d.doctrines[m.doctrine].description)}${m.doctrine_months > 0 ? ` Adapting: ${m.doctrine_months} months left (−10%).` : ''}</div></div>`;

    html += `<h3>Forces</h3><table class="grid"><tr><th>Formation</th><th class="num">Count</th><th class="num">Quality</th>
        <th class="num">Power</th><th class="num">Cost</th><th class="num">Upkeep/mo</th><th></th></tr>`;
    for (const u of d.unit_types) {
        const n = m.units[u.id] || 0;
        const q = d.unit_quality[u.id];
        const locked = u.requires && !state.tech.researched[u.requires];
        html += `<tr><td>${esc(u.name)}${u.tech_bonus && !state.tech.researched[u.tech_bonus] ?
            ` <span class="muted" title="+30% with this technology">(${esc(d.techs.find((t) => t.id === u.tech_bonus)?.name)})</span>` : ''}</td>
            <td class="num">${num(n, n % 1 ? 1 : 0)}</td><td class="num">${num(q * 100)}%</td><td class="num">${num(n * u.power * q)}</td>
            <td class="num">${num(u.cost)}</td><td class="num">${num(u.upkeep, 1)}</td>
            <td>${locked ? `<span class="muted">needs ${esc(d.techs.find((t) => t.id === u.requires)?.name)}</span>` :
            `<button class="small" data-build="${u.id}" data-n="1">+1</button> <button class="small" data-build="${u.id}" data-n="5">+5</button>`}
            ${n >= 1 ? `<button class="small danger" data-disband="${u.id}">−1</button>` : ''}</td></tr>`;
    }
    html += '</table>';
    html += renderAir();
    html += renderNavy();

    const ind = state.industry || {};
    html += `<h3>Production queue (${m.queue.length})</h3>
        <div class="note">Domestic capacity per month: ${Object.entries(BRANCH_NAMES).map(([b, name]) =>
            `${name.toLowerCase()} ${num(ind.capacity?.[b] || 0)}`).join(' · ')} mln zł (Industry tab). What the factories cannot make
        is bought abroad at +40%${ind.import_access < 1 ? ', now limited by the blockade' : ''}.</div>`;
    html += m.queue.length ? m.queue.map((o, i) => {
        const u = d.unit_types.find((x) => x.id === o.unit);
        return `<div class="card"><div class="row"><span>${i + 1}. ${esc(u.name)}</span>
            <button class="small danger" data-dequeue="${i}">Remove</button></div>
            <div class="progress"><div style="width:${(o.progress / u.cost) * 100}%"></div></div></div>`;
    }).join('') : '<div class="muted">Empty — free money buys spare equipment.</div>';

    html += '<h3>Arms market</h3><table class="grid"><tr><th>Seller</th><th>Formations</th><th>Production licences</th></tr>';
    for (const [id, cat] of Object.entries(d.arms_catalog)) {
        const n = state.nations[id];
        const units = cat.units.filter((o) => state.date.year >= o.from).map((o) =>
            `<button class="small" data-arms="${id}" data-item="${o.item}" data-price="${o.price}">${esc(d.unit_types.find((u) => u.id === o.item).name)} · ${num(o.price)}</button>`).join(' ');
        const lic = cat.licences.filter((o) => state.date.year >= o.from && !state.tech.researched[o.item]).map((o) =>
            `<button class="small" data-licence="${id}" data-item="${o.item}">${esc(d.techs.find((t) => t.id === o.item).name)} · ${num(o.price)}</button>`).join(' ');
        html += `<tr><td>${esc(n.name)} <span class="muted">(${num(n.relations)})</span></td><td>${units || '—'}</td><td>${lic || '—'}</td></tr>`;
    }
    html += `</table><div class="note">Prices in mln zł per formation. Purchases can be paid in cash or on credit (an arms loan).
        Licences give 70% of a technology's research at once.</div>`;
    const tab = $('tab-military');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;

    $('btn-nuke-build') && ($('btn-nuke-build').onclick = () => act('/military/nuke', {}));
    $('m-policy').onclick = () => act('/military/policy', { doctrine: $('m-doctrine').value, training: (parseFloat($('m-training').value) || 0) / 100 });
    tab.querySelectorAll('[data-build]').forEach((b) => b.onclick = () => act('/military/queue', { unit: b.dataset.build, count: parseInt(b.dataset.n, 10) }));
    tab.querySelectorAll('[data-disband]').forEach((b) => b.onclick = () => confirm('Disband one formation? Its soldiers go to the reserve.') &&
        act('/military/disband', { unit: b.dataset.disband, count: 1 }));
    tab.querySelectorAll('[data-dequeue]').forEach((b) => b.onclick = () => act('/military/dequeue', { index: parseInt(b.dataset.dequeue, 10) }));
    bindNavy(tab);
    const am = $('air-apply');
    if (am) am.onclick = () => act('/air/missions', { fighters: $('air-fighters').value, bombers: $('air-bombers').value, target: $('air-target').value });
    tab.querySelectorAll('[data-arms]').forEach((b) => b.onclick = async () => {
        const qty = parseInt(prompt(`How many? (${b.dataset.price} mln zł each)`, '2'), 10);
        if (!qty) return;
        const years = parseInt(prompt('Credit period in years (0 = pay cash now):', '10'), 10) || 0;
        const rate = years ? (parseFloat(prompt('Interest you offer (% per year):', '7')) || 0) / 100 : 0;
        const data = await act('/propose', { partner: b.dataset.arms, type: 'arms',
            terms: { sector: b.dataset.item, quantity: qty, duration_months: years * 12, interest_rate: rate } });
        if (data) { setState(data.state); toast(`${data.result.outcome.toUpperCase()}: ${data.result.message}`); }
    });
    tab.querySelectorAll('[data-licence]').forEach((b) => b.onclick = async () => {
        const data = await act('/propose', { partner: b.dataset.licence, type: 'licence', terms: { sector: b.dataset.item } });
        if (data) { setState(data.state); toast(`${data.result.outcome.toUpperCase()}: ${data.result.message}`); }
    });
}

const POLICY_LABELS = {
    land_reform: ['Land reform', { none: 'None', moderate: 'Moderate (parcellation with compensation)', radical: 'Radical (expropriation of estates)' }],
    minorities: ['Minority policy', { assimilation: 'Assimilation', tolerance: 'Tolerance', autonomy: 'Autonomy (Galicia, Volhynia)' }],
    labour: ['Labour law', { liberal: 'Liberal', social: 'Social (8-hour day, insurance)' }],
    press: ['Press', { free: 'Free', censored: 'Censored' }],
};
const REGIME_NAMES = { democracy: 'Parliamentary democracy', authoritarian: 'Guided democracy (strong executive)', dictatorship: 'Dictatorship (rule by decree)' };

function renderPolitics() {
    const pol = state.politics;
    const d = state.derived;
    const party = (id) => d.parties.find((x) => x.id === id);
    const bar = (shares) => `<div class="party-bar">${d.parties.filter((x) => (shares[x.id] || 0) > 0.003).map((x) =>
        `<div style="width:${shares[x.id] * 100}%;background:${x.color}" title="${esc(x.name)} ${pct(shares[x.id])}"></div>`).join('')}</div>`;
    const gov = pol.government.length ? pol.government.map((id) => esc(party(id).name)).join(' + ') : '<span class="neg">Non-party cabinet of experts</span>';
    let html = `<div class="card"><div class="row"><div><b>${esc(REGIME_NAMES[pol.regime])}</b></div>
        <div>${pol.regime === 'dictatorship' ? 'No elections' : `Next election: ${esc(['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'][pol.next_election.month - 1])} ${pol.next_election.year}`}</div></div>
        <div>Government: ${gov}</div>
        <table class="kv" style="margin-top:6px">
        <tr><td>Legitimacy</td><td>${num(pol.legitimacy)}</td></tr>
        <tr><td>Army loyalty</td><td>${num(pol.army_loyalty)}</td></tr>
        <tr><td>Unrest (taxes lost in disloyal provinces)</td><td class="${pol.unrest > 0.01 ? 'neg' : ''}">${pct(pol.unrest)}</td></tr>
        <tr><td>Coalition patience</td><td class="${pol.patience <= 2 ? 'neg' : ''}">${pol.patience} / 6 months</td></tr></table></div>`;

    html += `<h3>Parties</h3><div class="note">Popular support</div>${bar(pol.support)}
        ${pol.seats ? `<div class="note">Seats after the ${esc(pol.last_election)} election</div>${bar(pol.seats)}` : ''}
        <table class="grid"><tr><th>Party</th><th class="num">Support</th><th class="num">Seats</th><th>Programme</th></tr>
        ${d.parties.map((x) => `<tr><td><span class="swatch" style="background:${x.color}"></span>${esc(x.name)}${pol.government.includes(x.id) ? ' <span class="tag cond">govt</span>' : ''}</td>
            <td class="num">${pct(pol.support[x.id])}</td><td class="num">${pol.seats ? pct(pol.seats[x.id] || 0) : '—'}</td>
            <td class="muted">${esc(x.description)}</td></tr>`).join('')}</table>`;

    html += '<h3>Coalition demands</h3>';
    html += d.demands.length ? d.demands.map((x) => `<div class="${x.met ? 'pos' : 'neg'}">${x.met ? '✓' : '✗'} ${esc(party(x.party).name)}: ${esc(x.text)}</div>`).join('') +
        '<div class="note">Each broken demand costs stability every month and wears down the coalition\'s patience. When it runs out the government falls.</div>' :
        '<div class="muted">No coalition to satisfy.</div>';

    html += '<h3>Policies</h3><div class="form-grid">';
    for (const [key, [label, names]] of Object.entries(POLICY_LABELS)) {
        html += `<label>${label}<select data-policy="${key}">${d.policy_options[key].map((v) =>
            `<option value="${v}" ${pol.policies[key] === v ? 'selected' : ''}>${esc(names[v])}</option>`).join('')}</select></label>`;
    }
    html += '</div>';

    html += `<h3>Regime</h3><div class="budget-buttons">
        ${pol.regime !== 'dictatorship' ? '<button data-pact="early_election">Dissolve parliament</button>' : ''}
        ${pol.regime === 'democracy' ? '<button data-pact="authoritarian" title="Needs army loyalty ≥ 50">Strengthen the executive</button>' : ''}
        ${pol.regime !== 'dictatorship' ? '<button class="danger" data-pact="rule_by_decree" title="Needs army loyalty ≥ 60">Rule by decree</button>' : ''}
        ${pol.regime !== 'democracy' ? '<button class="ok" data-pact="restore_democracy">Restore democracy</button>' : ''}</div>
        <div class="note">A coup becomes possible when stability falls below 22 and the army is disloyal.</div>`;

    const provs = [...state.provinces].sort((a, b) => a.loyalty - b.loyalty);
    html += `<h3>Loyalty of the provinces</h3><table class="grid"><tr><th>Province</th><th>Minorities</th><th class="num">Loyalty</th></tr>
        ${provs.map((p) => `<tr><td>${esc(p.name)}</td><td class="muted">${Object.entries(p.minorities || {}).map(([k, v]) => `${k} ${pct(v, 0)}`).join(', ')}</td>
            <td class="num ${p.loyalty < 40 ? 'neg' : ''}">${num(p.loyalty)}</td></tr>`).join('')}</table>`;

    const tab = $('tab-politics');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    tab.querySelectorAll('[data-policy]').forEach((s) => s.onchange = () => act('/politics/policy', { key: s.dataset.policy, value: s.value }));
    tab.querySelectorAll('[data-pact]').forEach((b) => b.onclick = () => confirm(`${b.textContent}?`) && act('/politics/action', { action: b.dataset.pact }));
}

const POSTURE_NAMES = { defend: 'Hold the line', attack: 'Offensive', delay: 'Fighting retreat' };
const PEACE_TERMS = {
    white: ['White peace', 'Status quo ante: all occupied land is returned.'],
    uti_possidetis: ['Peace on the front line', 'Each side keeps what it holds (Poland cedes occupied provinces).'],
    annex: ['Victor\'s peace', 'Poland keeps the land it has taken and gets back what it lost.'],
    indemnity: ['Pay an indemnity', 'White peace, and Poland pays 4% of a year\'s GDP: the way out of a war that cannot be won.'],
    reparations: ['Demand reparations', 'White peace, and the enemy pays Poland: for a war Poland is winning.'],
};

// ---------- industry ----------

const PLANT_ICONS = {
    coal_mine: ['Coal', '#3a3a3a'], iron_mine: ['Ore', '#8a4b2a'], oil_wells: ['Oil', '#1f1f1f'], power: ['⚡', '#c9a227'],
    steelworks: ['Steel', '#5b6b7a'], refinery: ['Ref', '#4a3a6a'], synthetic_fuel: ['Syn', '#6a3a5a'], industry: ['Ind', '#3f6a8a'],
    arms_works: ['Arms', '#7a2a2a'], vehicle_works: ['Tank', '#556b2f'], aircraft_works: ['Air', '#2a5a8a'], shipyard: ['Ship', '#1f4f6f'],
};
const BRANCH_NAMES = { army: 'Infantry & artillery', armour: 'Armour & motorised', air: 'Aircraft', navy: 'Warships' };

function provinceHeld(p) {
    const rc = state.region_control || {};
    return !p.ceded && (rc[p.region] ? rc[p.region] === me() : true);
}

function plantWorking(type, prov) {
    if (prov && !provinceHeld(prov)) return 0;
    return state.industry?.working?.[type] ?? 1;
}

function plantList(prov) {
    return Object.entries(prov.plants || {}).filter(([, n]) => n > 0)
        .sort((a, b) => Object.keys(PLANT_ICONS).indexOf(a[0]) - Object.keys(PLANT_ICONS).indexOf(b[0]));
}

function plantName(type) {
    return state.derived.plant_types.find((t) => t.id === type)?.name || type;
}

function renderIndustry() {
    const ind = state.industry;
    const tab = $('tab-industry');
    if (!ind || !ind.goods) { tab.innerHTML = '<div class="muted">Industry needs the world map.</div>'; return; }
    const d = state.derived;
    const trade = state.last_budget.raw_trade || 0;
    let html = `<div class="card"><div class="row">
        <div><b>Raw-material trade:</b> ${num(ind.trade, 1)} mln zł/month
          <span class="muted">(${trade >= 0 ? '+' : ''}${num(trade, 1)} compared with 1921, in the budget)</span></div>
        <div>Imports possible: <span class="${ind.import_access < 1 ? 'neg' : ''}">${pct(ind.import_access, 0)}</span></div></div>
        <div class="row"><div>Fuel for tanks and aircraft: <span class="${ind.fuel_factor < 0.995 ? 'neg' : 'pos'}">${pct(ind.fuel_factor, 0)}</span></div>
        <div>Factories idle for lack of inputs: <span class="${ind.shortage > 0.005 ? 'neg' : ''}">${pct(ind.shortage, 0)}</span></div></div>
        <div class="note">Mines and wells extract what a province has; power plants, steelworks and refineries turn it into power, steel
        and fuel for factories and armament works. In peacetime shortages are imported and surpluses exported. In wartime the sea
        is closed: only friendly neighbours can supply, plants in occupied provinces stop, and a fuel shortage grounds tanks and
        aircraft. Build plants from a province's panel on the map; move them away from the border with "Evacuate".</div></div>`;

    html += `<h3>Goods (units per month)</h3><table class="grid"><tr><th>Good</th><th class="num">Production</th><th class="num">Demand</th>
        <th class="num">Imports</th><th class="num">Exports</th><th class="num">Supplied</th><th class="num">Price</th></tr>`;
    for (const g of d.goods) {
        const s = ind.goods[g.id];
        html += `<tr><td>${esc(g.name)}${g.id === 'fuel' && s.military_use ? ` <span class="muted">(army ${num(s.military_use, 1)})</span>` : ''}</td>
            <td class="num">${num(s.production, 1)}</td><td class="num">${num(s.demand, 1)}</td>
            <td class="num">${s.imports > 0.05 ? num(s.imports, 1) : '—'}</td><td class="num">${s.exports > 0.05 ? num(s.exports, 1) : '—'}</td>
            <td class="num ${s.satisfied < 0.999 ? 'neg' : ''}">${pct(s.satisfied, 0)}</td><td class="num">${g.price ? num(g.price, 1) : 'not traded'}</td></tr>`;
    }
    html += '</table>';

    html += `<h3>Military production capacity (mln zł per month)</h3><table class="grid"><tr><th>Branch</th><th class="num">Capacity</th>
        <th class="num">Used last month</th></tr>`;
    for (const [b, name] of Object.entries(BRANCH_NAMES)) {
        html += `<tr><td>${name}</td><td class="num">${num(ind.capacity?.[b] || 0, 1)}</td><td class="num">${num(ind.capacity_used?.[b] || 0, 1)}</td></tr>`;
    }
    html += `</table><div class="note">Formations beyond domestic capacity are bought abroad at +40%${ind.import_access < 1 ? ' — now only as far as imports reach' : ''}.
        Last month abroad: ${num(ind.arms_imports || 0, 1)} mln zł.</div>`;

    const provs = (state.provinces || []).filter((p) => !p.ceded);
    html += `<h3>Plants by province</h3><table class="grid"><tr><th>Province</th><th>Plants (level · working)</th><th>Resources</th><th>Evacuate</th></tr>`;
    for (const p of provs) {
        const list = plantList(p);
        const held = provinceHeld(p);
        const movable = list.filter(([t]) => !d.plant_types.find((x) => x.id === t)?.resource);
        html += `<tr><td>${esc(p.name)}${held ? '' : ' <span class="neg">occupied</span>'}</td>
            <td>${list.map(([t, n]) => { const w = plantWorking(t, p);
                return `<span class="plant-chip ${w < 0.999 ? 'idle' : ''}" title="${pct(w, 0)} working">${esc(plantName(t))} ${n}</span>`; }).join(' ') || '<span class="muted">—</span>'}</td>
            <td class="muted">${esc((p.resources || []).join(', ') || '—')}</td>
            <td>${held && movable.length ? `<select data-ev-type="${p.region}">${movable.map(([t]) => `<option value="${t}">${esc(plantName(t))}</option>`).join('')}</select>
                → <select data-ev-to="${p.region}">${provs.filter((q) => q !== p && provinceHeld(q)).map((q) =>
                    `<option value="${q.region}">${esc(q.name)}</option>`).join('')}</select>
                <button class="small" data-evacuate="${p.region}">Move</button>` : ''}</td></tr>`;
    }
    html += '</table><div class="note">Moving a plant takes three months by rail and costs 30% of its price; it does not work meanwhile. Mines and wells stay where the deposits are.</div>';
    if ((ind.relocations || []).length) {
        html += '<h3>In transit</h3>' + ind.relocations.map((r) =>
            `<div>${esc(plantName(r.type))}: ${esc(regionName(r.from))} → ${esc(regionName(r.to))}, ${r.months_left} months left</div>`).join('');
    }
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    tab.querySelectorAll('[data-evacuate]').forEach((b) => b.onclick = () => {
        const r = b.dataset.evacuate;
        const type = tab.querySelector(`[data-ev-type="${r}"]`).value;
        const to = parseInt(tab.querySelector(`[data-ev-to="${r}"]`).value, 10);
        confirm(`Move one level of ${plantName(type)} to ${regionName(to)}?`) && act('/industry/relocate', { from: parseInt(r, 10), type, to });
    });
    syncIndustryMap();
}

function syncIndustryMap() {
    if (!mapView?.m) return;
    mapView.industry = (state.provinces || []).filter((p) => !p.ceded).map((p) => {
        const reg = mapView.m.regions[p.region];
        return { x: reg.x, y: reg.y, items: plantList(p).map(([t, n]) => ({
            label: `${PLANT_ICONS[t]?.[0] || t} ${n}`, color: PLANT_ICONS[t]?.[1] || '#444', dim: plantWorking(t, p) < 0.5 })) };
    }).filter((x) => x.items.length);
    mapView.render();
}

const ORDER_NAMES = { hold: 'Hold', delay: 'Fighting retreat', move: 'Move', attack: 'Attack', land: 'Landing', airdrop: 'Airdrop' };
const FLEET_ORDER_NAMES = { hold: 'Hold the zone', move: 'Sail', raid: 'Raid shipping', bombard: 'Bombard' };
let selectedArmy = null;
let selectedFleet = null;
let openFleet = null;

// ---------- the air force ----------

const AIR_NAMES = { front: 'Air superiority over the front', defend: 'Defend the cities', support: 'Support the army',
    strategic: 'Strategic bombing', naval: 'Strike enemy fleets', reserve: 'Reserve' };

function skyBar(sky) {
    const p = Math.round((sky + 1) * 50);
    return `<span class="sky-bar" title="Control of the sky: ${Math.round(sky * 100)}"><span style="width:${p}%"></span></span>`;
}

function renderAir() {
    const av = state.derived.air;
    if (!av) return '';
    const air = state.air || {};
    const enemies = state.wars.map((w) => w.enemy);
    let html = `<h3>✈ Air Force</h3><div class="note">Fighters ${num(av.fighters)} · bombers ${num(av.bombers)} · anti-aircraft ${num(av.aa)} (strength).
        Aircraft fly from the armies and the garrison alike; their missions decide what they do in a war. Build fighters, bombers and
        anti-aircraft regiments above.</div>
        <div class="form-grid">
          <label>Fighters<select id="air-fighters">${['front', 'defend'].map((k) => `<option value="${k}" ${(air.fighters || 'front') === k ? 'selected' : ''}>${AIR_NAMES[k]}</option>`).join('')}</select></label>
          <label>Bombers<select id="air-bombers">${['support', 'strategic', 'naval', 'reserve'].map((k) => `<option value="${k}" ${(air.bombers || 'support') === k ? 'selected' : ''}>${AIR_NAMES[k]}</option>`).join('')}</select></label>
          <label>Bombing target<select id="air-target"><option value="">every enemy</option>${enemies.map((id) =>
              `<option value="${id}" ${air.target === id ? 'selected' : ''}>${esc(nationName(id))}</option>`).join('')}</select></label>
          <div><button id="air-apply">Apply</button></div>
          <div class="note">${esc(av.missions[air.fighters || 'front'])} ${esc(av.missions[air.bombers || 'support'])}</div>
        </div>`;
    const fronts = (state.derived.fronts || []).filter((f) => f.air_report);
    if (fronts.length) {
        html += `<table class="grid" style="margin-top:6px"><tr><th>War</th><th>Sky</th><th>Last month</th></tr>${fronts.map((f) =>
            `<tr><td>${esc(f.name)}</td><td>${skyBar(f.sky || 0)}</td><td class="note">${esc(f.air_report)}</td></tr>`).join('')}</table>`;
    } else if (state.wars.length) {
        html += '<div class="muted">No enemy within reach of Polish aircraft.</div>';
    }
    return html;
}

// ---------- the navy ----------

function shipSummary(ships) {
    const types = state.derived.unit_types;
    return types.filter((t) => (ships?.[t.id] || 0) >= 0.05).map((t) => `${num(ships[t.id], ships[t.id] % 1 ? 1 : 0)} ${t.name.toLowerCase()}${ships[t.id] >= 1.5 ? 's' : ''}`).join(', ')
        || '<span class="muted">none</span>';
}

function fleetOrderText(f) {
    let s = FLEET_ORDER_NAMES[f.order] || f.order;
    if (f.order === 'bombard' && f.region_name) s += ' ' + esc(f.region_name);
    if (f.target_name) s += ` → ${esc(f.target_name)}`;
    return s;
}

function renderNavy() {
    const nv = state.derived.navy;
    if (!nv || !mapView?.m) return '';
    const zones = nv.zones;
    const ctl = (z) => z.control ? (z.control === me() ? '<span class="pos">Polish</span>' : `<span class="neg">${esc(nationName(z.control))}</span>`) : '<span class="muted">open</span>';
    let html = `<h3>⚓ Navy</h3><div class="note">Home port: <b>${esc(nv.home_port || 'none — Poland holds no coast')}</b>${nv.home_zone ? ` (${esc(zones.find((z) => z.id === nv.home_zone)?.name)})` : ''}
        · shipyards ${nv.shipyards} · in port: ${shipSummary(nv.port)}.
        Build destroyers and submarines above (a Shipyard project in a coastal province builds them without the 40% import premium).
        Form a fleet from the ships in port and command it here or on the map: click the fleet, then a sea to sail there or an enemy coast
        to bombard it. A fleet holding a zone keeps it for Polish shipping${state.wars.length ? (nv.sea_lane ? ' — <span class="pos">imports reach Gdynia by sea</span>' : ' — <span class="neg">the sea lane to Gdynia is closed</span>') : ''},
        supplies troops ashore and lets armies in a Polish port <b>land</b> on an enemy coast there.</div>`;
    html += `<table class="grid"><tr><th>Fleet</th><th>Zone</th><th>Orders</th><th class="num">Strength</th><th></th></tr>`;
    for (const f of nv.fleets) {
        html += `<tr class="${selectedFleet === f.id ? 'selected' : ''}"><td><b>${esc(f.name)}</b><div class="note">${shipSummary(f.ships)}</div></td>
            <td>${esc(f.zone_name)}</td><td>${fleetOrderText(f)}${f.report ? `<div class="note">${esc(f.report)}</div>` : ''}</td>
            <td class="num">${num(f.strength)}</td>
            <td><button class="small" data-fleet-map="${f.id}">On map</button>
                <button class="small" data-fleet-edit="${f.id}">${openFleet === f.id ? 'Close' : 'Ships & orders'}</button></td></tr>`;
        if (openFleet === f.id) {
            html += `<tr><td colspan="5">`;
            if (f.at_home) {
                html += `<table class="grid"><tr><th>Ship</th><th class="num">In fleet</th><th class="num">In port</th><th></th></tr>`;
                for (const t of state.derived.unit_types.filter((t) => t.branch === 'navy')) {
                    const inF = f.ships[t.id] || 0, port = nv.port[t.id] || 0;
                    if (inF < 0.05 && port < 0.05) continue;
                    html += `<tr><td>${esc(t.name)}</td><td class="num">${num(inF, 1)}</td><td class="num">${num(port, 1)}</td><td>
                        ${[-1, 1].map((n) => `<button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="${n}" ${(n < 0 ? inF < 0.05 : port < 0.05) ? 'disabled' : ''}>${n > 0 ? '+1' : '−1'}</button>`).join('')}
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="${n999(port)}" ${port < 0.05 ? 'disabled' : ''}>all</button></td></tr>`;
                }
                html += `</table>`;
            } else {
                html += `<div class="note">Ships join or leave the fleet in the home port.</div>`;
            }
            html += `<div class="form-grid" style="margin-top:6px">
                <label>Order<select data-fo-order="${f.id}">${Object.entries(FLEET_ORDER_NAMES).map(([k, v]) =>
                    `<option value="${k}" ${f.order === k ? 'selected' : ''}>${v}</option>`).join('')}</select></label>
                <label>Sail to<select data-fo-zone="${f.id}">${zones.map((z) => `<option value="${z.id}" ${(f.target || f.zone) === z.id ? 'selected' : ''}>${esc(z.name)}</option>`).join('')}</select></label>
                <label>Bombard<select data-fo-region="${f.id}">${f.bombard_options.length ? f.bombard_options.map((r) =>
                    `<option value="${r}" ${f.region === r ? 'selected' : ''}>${esc(regionName(r))}</option>`).join('') : '<option value="0">no enemy coast here</option>'}</select></label>
                <div><button data-fo-apply="${f.id}">Apply</button> <button class="small danger" data-fleet-disband="${f.id}">Disband</button></div>
                <div class="note">${esc(nv.orders[f.order] || '')}</div></div></td></tr>`;
        }
    }
    html += `</table><div class="form-grid" style="margin-top:6px">
        <label>New fleet<input id="fleet-name" placeholder="e.g. Baltic Fleet" maxlength="40"></label>
        <div><button id="fleet-create" ${Object.keys(nv.port).length && nv.home_port ? '' : 'disabled'}>Form fleet from the ships in port</button></div></div>`;
    if (state.wars.length) {
        const contested = zones.filter((z) => z.control || z.enemy > 0.5);
        if (contested.length) {
            html += `<table class="grid" style="margin-top:6px"><tr><th>Sea zone</th><th>Held by</th><th class="num">Enemy warships</th></tr>${contested.map((z) =>
                `<tr><td>${esc(z.name)}</td><td>${ctl(z)}</td><td class="num">${z.enemy > 0.5 ? '~' + num(z.enemy) : '—'}</td></tr>`).join('')}</table>`;
        }
    }
    return html;
}

function bindNavy(tab) {
    tab.querySelectorAll('[data-fleet-edit]').forEach((b) => b.onclick = () => {
        openFleet = openFleet === b.dataset.fleetEdit ? null : b.dataset.fleetEdit; renderMilitary();
    });
    tab.querySelectorAll('[data-fleet-map]').forEach((b) => b.onclick = () => {
        const f = state.derived.navy.fleets.find((x) => x.id === b.dataset.fleetMap);
        showTab('map');
        chooseFleet(f.id);
        mapView.flyTo(f.x, f.y, Math.max(mapView.zoom, 6));
    });
    tab.querySelectorAll('[data-ship]').forEach((b) => b.onclick = () =>
        act('/fleet/assign', { id: b.dataset.ship, unit: b.dataset.unit, count: parseFloat(b.dataset.count) }));
    tab.querySelectorAll('[data-fleet-disband]').forEach((b) => b.onclick = () =>
        confirm('Disband the fleet? Its ships return to port.') && act('/fleet/disband', { id: b.dataset.fleetDisband }));
    tab.querySelectorAll('[data-fo-apply]').forEach((b) => b.onclick = () => {
        const id = b.dataset.foApply;
        act('/fleet/order', { id, order: tab.querySelector(`[data-fo-order="${id}"]`).value,
            zone: tab.querySelector(`[data-fo-zone="${id}"]`).value, region: parseInt(tab.querySelector(`[data-fo-region="${id}"]`).value, 10) || 0 });
    });
    const create = $('fleet-create');
    if (create) create.onclick = () => act('/fleet/create', { name: $('fleet-name').value });
}

// nearestZone: the sea zone of a point on the map.
function nearestZone(lon, lat) {
    let best = null, bd = Infinity;
    for (const z of state.derived.navy.zones) {
        let dl = Math.abs(lon - z.lon) % 360;
        if (dl > 180) dl = 360 - dl;
        const dx = dl * Math.cos((lat + z.lat) / 2 * Math.PI / 180), dy = lat - z.lat;
        if (dx * dx + dy * dy < bd) { best = z; bd = dx * dx + dy * dy; }
    }
    return best;
}

function chooseFleet(id) {
    selectedFleet = id;
    if (id && selectedArmy) { selectedArmy = null; mapView.selectArmy(null); }
    mapView.selectFleet(id);
    renderArmyPanel();
}

function orderFleetOnMap(id, info) {
    const f = state.derived.navy.fleets.find((x) => x.id === id);
    if (!f || !info) return;
    if (info.region) {
        if (f.bombard_options.includes(info.region) || state.wars.some((w) => w.enemy === (state.region_control?.[info.region] || mapView.m.regions[info.region].owner))) {
            act('/fleet/order', { id, order: 'bombard', region: info.region });
        } else toast('A fleet can bombard only an enemy coast. Click a sea to sail there.');
        return;
    }
    const z = nearestZone(info.lon, info.lat);
    if (z) act('/fleet/order', { id, order: 'move', zone: z.id });
}

function renderFleetPanel(panel) {
    const f = state.derived.navy?.fleets.find((x) => x.id === selectedFleet);
    if (!f) { selectedFleet = null; mapView.selectFleet(null); panel.classList.add('hidden'); return; }
    panel.classList.remove('hidden');
    panel.innerHTML = loc(`<button class="small close" id="ap-close">✕</button>
        <h3>⚓ ${esc(f.name)}</h3>
        <div>${esc(f.zone_name)} · strength <b>${num(f.strength)}</b></div>
        <div>${fleetOrderText(f)}</div>
        <div class="note">${shipSummary(f.ships)}</div>
        ${f.report ? `<div class="note">${esc(f.report)}</div>` : ''}
        <div class="budget-buttons" style="margin-top:6px">
          <button class="small" data-fp="hold" title="${esc(state.derived.navy.orders.hold)}">Hold the zone</button>
          <button class="small" data-fp="raid" title="${esc(state.derived.navy.orders.raid)}">Raid shipping</button>
        </div>
        <div class="note">Click a sea to sail there (${state.wars.length ? 'three zones a month' : 'arrives this month'}), an enemy coast to bombard it.
        Right-click to deselect.</div>`);
    $('ap-close').onclick = () => chooseFleet(null);
    panel.querySelectorAll('[data-fp]').forEach((b) => b.onclick = () => act('/fleet/order', { id: f.id, order: b.dataset.fp }));
}
let openArmy = null; // army whose composition editor is open in the War tab

function armyLabel(a) {
    const m = a.name.match(/^(\d+)/);
    if (m) return m[1] + 'A';
    // Initials, leaving out what is in brackets: "Wehrkreis I (East Prussia)" → "WI".
    return a.name.replace(/\(.*?\)/g, ' ').split(/\s+/).filter((w) => /^[\p{L}\d]/u.test(w))
        .map((w) => w[0]).join('').slice(0, 3).toUpperCase();
}

function regionName(r) {
    return mapView?.m?.regions[r]?.name || `#${r}`;
}

function armyOrderText(a) {
    if (a.auto) return `General staff: ${ORDER_NAMES[a.order] || a.order}${a.target_name ? ' → ' + esc(a.target_name) : ''}`;
    return `${ORDER_NAMES[a.order] || a.order}${a.target_name ? ' → ' + esc(a.target_name) : ''}`;
}

function unitSummary(units) {
    const types = state.derived.unit_types;
    const parts = types.filter((t) => (units[t.id] || 0) >= 0.05).map((t) => `${num(units[t.id], units[t.id] < 10 ? 1 : 0)} ${t.name.toLowerCase()}`);
    return parts.join(', ') || '<span class="muted">no formations</span>';
}

function renderArmies() {
    const d = state.derived;
    if (!d.armies) return '';
    const polish = (mapView?.m?.regions || []).map((r, i) => i).filter((i) => i > 0 &&
        (state.region_control?.[i] ? state.region_control[i] === me() : mapView.m.regions[i].owner === me()));
    let html = `<h3>Armies</h3>
        <div class="howto"><b>How to attack</b><ol>
          <li>Poland must be at war with the enemy: <b>Declare war</b> at the bottom of this tab (or wait to be attacked).</li>
          <li>On the <b>Map</b>, click your army's card. Red arrows and <b>⚔ Attack</b> markers show the enemy provinces it can attack
              (those next to it); hover one to compare strengths, click it to attack. Or click an enemy province (red diamond) to see
              which armies can attack it.</li>
          <li>Read the <b>forecast</b> in the army's panel (odds, chance, losses, and why), then press <b>Week ▶</b> to fight one week and see,
              or <b>End month</b> for all four. The army advances if it wins; armies ordered to the same province attack together.</li>
          <li>Further away: move the army first (click a Polish province). From a port, <b>🚢 land</b> on an enemy coast once a fleet holds
              the sea there (Military tab, Navy); <b>🪂 airborne</b> armies drop up to four provinces beyond the front.</li>
        </ol></div>
        <div class="note">Armies left to the <b>general staff</b> (AUTO) are deployed and ordered automatically, attacking when the front's
        directive is Offensive; any order you give takes an army under your command. Formations not in any army form the garrison,
        spread over the country with the borders manned first.</div>
        <div class="note"><b>Holding</b> armies also back up the neighbouring provinces: when one is attacked they join its defence with half
        their strength (each to one battle a week, the most dangerous first), and if one falls they counter-attack at once when the odds are good.
        A central position can cover several provinces; the enemy, meanwhile, strikes worn-out and cut-off armies.</div>
        <div class="note"><b>Organisation</b> falls when an army attacks (more when the attack fails), defends or marches, and recovers
        when it holds in a quiet week (−50% attack at 0%). An army that rested a week before attacking strikes 10% harder. At war, <b>Week ▶</b>
        fights one week at a time so you can change orders between rounds.</div>
        <table class="grid"><tr><th>Army</th><th>Location</th><th>Orders</th><th class="num">Strength</th><th>Organisation</th><th></th></tr>`;
    for (const a of d.armies) {
        html += `<tr class="${selectedArmy === a.id ? 'selected' : ''}"><td><b>${esc(a.name)}</b>${a.supplied === false ? ' <span class="neg">cut off</span>' : ''}</td>
            <td>${esc(a.location_name)}</td><td>${armyOrderText(a)}${a.report ? `<div class="note">${esc(a.report)}</div>` : ''}</td>
            <td class="num">${num(a.strength)}</td>
            <td>${orgBar(a)}</td>
            <td><button class="small" data-army-map="${a.id}">On map</button>
                <button class="small" data-army-edit="${a.id}">${openArmy === a.id ? 'Close' : 'Formations'}</button>
                ${a.auto ? '' : `<button class="small" data-army-auto="${a.id}" title="Hand the army back to the general staff">Auto</button>`}</td></tr>`;
        if (openArmy === a.id) {
            html += `<tr><td colspan="6"><table class="grid"><tr><th>Formation</th><th class="num">In army</th><th class="num">Garrison</th><th></th></tr>`;
            for (const t of d.unit_types.filter((t) => t.branch !== 'navy')) {
                const inArmy = a.units[t.id] || 0, pool = d.garrison[t.id] || 0;
                if (inArmy < 0.05 && pool < 0.05) continue;
                html += `<tr><td>${esc(t.name)}</td><td class="num">${num(inArmy, 1)}</td><td class="num">${num(pool, 1)}</td><td>
                    ${[-5, -1, 1, 5].map((n) => `<button class="small" data-assign="${a.id}" data-unit="${t.id}" data-count="${n}"
                        ${(n < 0 ? inArmy < 0.05 : pool < 0.05) ? 'disabled' : ''}>${n > 0 ? '+' + n : n}</button>`).join('')}
                    <button class="small" data-assign="${a.id}" data-unit="${t.id}" data-count="${n999(pool)}" ${pool < 0.05 ? 'disabled' : ''}>all</button></td></tr>`;
            }
            html += `</table><div class="row" style="margin-top:6px"><div class="note">${unitSummary(a.units)}</div>
                <button class="small danger" data-army-disband="${a.id}">Disband army</button></div></td></tr>`;
        }
    }
    html += `</table><div class="row" style="margin-top:6px"><div>Garrison: ${unitSummary(d.garrison)} · strength ${num(d.garrison_power)}</div></div>
        <div class="form-grid" style="margin-top:6px">
          <label>New army<input id="army-name" placeholder="e.g. Armia Kraków" maxlength="40"></label>
          <label>Formed in<select id="army-loc">${polish.map((r) => `<option value="${r}">${esc(regionName(r))}</option>`).join('')}</select></label>
          <div><button id="army-create" ${d.armies.length >= 12 ? 'disabled' : ''}>Form army</button></div>
        </div>`;
    return html;
}

function orgBar(a) {
    const org = 100 - (a.fatigue || 0);
    const cls = org > 70 ? 'pos' : org > 40 ? '' : 'neg';
    return `<span class="org-bar" title="Organisation ${num(org)}%${a.rested ? ` · rested ${a.rested} week${a.rested > 1 ? 's' : ''}` : ''}"><i style="width:${org}%;background:${
        org > 70 ? '#3c8d40' : org > 40 ? '#d08a1a' : '#c0392b'}"></i></span> <span class="${cls}">${num(org)}%</span>${a.rested >= 1 ? ' <span class="muted" title="Prepared: +10% in an attack">◆</span>' : ''}`;
}

// forecastFor: the staff's estimate of an attack by army a on region r.
// ---------- battles ----------

const BATTLE_RESULT = {
    taken: ['Taken', 'pos', '🚩'], held: ['Attack failed', '', '✋'],
    repulsed: ['Held', 'pos', '🛡'], lost: ['Lost', 'neg', '🏴'],
};

function battleTitle(b) {
    const kind = { attack: 'Our attack on', defence: 'Enemy attack on', landing: 'Landing in', airdrop: 'Airdrop on', counterattack: 'Counter-attack at' }[b.kind] || 'Battle of';
    return `${kind} ${b.name}`;
}

// battleSides: our and the enemy's strength and losses in a battle.
function battleSides(b) {
    const ours = b.ours ? b.attack : b.defence, theirs = b.ours ? b.defence : b.attack;
    return { ours, theirs };
}

function battleCard(b) {
    const [res, cls, icon] = BATTLE_RESULT[b.result] || [b.result, '', '⚔'];
    const { ours, theirs } = battleSides(b);
    const odds = b.attack / Math.max(b.defence, 1);
    return `<div class="battle res-${b.result}">
        <div class="row"><b>${icon} ${esc(battleTitle(b))}</b><span class="${cls}"><b>${res}</b> · week ${b.week}</span></div>
        <div>${b.ours ? 'Attackers' : 'Defenders'}: ${b.armies?.length ? esc(b.armies.join(', ')) : 'the garrison'}${b.ours ? '' : ''}
            · against ${esc(nationName(b.enemy))}</div>
        <div>Ours <b>${num(ours)}</b> vs enemy <b>${num(theirs)}</b> · attacker's odds ${num(odds, 2)}:1
            · breakthrough chance ${Math.round(b.chance * 100)}%</div>
        <div>Losses: ours <span class="neg">${num(b.our_loss, 1)}</span>, enemy <span class="pos">${num(b.enemy_loss, 1)}</span></div>
        <div class="note">${esc(b.note)}</div></div>`;
}

// battleMarkers: one marker per province fought over this month, showing
// its latest battle.
function battleMarkers() {
    const regs = mapView?.m?.regions;
    const list = state.battles || [];
    if (!regs || !list.length) return [];
    const last = Math.max(...list.map((b) => b.week));
    const byRegion = {};
    for (const b of list) (byRegion[b.region] ||= []).push(b);
    return Object.values(byRegion).map((bs) => {
        const b = bs[bs.length - 1];
        return { region: b.region, x: b.x, y: b.y, result: b.result, latest: b.week === last, count: bs.length,
            label: `W${b.week} ${(BATTLE_RESULT[b.result] || [b.result])[0]}`,
            from: (b.from || []).filter((r) => regs[r]).map((r) => ({ x: regs[r].x, y: regs[r].y })) };
    });
}

function renderBattleReport() {
    const list = state.battles || [];
    if (!list.length) return '';
    const weeks = [...new Set(list.map((b) => b.week))].sort((a, b) => b - a);
    let html = `<h3>Battles ${state.week ? `this month (week ${state.week} of 4)` : 'last month'}</h3>
        <div class="note">Every fight of the month on the map, newest first. On the Map, battles are marked with crossed swords
        (green: taken, blue: held, amber: our attack failed, red: lost); click one for the details.</div>`;
    for (const w of weeks) {
        html += `<div class="battle-week"><b>Week ${w}</b>`;
        list.forEach((b, i) => {
            if (b.week !== w) return;
            const [res, cls, icon] = BATTLE_RESULT[b.result] || [b.result, '', '⚔'];
            const { ours, theirs } = battleSides(b);
            html += `<div class="battle-row res-${b.result}"><span>${icon} ${esc(battleTitle(b))}</span>
                <span class="muted">${b.armies?.length ? esc(b.armies.join(', ')) : 'garrison'}</span>
                <span>${num(ours)} vs ${num(theirs)}</span>
                <span>losses ${num(b.our_loss, 1)} / ${num(b.enemy_loss, 1)}</span>
                <span class="${cls}"><b>${res}</b></span>
                <button class="small" data-battle="${i}" title="${esc(b.note)}">Show</button></div>`;
        });
        html += '</div>';
    }
    return html;
}

function battlesHere(r) {
    const list = (state.battles || []).filter((b) => b.region === r);
    if (!list.length) return '';
    return `<div class="battles-here"><b>⚔ Battles here ${state.week ? 'this month' : 'last month'}</b>${list.slice().reverse().map(battleCard).join('')}</div>`;
}

function showBattle(i) {
    const b = (state.battles || [])[i];
    if (!b) return;
    showTab('map');
    mapView.flyTo(b.x, b.y, Math.max(mapView.zoom, 14));
    mapView.selectRegion(b.region);
}

function forecastFor(a, r) {
    return (a.forecasts || []).find((f) => f.target === r);
}

function forecastLine(f) {
    const cls = f.odds >= 1.3 ? 'pos' : f.odds > 1.12 ? '' : 'neg';
    return `odds <b class="${cls}">${num(f.odds, 2)}:1</b> · chance this week <b class="${cls}">${Math.round(f.chance * 100)}%</b> · losses ~${num(f.loss * 100, 1)}%/week`;
}

function forecastBox(a, f) {
    return `<div class="forecast">
        <div class="row"><b>⚔ ${esc(f.name)}</b><button class="small danger" data-ap-attack="${f.target}">${a.order === 'attack' && a.target === f.target ? 'Attacking' : 'Attack'}</button></div>
        <div>ours ${num(f.attack)}${f.with?.length ? ` (with ${esc(f.with.join(', '))})` : ''} vs enemy ~${num(f.defence)} · ${forecastLine(f)}</div>
        <div class="note">${esc(f.advice)} Organisation after a week of attacking: ${num(f.org_after)}%.</div>
        <details><summary class="muted">Why</summary><ul class="note">${f.factors.map((x) => `<li>${esc(x)}</li>`).join('')}
            <li>An attack succeeds when ours is more than 1.1× the defence; at most one or two provinces fall a week unless we are far stronger overall.</li></ul></details>
    </div>`;
}

function n999(x) { return Math.max(0, Math.floor(x * 1000) / 1000); }

function bindArmies(tab) {
    tab.querySelectorAll('[data-army-edit]').forEach((b) => b.onclick = () => {
        openArmy = openArmy === b.dataset.armyEdit ? null : b.dataset.armyEdit; renderWar();
    });
    tab.querySelectorAll('[data-army-map]').forEach((b) => b.onclick = () => {
        const a = state.derived.armies.find((x) => x.id === b.dataset.armyMap);
        showTab('map');
        chooseArmy(a.id);
        mapView.zoom = Math.max(mapView.zoom, 12);
        mapView.cx = a.x; mapView.cy = a.y; mapView.render();
    });
    tab.querySelectorAll('[data-army-auto]').forEach((b) => b.onclick = () => act('/army/order', { id: b.dataset.armyAuto, auto: true }));
    tab.querySelectorAll('[data-army-disband]').forEach((b) => b.onclick = () =>
        confirm('Disband the army? Its formations return to the garrison.') && act('/army/disband', { id: b.dataset.armyDisband }));
    tab.querySelectorAll('[data-assign]').forEach((b) => b.onclick = () =>
        act('/army/assign', { id: b.dataset.assign, unit: b.dataset.unit, count: parseFloat(b.dataset.count) }));
    const create = $('army-create');
    if (create) create.onclick = () => act('/army/create', { name: $('army-name').value, location: parseInt($('army-loc').value, 10) || 0 });
}

// ---------- commanding on the map ----------

function chooseArmy(id) {
    selectedArmy = id;
    mapView.selectArmy(id);
    syncTargets();
    renderArmyPanel();
}

// hoverAction: what a click would do with the selected army or fleet.
function hoverAction(info) {
    const r = info.region;
    if (selectedFleet) {
        if (!r) return '<br><b class="pos">Click: sail here</b>';
        const f = state.derived.navy.fleets.find((x) => x.id === selectedFleet);
        return f?.bombard_options.includes(r) ? '<br><b class="neg">Click: bombard</b>' : '';
    }
    const a = selectedArmy && state.derived.armies?.find((x) => x.id === selectedArmy);
    if (!a || !r) {
        const e = r && enemyEstimate(r);
        return e ? `<br><span class="neg">Enemy ~${num(e.strength)} — click for attack options</span>` : '';
    }
    const e = enemyEstimate(r);
    const est = e ? ` (enemy ~${num(e.strength)} vs ours ${num(a.strength)})` : '';
    if (r === a.location) return '<br><b>Click: hold here</b>';
    if (a.attack_options.includes(r)) {
        const f = forecastFor(a, r);
        return `<br><b class="neg">Click: ⚔ attack${est}</b>${f ? `<br>${forecastLine(f)}<br><i>${esc(f.advice)}</i>` : ''}`;
    }
    if ((a.airdrop_options || []).includes(r)) return `<br><b class="neg">Click: 🪂 airdrop${est}</b>`;
    if ((a.landing_options || []).includes(r)) return `<br><b class="neg">Click: 🚢 land here${est}</b>`;
    if (regionController(r) === me()) return '<br><b>Click: move here</b>';
    return '<br><span class="muted">Out of reach: attack only neighbouring provinces</span>';
}

// syncTargets: what the selected army can attack, land on or drop on.
function syncTargets() {
    const a = selectedArmy && state.derived.armies?.find((x) => x.id === selectedArmy);
    mapView.setTargets(a ? { from: a, attack: a.attack_options || [], land: a.landing_options || [], airdrop: a.airdrop_options || [] } : null);
}

function orderOnMap(id, region) {
    const a = state.derived.armies.find((x) => x.id === id);
    if (!a) return;
    if (region === a.location) act('/army/order', { id, order: 'hold' });
    else if ((a.attack_options || []).includes(region)) act('/army/order', { id, order: 'attack', target: region });
    else if ((a.airdrop_options || []).includes(region)) act('/army/order', { id, order: 'airdrop', target: region });
    else if ((a.landing_options || []).includes(region)) act('/army/order', { id, order: 'land', target: region });
    else act('/army/order', { id, order: 'move', target: region });
}

function renderArmyPanel() {
    const panel = $('army-panel');
    if (state && selectedFleet) { renderFleetPanel(panel); return; }
    const a = state && selectedArmy && state.derived.armies?.find((x) => x.id === selectedArmy);
    if (!a) {
        panel.classList.add('hidden');
        if (selectedArmy && mapView) { selectedArmy = null; mapView.selectArmy(null); }
        return;
    }
    panel.classList.remove('hidden');
    panel.innerHTML = loc(`<button class="small close" id="ap-close">✕</button>
        <h3>${esc(a.name)}</h3>
        <div>${esc(a.location_name)} · strength <b>${num(a.strength)}</b>${a.supplied === false ? ' · <span class="neg">cut off from supply</span>' : ''}</div>
        <div>Organisation ${orgBar(a)}</div>
        <div>${armyOrderText(a)}</div>
        <div class="note">${unitSummary(a.units)}</div>
        ${a.report ? `<div class="note">${esc(a.report)}</div>` : ''}
        ${a.attack_options.length ? `<div class="forecasts">${a.attack_options.map((r) => {
            const f = forecastFor(a, r);
            if (f) return forecastBox(a, f);
            const e = enemyEstimate(r);
            return `<button class="small danger" data-ap-attack="${r}">⚔ ${esc(regionName(r))}${e ? ` (~${num(e.strength)})` : ''}</button>`;
        }).join('')}</div>` : (state.wars.length ? '' : '<div class="note">Poland is at peace: declare war in the War tab before attacking.</div>')}
        <div class="budget-buttons" style="margin-top:6px">
          <button class="small" data-ap="hold" title="${esc(state.derived.army_orders.hold)}">Hold</button>
          <button class="small" data-ap="delay" title="${esc(state.derived.army_orders.delay)}">Fighting retreat</button>
          <button class="small" data-ap="auto" ${a.auto ? 'disabled' : ''}>General staff</button>
        </div>
        <div class="note">Click a Polish province to move there (${state.wars.length ? 'two provinces a week' : 'arrives this month'}),
        ${a.attack_options.length ? 'a neighbouring enemy province to attack it' : 'an enemy province next to the army to attack'}${
        a.landing_options?.length ? ', or <b>an enemy coast to land there</b> (a Polish fleet must hold the sea off it)' : ''}${
        a.airdrop_options?.length ? ', or <b>any enemy province up to four beyond the front for an airdrop</b>' : ''}.
        Right-click to deselect.</div>`);
    $('ap-close').onclick = () => chooseArmy(null);
    panel.querySelectorAll('[data-ap-attack]').forEach((b) => b.onclick = () =>
        act('/army/order', { id: a.id, order: 'attack', target: parseInt(b.dataset.apAttack, 10) }));
    panel.querySelectorAll('[data-ap]').forEach((b) => b.onclick = () => b.dataset.ap === 'auto'
        ? act('/army/order', { id: a.id, auto: true }) : act('/army/order', { id: a.id, order: b.dataset.ap }));
}

function showTab(name) {
    document.querySelector(`.tabs [data-tab="${name}"]`)?.click();
}

function renderWar() {
    const d = state.derived;
    const btn = $('war-tab-btn');
    btn.classList.toggle('at-war', state.wars.length > 0);
    btn.textContent = state.wars.length ? `War (${state.wars.length})` : 'War';
    let html = '';
    if (state.game_over) {
        html += `<div class="card result rejected"><b>The campaign is over.</b> ${esc(state.game_over_reason)}</div>`;
    }
    if (!d.fronts.length) {
        html += `<div class="card"><b>Poland is at peace.</b>
            <div class="note">Army in the field after mobilisation: ${num(d.war_power)} (peacetime strength ${num(state.military.power)}).
            Reservists count for far more once mobilised.</div></div>`;
    } else {
        html += `<div class="card"><div class="row"><div><b>Mobilised army: ${num(d.war_power)}</b></div>
            <div>Occupied: <span class="${d.occupied > 0 ? 'neg' : ''}">${pct(d.occupied)}</span> of the economy</div></div>
            <div class="note ${d.fronts.every((f) => f.distant) ? 'hidden' : ''}">Each month is fought as four weekly rounds, province by province. The enemy concentrates on one or two
            main thrusts (red diamonds with a light outline on the map); it breaks through where its local superiority is greatest,
            and how often depends on its overall superiority. Armies in a fallen province fall back — or are destroyed if surrounded.</div></div>`;
    }
    for (const f of d.fronts) {
        const ratio = f.enemy_front / Math.max(f.pol_front, 1);
        if (f.distant) {
            html += `<div class="card"><div class="row"><div class="title">${esc(f.name)} <span class="muted">since ${esc(f.start)}, month ${f.months || 0}</span></div>
                <div>Pressure <span class="${f.pressure >= 0 ? 'pos' : 'neg'}">${num(f.pressure)}</span></div></div>
                <div>Allies: ${f.allies && f.allies.length ? f.allies.map(nationName).join(', ') : '<span class="muted">none</span>'}</div>
                <div><b>No land front.</b> The war is fought at sea, in the air and with money: destroyers, submarines, bombers,
                fighters and missiles against the part of ${esc(f.enemy_name)}'s forces that can reach Poland.</div>
                ${f.months ? `<div>At sea and in the air: ours <b>${num(f.pol_front)}</b> vs theirs <b>${num(f.enemy_front)}</b>
                 (<span class="${ratio > 1.05 ? 'neg' : 'pos'}">${ratio >= 1.05 ? `enemy ${num(ratio, 1)}× stronger` : ratio <= 0.95 ? `we are ${num(1 / Math.max(ratio, 0.01), 1)}× stronger` : 'even'}</span>)
                 · losses: ours ${num(f.pol_loss)}, theirs ${num(f.enemy_loss)}</div>` : '<div class="muted">The fighting begins with the next month.</div>'}
                <div class="note">Each month the weaker side loses ships and aircraft, both raid each other's trade, and the war costs stability.
                Pressure above 30 makes the enemy pay reparations; below −30 it dictates an indemnity; in between both tire of it.</div>
                <div class="budget-buttons">${['white', 'indemnity', 'reparations'].map((k) =>
                    `<button class="small" data-peace="${f.enemy}" data-terms="${k}" title="${esc(PEACE_TERMS[k][1])}">Offer: ${PEACE_TERMS[k][0]}</button>`).join('')}</div></div>`;
            continue;
        }
        html += `<div class="card"><div class="row"><div class="title">${esc(f.name)} <span class="muted">since ${esc(f.start)}, week ${f.weeks}</span></div>
            <div>War score <span class="${f.score >= 0 ? 'pos' : 'neg'}">${num(f.score)}</span></div></div>
            <div>Allies: ${f.allies && f.allies.length ? f.allies.map(nationName).join(', ') : '<span class="muted">none</span>'}
             · ${esc(f.enemy_name)} commits ${pct(f.commitment, 0)} of its army here</div>
            ${f.weeks === 0 && !f.pol_front ? '<div class="muted">The fighting begins with the next month.</div>' : `<div>Our forces <b>${num(f.pol_front)}</b> vs enemy <b>${num(f.enemy_front)}</b>
             (<span class="${ratio > 1.05 ? 'neg' : 'pos'}">${ratio >= 1.05 ? `enemy ${num(ratio, 1)}× stronger` : ratio <= 0.95 ? `we are ${num(1 / Math.max(ratio, 0.01), 1)}× stronger` : 'even'}</span>)
             · losses: ours ${num(f.pol_loss)}, theirs ${num(f.enemy_loss)}</div>`}
            ${f.air_report ? `<div>In the air ${skyBar(f.sky || 0)} ${esc(f.air_report)}</div>` : ''}
            ${f.occupied.length ? `<div class="neg">Occupied by the enemy: ${f.occupied.map(esc).join(', ')}</div>` : ''}
            ${f.taken.length ? `<div class="pos">Taken by Poland: ${f.taken.map(esc).join(', ')}</div>` : ''}
            ${f.enemy_forces && f.enemy_forces.length ? `<div class="note">Intelligence (±20%): ${f.enemy_forces.slice().sort((a, b) => b.strength - a.strength)
                .map((e) => `${e.thrust ? '<b class="neg">' : ''}${esc(e.name)} ${num(e.strength)}${e.thrust ? ' — main thrust</b>' : ''}`).join(' · ')}</div>` : ''}
            <div class="form-grid" style="margin-top:6px">
              <label>General staff directive<select data-posture="${f.enemy}">${Object.keys(d.postures).map((k) =>
                  `<option value="${k}" ${f.posture === k ? 'selected' : ''}>${POSTURE_NAMES[k]}</option>`).join('')}</select></label>
              <div><button data-front="${f.enemy}">Apply</button></div>
              <div class="note">${esc(d.postures[f.posture])} Applies to armies left to the general staff on this front.</div>
            </div>
            ${state.tech.researched.nuclear_weapon && f.nuke_targets?.length ? `<div class="form-grid nuke" style="margin-top:6px">
              <label>☢ Atomic strike (${state.military.nukes || 0} ready)<select data-nuke-target="${f.enemy}">${f.nuke_targets.map((t) =>
                  `<option value="${t.region}">${t.kind === 'capital' ? 'Capital: ' + esc(t.name) : 'Army in ' + esc(t.name) + ' (' + num(t.strength) + ')'}</option>`).join('')}</select></label>
              <div><button class="danger" data-nuke="${f.enemy}" ${state.military.nukes > 0 && (state.military.units.bomber || 0) >= 1 ? '' : 'disabled'}>Drop the bomb</button></div>
              <div class="note">Two bombs, or one on the capital, force a surrender. Every nation will turn against Poland; a nuclear enemy strikes back.</div>
            </div>` : ''}
            <div class="budget-buttons">${Object.entries(PEACE_TERMS).map(([k, [label, desc]]) =>
                `<button class="small" data-peace="${f.enemy}" data-terms="${k}" title="${esc(desc)}">Offer: ${label}</button>`).join('')}</div></div>`;
    }
    html += renderBattleReport();
    html += renderArmies();
    // Declaring war.
    const targets = state.nation_order.filter((id) => id !== me() && !(state.control || {})[id] &&
        !d.fronts.some((f) => f.enemy === id) && (state.free || ['GER', 'SOV', 'LTU', 'CZE', 'ROU', 'LVA', 'HUN'].includes(id)));
    // Free history: the wars between the powers can be joined.
    if (state.free && (state.ai_wars || []).length) {
        html += `<h3>Wars between the powers</h3>`;
        for (const w of state.ai_wars) {
            const side = (ids) => ids.map(nationName).join(', ');
            html += `<div class="card"><b>${esc(w.name)}</b> <span class="muted">since ${esc(w.start)}</span>
                <div>${esc(side(w.side_a))} <span class="muted">against</span> ${esc(side(w.side_b))}</div>
                <div class="budget-buttons"><button class="small danger" data-join="${w.id}" data-side="a">Join ${esc(nationName(w.side_a[0]))}'s side</button>
                <button class="small danger" data-join="${w.id}" data-side="b">Join ${esc(nationName(w.side_b[0]))}'s side</button></div></div>`;
        }
    }
    html += `<h3>Declare war</h3><div class="budget-buttons">${targets.map((id) =>
        `<button class="small danger" data-declare="${id}">${esc(nationName(id))}</button>`).join('')}</div>
        <div class="note">Starting a war breaks any pact (everyone trusts Poland less), costs stability and is not covered by guarantees.
        Allies decide for themselves whether to join.${state.free ? ' Free history: any nation can be attacked; with no land front the war is fought at sea, in the air and with money.' : ''}</div>`;

    const tab = $('tab-war');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    tab.querySelectorAll('[data-front]').forEach((b) => b.onclick = () => {
        const id = b.dataset.front;
        act('/war/front', { enemy: id, posture: tab.querySelector(`[data-posture="${id}"]`).value });
    });
    bindArmies(tab);
    tab.querySelectorAll('[data-battle]').forEach((b) => b.onclick = () => showBattle(+b.dataset.battle));
    tab.querySelectorAll('[data-peace]').forEach((b) => b.onclick = async () => {
        const data = await act('/war/peace', { enemy: b.dataset.peace, terms: b.dataset.terms });
        if (data) { setState(data.state); toast(`${data.result.accepted ? 'ACCEPTED' : 'REJECTED'}: ${data.result.message}`); }
    });
    tab.querySelectorAll('[data-nuke]').forEach((b) => b.onclick = () => {
        const id = b.dataset.nuke;
        const sel = tab.querySelector(`[data-nuke-target="${id}"]`);
        if (confirm(`Drop an atomic bomb on ${sel.selectedOptions[0].textContent}? This cannot be undone.`)) {
            act('/war/nuke', { enemy: id, region: parseInt(sel.value, 10) });
        }
    });
    tab.querySelectorAll('[data-join]').forEach((b) => b.onclick = () =>
        confirm(loc(`${b.textContent} — Poland declares war on everyone on the other side?`)) &&
        act('/war/join', { war: b.dataset.join, side_a: b.dataset.side === 'a' }));
    tab.querySelectorAll('[data-declare]').forEach((b) => b.onclick = () =>
        confirm(`Declare war on ${b.textContent}?`) && act('/war/declare', { partner: b.dataset.declare }));
    syncWarMap();
}

// armyMix: the army's troops by kind, as shares of its combat power, largest
// first; the map draws the first as the counter's picture.
const armyKinds = { infantry: 'infantry', cavalry: 'cavalry', armour: 'armour', mbt: 'armour', motorised: 'motorised',
    artillery: 'artillery', aa: 'artillery', missile: 'artillery', fighter: 'air', bomber: 'air', jet_fighter: 'air', helicopter: 'air',
    paratroopers: 'airborne' };
function armyMix(units) {
    const types = state.derived.unit_types || [];
    const by = {};
    let total = 0;
    for (const [id, n] of Object.entries(units || {})) {
        const k = armyKinds[id];
        const p = n * (types.find((t) => t.id === id)?.power || 1);
        if (!k || p <= 0) continue;
        by[k] = (by[k] || 0) + p;
        total += p;
    }
    return Object.entries(by).map(([kind, p]) => ({ kind, share: p / total })).sort((a, b) => b.share - a.share);
}

// Occupation on the map and front markers.
function syncWarMap() {
    if (!mapView || !mapView.m) return;
    const rc = state.region_control || {};
    const key = JSON.stringify(rc);
    if (key !== syncWarMap.key) { syncWarMap.key = key; mapView.setRegionOwners(rc); }
    const regs = mapView.m.regions;
    const armies = state.derived.armies || [];
    // Counters glide from where they stood to where the week left them.
    const prevPos = {};
    for (const a of armies) {
        const old = syncWarMap.pos?.[a.id];
        if (old && old.location !== a.location && old.turn >= state.turn - 1) prevPos[a.id] = { x: old.x, y: old.y };
    }
    syncWarMap.pos = Object.fromEntries(armies.map((a) => [a.id, { location: a.location, x: a.x, y: a.y, turn: state.turn }]));
    mapView.armies = armies.map((a) => ({ id: a.id, label: armyLabel(a), x: a.x, y: a.y, location: a.location,
        strength: a.strength, order: a.order, auto: a.auto, supplied: a.supplied, mix: armyMix(a.units), org: 100 - (a.fatigue || 0) }));
    mapView.trails = armies.filter((a) => a.from && a.from !== a.location && regs[a.from])
        .map((a) => ({ x1: regs[a.from].x, y1: regs[a.from].y, x2: a.x, y2: a.y, kind: a.moved || 'march' }));
    mapView.battles = battleMarkers();
    if (Object.keys(prevPos).length) mapView.animateArmies(prevPos);
    if (selectedArmy) syncTargets();
    const nv = state.derived.navy;
    mapView.fleets = (nv?.fleets || []).map((f) => ({ id: f.id, label: f.name, x: f.x, y: f.y, strength: f.strength, order: f.order, ships: f.ships }));
    mapView.seaZones = nv?.zones || [];
    mapView.enemyFleets = state.wars.length ? (nv?.zones || []).filter((z) => z.enemy > 0.5).map((z) => ({ x: z.x, y: z.y, strength: z.enemy, control: z.control })) : [];
    mapView.enemyForces = [];
    const arrows = [];
    for (const f of state.derived.fronts) {
        for (const e of f.enemy_forces || []) {
            mapView.enemyForces.push({ x: e.x, y: e.y, strength: e.strength, thrust: e.thrust, nation: f.enemy,
                label: e.strength >= 1000 ? (e.strength / 1000).toFixed(1) + 'k' : Math.round(e.strength) });
        }
        for (const [from, to] of f.attacks || []) {
            arrows.push({ x1: regs[from].x, y1: regs[from].y, x2: regs[to].x, y2: regs[to].y, color: 'rgba(190,30,30,0.75)', width: 4 });
        }
    }
    for (const a of armies) {
        if ((a.order === 'move' || a.order === 'attack') && a.target) {
            arrows.push({ x1: a.x, y1: a.y, x2: regs[a.target].x, y2: regs[a.target].y,
                color: a.order === 'attack' ? 'rgba(255,140,0,0.95)' : 'rgba(40,90,170,0.95)', dash: a.order === 'move' ? [8, 5] : null });
        }
    }
    // Wars between other powers: their attacks this month.
    for (const w of state.derived.world_wars || []) {
        for (const [from, to] of w.attacks || []) {
            if (!regs[from] || !regs[to]) continue;
            const aSide = w.side_a.includes(regionController(from)) || w.side_a.includes(regs[from].owner);
            arrows.push({ x1: regs[from].x, y1: regs[from].y, x2: regs[to].x, y2: regs[to].y,
                color: aSide ? 'rgba(235,140,40,0.8)' : 'rgba(80,150,235,0.8)', width: 3 });
        }
    }
    mapView.arrows = arrows;
    // Places hit by an atomic bomb.
    mapView.markers = Object.keys(state.nuked || {}).map((r) => regs[r] && { x: regs[r].x, y: regs[r].y, r: 11, label: '☢', color: '#e0b030' }).filter(Boolean);
    mapView.render();
    renderArmyPanel();
}

function renderResearch() {
    const techs = state.derived.techs;
    const current = techs.find((t) => t.id === state.tech.current);
    let html = `<div class="card"><div class="row"><div><b>Current research:</b> ${current ? esc(current.name) : '<span class="neg">none — choose a technology</span>'}</div>
        <div>${num(state.tech.last_points)} RP/month${state.tech.pool > 0 ? ` · ${num(state.tech.pool)} RP banked` : ''}</div></div>`;
    if (current) {
        const months = state.tech.last_points > 0 ? Math.ceil((current.cost - current.progress) / state.tech.last_points) : '∞';
        html += `<div class="progress"><div style="width:${(current.progress / current.cost) * 100}%"></div></div>
            <div class="note">${num(current.progress)} / ${num(current.cost)} RP · about ${months} months</div>`;
    }
    html += '<div class="note">Research points come from the science budget, multiplied by human capital (education).</div></div><div class="branches">';
    for (const br of BRANCHES) {
        html += `<div class="branch"><h4>${br}</h4>`;
        for (const t of techs.filter((x) => x.branch === br)) {
            const cls = t.researched ? 'researched' : t.id === state.tech.current ? 'current' : t.available ? 'available' : 'locked';
            const progress = t.progress > 0 && !t.researched ?
                `<div class="progress"><div style="width:${(t.progress / t.cost) * 100}%"></div></div>` : '';
            html += `<div class="card tech ${cls}" data-tech="${t.id}" title="${esc(t.description)}">
                <div class="title">${esc(t.name)}</div>
                <div class="cost">${t.researched ? '✓ researched' : `${num(t.cost)} RP`}</div>
                ${!t.researched && !t.available ? `<div class="note">${esc(t.reason)}</div>` : ''}
                ${t.unlocks ? `<div class="note">Unlocks: ${esc(t.unlocks)}</div>` : ''}${progress}</div>`;
        }
        html += '</div>';
    }
    $('tab-research').innerHTML = html + '</div>';
    $('tab-research').querySelectorAll('.tech.available').forEach((el) => el.onclick = () => act('/research', { id: el.dataset.tech }));
}

const TREATY_NAMES = { alliance: 'Alliance', nonaggression: 'Non-aggression pact', guarantee: 'Guarantee' };

// Map colours for the diplomatic view: owner id -> colour.
function diplomaticColours() {
    const h = { POL: '#dc143c' };
    const threat = Object.fromEntries(state.derived.threats.map((t) => [t.nation, t]));
    for (const id of state.nation_order) {
        if (id === me()) continue;
        const tr = state.treaties.filter((t) => (t.a === me() && t.b === id) || (t.b === me() && t.a === id));
        const t = threat[id];
        let col = '#8a8174';
        if (tr.some((x) => x.type === 'alliance')) col = '#3f9a4a';
        else if (tr.some((x) => x.type === 'guarantee')) col = '#7cc36a';
        else if (t && t.tension >= 30) col = '#8f1010';
        else if (t && t.hostility >= 40) col = '#c25a3a';
        else if (tr.some((x) => x.type === 'nonaggression')) col = '#c9b45a';
        else if (state.nations[id].relations >= 30) col = '#a8c48a';
        h[id] = col;
    }
    for (const [victim, by] of Object.entries(state.control || {})) h[victim] = h[by] || '#8a8174';
    return h;
}

function syncMap() {
    if (!mapView) return;
    const ctl = JSON.stringify(state.control || {});
    if (ctl !== syncMap.ctl) { syncMap.ctl = ctl; mapView.setControl(state.control || {}); }
    const hl = mapView.mode === 'diplomatic' ? diplomaticColours() : {};
    const key = JSON.stringify(hl);
    if (key !== syncMap.hl) { syncMap.hl = key; mapView.setHighlight(hl); }
}

function renderWorld() {
    const d = state.derived;
    const treatiesWith = (id) => state.treaties.filter((t) => t.has_pol !== false && ((t.a === me() && t.b === id) || (t.b === me() && t.a === id)));
    let html = `<div class="card"><div class="row"><div><b>Alignment: ${esc(d.alignment)}</b></div>
        <div class="muted">Intermarium candidates: ${d.intermarium.map(nationName).join(', ')}</div></div></div>`;

    html += `<h3>Threats</h3><table class="grid"><tr><th>Power</th><th class="num">Hostility</th><th class="num">Its force</th>
        <th class="num">Our deterrence</th><th class="num">Ratio</th><th>War preparations</th><th>Assessment</th></tr>
        ${d.threats.map((t) => `<tr><td><b>${esc(nationName(t.nation))}</b></td><td class="num">${num(t.hostility)}</td>
            <td class="num">${num(t.force)}</td><td class="num">${num(t.deterrence)}</td>
            <td class="num ${t.ratio > 1.5 ? 'neg' : 'pos'}">${num(t.ratio, 1)}×</td>
            <td><div class="progress" style="width:120px"><div style="width:${t.tension}%;background:${t.tension >= 70 ? 'var(--red)' : 'var(--accent)'}"></div></div></td>
            <td class="${t.tension >= 30 ? 'neg' : ''}">${esc(t.assessment)}</td></tr>`).join('')}</table>
        <div class="note">Deterrence = our military strength plus allies' strength weighted by how reliable they are (France 30%, Britain 20%, neighbours 70–90%).
        A power with territorial claims prepares for war when it is hostile and much stronger than our deterrence.</div>`;

    if (d.world_wars.length) {
        html += `<h3>Wars in the world</h3>${d.world_wars.map((w) => {
            const pos = (w.progress + 100) / 2;
            return `<div class="card"><div class="row"><b>${esc(w.name)}</b><span class="muted">since ${esc(w.start)}</span></div>
                <div class="row"><span>${w.side_a.map(nationName).join(', ')} <span class="muted">(${num(w.strength_a)})</span></span>
                <span>${w.side_b.map(nationName).join(', ')} <span class="muted">(${num(w.strength_b)})</span></span></div>
                <div class="progress"><div style="width:${pos}%;background:var(--red)"></div></div>
                ${w.taken?.length ? `<div class="note">Last month: ${w.taken.slice(0, 6).map(esc).join('; ')}${w.taken.length > 6 ? ` and ${w.taken.length - 6} more` : ''}.</div>` : ''}
                ${w.front?.length ? `<button class="small" data-war-map="${w.id}">Show the front on the map</button>` : '<div class="note">No land front: fought at sea and in the air.</div>'}</div>`;
        }).join('')}`;
    }
    html += `<h3>Nations</h3><table class="grid"><tr><th>Nation</th><th class="num">GDP</th><th class="num">Growth</th>
        <th class="num">Military</th><th class="num">Relations</th><th>Treaties with Poland</th><th>Diplomacy</th></tr>`;
    for (const id of state.nation_order) {
        if (id === me()) continue;
        const n = state.nations[id];
        const gone = state.control && state.control[id];
        const rel = `<span class="${n.relations >= 0 ? 'pos' : 'neg'}">${num(n.relations)}</span>`;
        const tr = treatiesWith(id).map((t) => `<span class="tag cond" title="${esc(t.name)} (since ${esc(t.since)})${t.against ? ' — only against ' + esc(nationName(t.against)) : ''}">${TREATY_NAMES[t.type]}${t.against ? '*' : ''}</span>
            <button class="small danger" data-cancel-treaty="${t.id}" title="Denounce">✕</button>`).join(' ');
        const w = d.willingness[id];
        const btn = (typ, label) => {
            if (treatiesWith(id).some((t) => t.type === typ && !t.against)) return '';
            const x = w[typ];
            if (x.reason && x.score <= -100) return `<button class="small" disabled title="${esc(x.reason)}">${label}</button>`;
            const cls = x.score >= x.need ? 'ok' : '';
            return `<button class="small ${cls}" data-treaty="${typ}" data-partner="${id}" title="Willingness ${num(x.score)} / needs ${num(x.need)}">${label}</button>`;
        };
        html += `<tr><td><b>${esc(n.name)}</b>${gone ? ` <span class="tag">annexed by ${esc(nationName(gone))}</span>` : ''}<div class="muted" style="font-size:12px">${esc(n.agenda)}</div></td>
            <td class="num">${num(n.gdp)}</td><td class="num">${signed(n.gdp_growth)}</td><td class="num">${num(n.military_stock)}</td>
            <td class="num">${rel}</td><td>${tr || '<span class="muted">—</span>'}</td>
            <td>${gone ? '' : `<button class="small" data-mission="${id}" title="10 mln zł: relations +5">Mission</button>
                ${btn('nonaggression', 'Pact')} ${btn('alliance', 'Alliance')} ${(w.guarantee.score > -100) ? btn('guarantee', 'Guarantee') : ''}
                ${id === 'LTU' && !state.flags.wilno_compromise ? '<button class="small" data-wilno="1" title="Autonomy for Wilno: Lithuania +50, stability −6">Wilno compromise</button>' : ''}`}</td></tr>`;
    }
    html += '</table><div class="note">Green buttons: the partner is likely to accept. * = alliance limited to one aggressor.</div>';

    const foreign = state.treaties.filter((t) => t.a !== me() && t.b !== me() && !t.secret);
    html += `<h3>Treaties between other powers</h3>${foreign.map((t) => `<div>${esc(t.name)} <span class="muted">(${esc(nationName(t.a))} – ${esc(nationName(t.b))}, ${esc(t.since)})</span></div>`).join('') || '<span class="muted">—</span>'}`;
    const flags = Object.entries(state.flags).filter(([, v]) => v).map(([k]) => `<span class="tag">${esc(k.replace(/_/g, ' '))}</span>`).join(' ');
    html += `<h3>State of the world</h3><div>${flags || '<span class="muted">—</span>'}</div>`;

    const tab = $('tab-world');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    tab.querySelectorAll('[data-war-map]').forEach((b) => b.onclick = () => {
        const w = state.derived.world_wars.find((x) => x.id === b.dataset.warMap);
        // Frame the main front: its densest part (Europe before the
        // colonies), with this month's fighting there.
        const regs = mapView.m.regions;
        const ids = [...(w?.front || []), ...(w?.attacks || []).flat()].filter((r) => regs[r]);
        if (!ids.length) return;
        const dist = (a, b) => Math.hypot(regs[a].x - regs[b].x, regs[a].y - regs[b].y);
        const dense = (r) => ids.filter((o) => dist(r, o) < 30).length;
        const core = ids.reduce((m, r) => dense(r) > dense(m) ? r : m, ids[0]);
        const near = (r) => dist(r, core) < 45;
        const pts = ids.filter(near).map(regionXY);
        const xs = pts.map((p) => p.x), ys = pts.map((p) => p.y);
        const x0 = Math.min(...xs), x1 = Math.max(...xs), y0 = Math.min(...ys), y1 = Math.max(...ys);
        showTab('map');
        const W = mapView.canvas.width / mapView.dpr, H = mapView.canvas.height / mapView.dpr;
        const zoom = Math.max(1.5, Math.min(16, W / (x1 - x0 + 30), H / (y1 - y0 + 30)));
        mapView.flyTo((x0 + x1) / 2, (y0 + y1) / 2, zoom);
    });
    tab.querySelectorAll('[data-mission]').forEach((b) => b.onclick = () => act('/diplomacy/action', { action: 'mission', partner: b.dataset.mission }));
    tab.querySelectorAll('[data-wilno]').forEach((b) => b.onclick = () => confirm('Offer Lithuania autonomy for the Wilno region?') && act('/diplomacy/action', { action: 'wilno_compromise' }));
    tab.querySelectorAll('[data-cancel-treaty]').forEach((b) => b.onclick = () => confirm('Denounce this treaty? The partner will be furious and others will trust Poland less.') &&
        act('/diplomacy/cancel', { id: b.dataset.cancelTreaty }));
    tab.querySelectorAll('[data-treaty]').forEach((b) => b.onclick = async () => {
        const data = await act('/diplomacy/propose', { partner: b.dataset.partner, type: b.dataset.treaty });
        if (data) { setState(data.state); toast(`${data.result.accepted ? 'ACCEPTED' : 'REJECTED'}: ${data.result.message}`); }
    });
    syncMap();
}

function renderLog() {
    $('log').innerHTML = [...state.log].reverse().slice(0, 250).map((e) =>
        `<div class="log-entry ${e.category}"><span class="d">${esc(e.date)}</span>${esc(e.text)}</div>`).join('');
}

function renderEvent() {
    const ev = state.pending_events[0];
    if (!ev && state.game_over) {
        if (renderEvent.dismissed) { $('modal').classList.add('hidden'); return; }
        $('modal').classList.remove('hidden');
        $('modal-date').textContent = `${state.date.year}`;
        $('modal-title').textContent = 'Finis Poloniae';
        $('modal-text').textContent = state.game_over_reason;
        $('modal-choices').innerHTML = '<button class="choice" data-go="report">Read the final report</button><button class="choice" data-go="close">Look at the final state</button><button class="choice" data-go="load">Load a saved game</button><button class="choice" data-go="new">New campaign</button>';
        $('modal-choices').querySelector('[data-go=report]').onclick = () => { renderEvent.dismissed = true; $('modal').classList.add('hidden'); showReport(); };
        $('modal-choices').querySelector('[data-go=close]').onclick = () => { renderEvent.dismissed = true; $('modal').classList.add('hidden'); };
        $('modal-choices').querySelector('[data-go=load]').onclick = () => { renderEvent.dismissed = true; $('btn-load').click(); };
        $('modal-choices').querySelector('[data-go=new]').onclick = () => { renderEvent.dismissed = false; $('btn-new').click(); };
        return;
    }
    if (!ev) { $('modal').classList.add('hidden'); return; }
    $('modal').classList.remove('hidden');
    $('modal-date').textContent = ev.date;
    $('modal-title').textContent = ev.title;
    $('modal-text').textContent = ev.text;
    $('modal-choices').innerHTML = ev.choices.map((c, i) =>
        `<button class="choice" data-choice="${i}">${esc(c.label)}${c.effect ? `<small>${esc(c.effect)}</small>` : ''}</button>`).join('');
    $('modal-choices').querySelectorAll('[data-choice]').forEach((b) =>
        b.onclick = () => act('/event', { id: ev.id, choice: parseInt(b.dataset.choice, 10) }));
}

// ---------- report, goals, tutorial ----------

async function showReport() {
    let r;
    try { r = await api('/report'); } catch (e) { toast(e.message); return; }
    const STATUS = { open: '…', achieved: '✓', failed: '✗' };
    const bench = r.benchmarks.map((b) => `<tr><td>${esc(b.label)}</td><td class="num">${num(b.player)}</td>
        <td class="num">${num(b.historical)}</td><td class="num">${signed(b.player / b.historical - 1, 0)}</td></tr>`).join('');
    $('report-body').innerHTML = loc(`<h2>Poland ${esc(r.start)} – ${esc(r.date)}</h2>
        <div class="row"><div class="verdict">${esc(r.verdict)}</div><div class="score" title="Score">${num(r.score)}</div></div>
        <div class="two-col"><div><table class="kv">
            <tr><td>Years of independence</td><td>${num(r.years, 1)}</td></tr>
            <tr><td>GDP</td><td>${num(r.gdp)} mln zł</td></tr>
            <tr><td>GDP per capita</td><td>${num(r.gdp_per_cap)} zł</td></tr>
            <tr><td>Peak GDP</td><td>${num(r.peak_gdp)}</td></tr>
            <tr><td>Population</td><td>${num(r.population, 1)} mln</td></tr>
            <tr><td>Army (mobilised)</td><td>${num(r.military)}</td></tr>
            <tr><td>Regime · alignment</td><td>${esc(r.regime)} · ${esc(r.alignment)}</td></tr>
            <tr><td>Territory held (1921 provinces)</td><td>${pct(r.territory, 0)}</td></tr>
            <tr><td>Wars fought</td><td>${r.wars}</td></tr>
            <tr><td>Technologies</td><td>${r.techs}</td></tr></table>
            ${r.gains.length ? `<div class="pos" style="margin-top:6px">Gained: ${r.gains.map(esc).join(', ')}</div>` : ''}
            ${r.losses.length ? `<div class="neg">Lost: ${r.losses.map(esc).join(', ')}</div>` : ''}
            ${r.notable_choices.length ? `<div class="note">Key choices: ${r.notable_choices.map(esc).join(' · ')}</div>` : ''}
            ${bench ? `<h3>Against history</h3><table class="grid"><tr><th></th><th class="num">You</th><th class="num">History</th><th></th></tr>${bench}</table>` : ''}
        </div><div><h3>Goals (${r.goals_achieved}/${r.goals.length})</h3>
            ${r.goals.map((g) => `<div class="goal ${g.status}"><div><b>${esc(g.name)}</b><div class="muted">${esc(g.description)}</div></div>
                <div class="st">${STATUS[g.status]} ${g.date ? esc(g.date) : ''}</div></div>`).join('')}
        </div></div>`);
    $('report').classList.remove('hidden');
}

const TUTORIAL = [
    [null, 'Welcome to Poland, January 1921. The war with Soviet Russia is over, the mark is collapsing and the country is stitched together from three empires. Each turn is one month. Your aim is up to you: survive 1939, build a modern economy, a bomb, or a different alliance.'],
    ['#left', 'The economy and the budget. Set taxes, how much to spend compared with revenue, and how to split spending. Deficits are paid by printing money, which means inflation. A currency reform needs reserves and low inflation.'],
    ['.tabs [data-tab=agreements]', 'Agreements. Negotiate loans, trade treaties, concessions and arms deals. Partners make counter-offers and attach conditions; missing three payments in a row means default.'],
    ['.tabs [data-tab=map]', 'The world map. Click a voivodeship to invest in railways, industry, schools, ports or fortifications. The Diplomatic mode colours allies and enemies.'],
    ['.tabs [data-tab=politics]', 'Politics. After each election you choose a coalition, and its parties have demands. Policies on land reform, minorities, labour and the press move party support and the loyalty of the provinces. The army can make a coup.'],
    ['.tabs [data-tab=military]', 'Military. Build divisions, train reserves (they count much more once mobilised), choose a doctrine and buy arms or licences abroad.'],
    ['.tabs [data-tab=world]', 'Diplomacy. Watch the threats: a hostile power that is much stronger than your deterrence (your army plus reliable allies) prepares for war, and then sends an ultimatum. Sign pacts and alliances, or build Intermarium.'],
    ['.tabs [data-tab=war]', 'War. Wars are fought in weekly rounds. Set each front\'s posture and share of the army, and offer peace when the war score allows.'],
    ['#btn-report', 'The report shows your goals, how your Poland compares with history, and your score. Good luck. The game lasts as long as Poland survives.'],
    ['#btn-end-turn', 'When you are ready, end the month.'],
];

function startTutorial(force) {
    if (!force && localStorage.getItem('pl1921-tutorial') === 'done') return;
    if (me() !== 'POL') return; // the tutorial tells Poland's story
    let i = 0;
    const box = $('tutorial');
    const show = () => {
        document.querySelectorAll('.tutorial-target').forEach((el) => el.classList.remove('tutorial-target'));
        if (i >= TUTORIAL.length) { box.classList.add('hidden'); localStorage.setItem('pl1921-tutorial', 'done'); return; }
        const [sel, text] = TUTORIAL[i];
        $('tutorial-step').textContent = `How to play · ${i + 1} / ${TUTORIAL.length}`;
        $('tutorial-text').textContent = text;
        box.classList.remove('hidden');
        const el = sel && document.querySelector(sel);
        if (el) {
            el.classList.add('tutorial-target');
            const r = el.getBoundingClientRect();
            const left = Math.min(window.innerWidth - 360, Math.max(10, r.left));
            const top = r.bottom + 12 + 160 < window.innerHeight ? r.bottom + 12 : Math.max(10, r.top - 180);
            box.style.left = `${left}px`; box.style.top = `${top}px`;
        } else {
            box.style.left = `${window.innerWidth / 2 - 170}px`; box.style.top = '30%';
        }
        $('tutorial-next').textContent = i === TUTORIAL.length - 1 ? 'Start ▶' : 'Next ▶';
    };
    $('tutorial-next').onclick = () => { i++; show(); };
    $('tutorial-skip').onclick = () => { i = TUTORIAL.length; show(); };
    show();
}

// ---------- walkthrough ----------

const walk = { plan: null, title: '', steps: null, turns: 0, i: 0, timer: null, busy: false, arrowTimer: null };

// startWalkthrough opens a recorded campaign: the chooser, or a plan at
// step n (from a ?walk=n&plan=id link).
async function startWalkthrough(n, plan) {
    if (!n && !confirm('The walkthrough replaces the current game with the recorded one. Save first if you want to keep it. Continue?')) return;
    $('walk').classList.remove('hidden');
    $('tutorial').classList.add('hidden'); // the walkthrough is a tutorial of its own
    if (plan) openWalkPlan(plan, n || 1);
    else chooseWalkthrough();
}

// chooseWalkthrough lists the recorded campaigns.
async function chooseWalkthrough() {
    stopWalkAuto();
    walk.i = -1;
    $('walk-arrow').classList.add('hidden');
    $('walk-step').textContent = 'Walkthrough';
    $('walk-title').textContent = 'Choose a walkthrough';
    $('walk-text').innerHTML = '<p>Loading…</p>';
    document.querySelectorAll('.walk-buttons button').forEach((b) => { b.disabled = true; });
    try {
        const r = await api('/walkthrough');
        $('walk-text').innerHTML = r.plans.map((p) => `<div class="card walk-plan-card"><b>${esc(p.title)}</b>
            <p>${esc(p.summary)}</p><button class="small ok" data-walk-plan="${p.id}">Watch ▶</button></div>`).join('');
        $('walk-text').querySelectorAll('[data-walk-plan]').forEach((b) => b.onclick = () => openWalkPlan(b.dataset.walkPlan, 1));
    } catch (e) { toast(e.message); closeWalkthrough(); }
}

async function openWalkPlan(plan, n) {
    if (walk.plan !== plan) { walk.plan = plan; walk.steps = null; }
    if (!walk.steps) {
        $('walk-step').textContent = 'Walkthrough';
        $('walk-title').textContent = 'Recording the campaign…';
        $('walk-text').innerHTML = '<p>The game is being played from 1921, click by click. This takes a few seconds, the first time only.</p>';
        try {
            const r = await api('/walkthrough?plan=' + encodeURIComponent(plan));
            walk.steps = r.steps;
            walk.turns = r.turns;
            walk.title = r.plans.find((p) => p.id === plan)?.title || '';
        } catch (e) { toast(e.message); closeWalkthrough(); return; }
    }
    if (!walk.steps.length) { toast('The walkthrough is empty.'); closeWalkthrough(); return; }
    document.querySelectorAll('.walk-buttons button').forEach((b) => { b.disabled = false; });
    clearInterval(walk.arrowTimer);
    walk.arrowTimer = setInterval(placeWalkArrow, 250);
    showWalkStep(n - 1);
}

async function showWalkStep(i) {
    if (walk.busy) return;
    walk.i = Math.max(0, Math.min(walk.steps.length - 1, i));
    const st = walk.steps[walk.i];
    walk.busy = true;
    $('walk-arrow').classList.add('hidden');
    let data;
    try { data = await api('/walkthrough/load', { plan: walk.plan, step: st.n }); } catch (e) { toast(e.message); walk.busy = false; stopWalkAuto(); return; }
    walk.busy = false;
    budgetDraft = null;
    renderEvent.dismissed = false;
    selectedRegion = 0;
    setState(data);
    const highlight = st.kind === 'highlight';
    const cl = st.click;
    // Highlights and clicks open their tab; month overviews leave the player where they are looking.
    if (st.tab && (highlight || cl || st.kind === 'turn')) showTab(st.tab);
    if (st.map_mode) document.querySelector(`.map-toolbar [data-mode="${st.map_mode}"]`)?.click();
    if (st.view) await mapReady; // after the re-centring a change of nation queues
    if (st.view === 'home') $('map-home').click();
    if (st.view === 'europe') $('map-europe').click();
    if (st.region && cl?.target !== '#map-canvas') { // the province opens with the click on the map
        await mapReady;
        const r = mapView?.m?.regions.findIndex((x) => x.name === st.region) ?? -1;
        if (r >= 0) { selectedRegion = r; renderProvincePanel(); }
    }
    if (cl) {
        if (cl.budget) { budgetDraft = JSON.parse(JSON.stringify(cl.budget)); renderBudgetForm(state.nations[me()].budget); }
        for (const [sel, v] of Object.entries(cl.fill || {})) {
            const el = document.querySelector(sel);
            if (!el) continue;
            el.value = v;
            if (el.id && el.id.startsWith('p-')) el.onchange?.(); // the loan form's own layout; no request is sent
        }
        document.querySelector(cl.target)?.scrollIntoView({ block: 'center', behavior: 'smooth' });
    }
    document.querySelectorAll('.tutorial-target').forEach((el) => el.classList.remove('tutorial-target'));
    if (st.focus) document.querySelector(st.focus)?.classList.add('tutorial-target');
    $('walk').classList.toggle('highlight', highlight);
    $('walk').classList.toggle('turn', !highlight);
    const where = cl ? ` · click ${cl.index} / ${cl.count}` : '';
    $('walk-step').innerHTML = `<a href="#" id="walk-choose" title="Choose another walkthrough">${esc(walk.title.split(',')[0])}</a> · Turn ${st.turn} / ${walk.turns} · ${esc(st.date)}${where}${highlight ? '<span class="badge">★ highlight</span>' : ''}`;
    $('walk-choose').onclick = (e) => { e.preventDefault(); chooseWalkthrough(); };
    $('walk-title').textContent = st.title;
    // Recorded commentary, written by the game's authors.
    $('walk-text').innerHTML = cl ? `<p class="walk-action">👉 ${cl.action}</p><p><b>Why:</b> ${cl.why}</p>` : st.text;
    $('walk-text').scrollTop = 0;
    const last = walk.i === walk.steps.length - 1;
    $('walk-prev').disabled = walk.i === 0;
    $('walk-prev-hl').disabled = walk.i === 0;
    $('walk-prev-turn').disabled = walk.i === 0;
    $('walk-next').disabled = last;
    $('walk-next-hl').disabled = last;
    $('walk-next-turn').disabled = last;
    $('walk-play').disabled = !!state.game_over;
    placeWalkArrow();
    if (walk.timer && (highlight || last)) stopWalkAuto(); // pause to read
}

// placeWalkArrow points the arrow at the element of a click step; it runs
// on a timer, so it follows scrolling and re-rendering.
function placeWalkArrow() {
    const a = $('walk-arrow');
    const st = walk.steps?.[walk.i];
    const el = st?.click && !walk.busy && !$('walk').classList.contains('hidden') && document.querySelector(st.click.target);
    if (!el || !el.getClientRects().length) { a.classList.add('hidden'); return; }
    el.classList.add('tutorial-target');
    let r = el.getBoundingClientRect();
    if (el.id === 'map-canvas' && st.region && mapView?.m) {
        // Point at the province itself.
        const reg = mapView.m.regions.find((x) => x.name === st.region);
        if (reg) {
            const [sx, sy] = mapView.toScreen(reg.x, reg.y);
            r = { left: r.left + sx, right: r.left + sx, top: r.top + sy, height: 0 };
        }
    }
    const fromLeft = r.left > 320;
    a.classList.toggle('from-right', !fromLeft);
    a.style.top = `${r.top + Math.min(r.height, 60) / 2}px`;
    a.style.left = `${fromLeft ? r.left - 6 : r.right + 6}px`;
    const label = st.click.action;
    if ($('walk-arrow-label').dataset.text !== label) {
        $('walk-arrow-label').innerHTML = label;
        $('walk-arrow-label').dataset.text = label;
    }
    a.classList.remove('hidden');
}

// walkJump moves to the previous or next step of a kind.
function walkJump(dir, kind) {
    let i = walk.i + dir;
    if (kind === 'turn' && dir < 0) {
        // Back to the start of this month, or of the previous one.
        while (i > 0 && walk.steps[i].kind !== 'turn') i--;
    } else {
        while (i > 0 && i < walk.steps.length - 1 && walk.steps[i].kind !== kind) i += dir;
    }
    showWalkStep(i);
}

function toggleWalkAuto() {
    if (walk.timer) { stopWalkAuto(); return; }
    $('walk-auto').classList.add('on');
    $('walk-auto').textContent = 'Pause';
    if (walk.steps[walk.i].kind === 'highlight' || walk.i === walk.steps.length - 1) showWalkStep(walk.i + 1);
    walk.timer = setInterval(() => { if (!walk.busy) showWalkStep(walk.i + 1); }, 2500);
}

function stopWalkAuto() {
    clearInterval(walk.timer);
    walk.timer = null;
    $('walk-auto').classList.remove('on');
    $('walk-auto').textContent = 'Auto';
}

function closeWalkthrough() {
    stopWalkAuto();
    clearInterval(walk.arrowTimer);
    $('walk').classList.add('hidden');
    $('walk-arrow').classList.add('hidden');
    document.querySelectorAll('.tutorial-target').forEach((el) => el.classList.remove('tutorial-target'));
}

// Clicking the element the arrow points at is the same as Next: the
// recording, not the click, moves the game on.
document.addEventListener('click', (e) => {
    const st = walk.steps?.[walk.i];
    if (!st?.click || $('walk').classList.contains('hidden')) return;
    const el = document.querySelector(st.click.target);
    if (el && el.contains(e.target)) {
        e.preventDefault();
        e.stopPropagation();
        stopWalkAuto();
        showWalkStep(walk.i + 1);
    }
}, true);

// ---------- the living map ----------

// regionXY is the centre of a region in map tiles.
function regionXY(r) {
    const reg = mapView?.m?.regions[r];
    return reg ? { x: reg.x, y: reg.y } : null;
}

function polishCapital() {
    const c = mapView?.m?.cities.find((x) => x.cap && x.o === me());
    return c ? { x: c.x, y: c.y } : null;
}

// syncMapFx gives the effects layer what is happening now: battles,
// construction sites, working factories, bombed places.
function syncMapFx() {
    if (!mapFx || !mapView?.m || !state) return;
    const battles = [];
    const seen = new Set();
    const fought = state.battles || [];
    const lastWeek = fought.length ? Math.max(...fought.map((b) => b.week)) : 0;
    for (const b of fought.slice().reverse()) {
        if (seen.has(b.region)) continue;
        seen.add(b.region);
        battles.push({ x: b.x, y: b.y, intensity: b.week === lastWeek ? 1 : 0.4 });
    }
    for (const f of state.derived.fronts || []) {
        for (const [, to] of f.attacks || []) {
            if (seen.has(to)) continue;
            seen.add(to);
            const p = regionXY(to);
            if (p) battles.push({ ...p, intensity: 1 });
        }
        for (const t of f.thrusts || []) {
            if (seen.has(t)) continue;
            seen.add(t);
            const p = regionXY(t);
            if (p) battles.push({ ...p, intensity: 0.5 });
        }
    }
    for (const b of state.sea_battles || []) {
        if (b.kind === 'battle' || b.kind === 'raid') battles.push({ x: b.x, y: b.y, intensity: b.kind === 'battle' ? 1 : 0.4, sea: true });
    }
    for (const w of state.derived.world_wars || []) {
        const hit = new Set((w.attacks || []).map(([, to]) => to));
        const quiet = (w.front || []).filter((r) => !hit.has(r)).slice(0, 3);
        for (const r of [...hit, ...quiet]) {
            if (seen.has(r)) continue;
            seen.add(r);
            const p = regionXY(r);
            if (p) battles.push({ ...p, intensity: hit.has(r) ? 0.7 : 0.35 });
        }
    }
    const raids = (state.air?.raids || []).map((r, i) => {
        const a = regionXY(r.from), b = regionXY(r.to);
        return a && b ? { x1: a.x, y1: a.y, x2: b.x, y2: b.y, polish: r.polish, phase: i * 1.7 } : null;
    }).filter(Boolean);
    const dogfights = [];
    for (const f of state.derived.fronts || []) {
        if (f.distant || !f.air_report) continue;
        const t = (f.thrusts || [])[0] ?? (f.attacks || [])[0]?.[1];
        const p = t !== undefined ? regionXY(t) : null;
        if (p) dogfights.push(p);
    }
    const perProvince = {};
    const sites = (state.projects || []).map((pr) => {
        const p = regionXY(pr.province);
        if (!p) return null;
        const i = perProvince[pr.province] = (perProvince[pr.province] ?? -1) + 1;
        const t = state.derived.project_types.find((x) => x.id === pr.type);
        return { ...p, i, progress: pr.months ? pr.progress / pr.months : 0, label: t?.name || pr.type };
    }).filter(Boolean);
    const factories = (state.provinces || []).filter(provinceHeld).map((pv) => {
        const list = plantList(pv);
        if (!list.length) return null;
        const p = regionXY(pv.region);
        const working = list.some(([t]) => plantWorking(t, pv) >= 0.5);
        return p && { ...p, n: list.length, working, label: list.map(([t, n]) => `${PLANT_ICONS[t]?.[0] || t}${n > 1 ? ' ' + n : ''}`).join(' · ') };
    }).filter(Boolean);
    const nuked = Object.keys(state.nuked || {}).map((r) => regionXY(+r)).filter(Boolean);
    mapFx.setScene({ battles, sites, factories, nuked, capital: polishCapital(), raids, dogfights });
}

// mapNews shows the month's events where they happened, and lists them so
// the map can be travelled from one to the next.
function mapNews(prev, cur) {
    if (!mapView?.m) return;
    const items = [];
    const regs = mapView.m.regions;
    const ctl = (s, r) => (s.region_control || {})[r] || regs[r]?.owner;
    const keys = new Set([...Object.keys(prev.region_control || {}), ...Object.keys(cur.region_control || {})]);
    let aiNews = 0;
    for (const k of keys) {
        const r = +k, a = ctl(prev, r), b = ctl(cur, r);
        if (a === b || !regs[r]) continue;
        if (b === me()) items.push({ r, icon: '🚩', text: `${regs[r].owner === me() ? 'Liberated' : 'Taken'}: ${regs[r].name}`, color: '#7fbf6a' });
        else if (a === me()) items.push({ r, icon: '🏴', text: `Lost to ${nationName(b)}: ${regs[r].name}`, color: '#e06a5a' });
        else if (aiNews < 8) {
            aiNews++;
            items.push({ r, icon: '⚑', text: `${nationName(b)} ${b === regs[r].owner ? 'retakes' : 'takes'} ${regs[r].name}`, color: '#e0a050' });
        }
    }
    for (const k of Object.keys(cur.nuked || {})) {
        if (!(prev.nuked || {})[k]) items.push({ r: +k, icon: '☢', text: `Atomic strike: ${regs[k]?.name}`, color: '#ffd54a', kind: 'nuke' });
    }
    const prevProjects = new Set((prev.projects || []).map((p) => p.id));
    const curProjects = new Set((cur.projects || []).map((p) => p.id));
    const ptName = (t) => cur.derived.project_types.find((x) => x.id === t)?.name || t;
    for (const p of prev.projects || []) {
        if (!curProjects.has(p.id)) items.push({ r: p.province, icon: '🏭', text: `Completed: ${ptName(p.type)} — ${regs[p.province]?.name}`, color: '#7fbf6a' });
    }
    for (const p of cur.projects || []) {
        if (!prevProjects.has(p.id)) items.push({ r: p.province, icon: '🏗', text: `Started: ${ptName(p.type)} — ${regs[p.province]?.name}`, color: '#ffd54a' });
    }
    // The battles fought since the last look: all of them for a month, the
    // last week's when fought week by week.
    // (the month's battles stay listed until the next month's fighting begins)
    const fresh = (cur.battles || []).filter((b) => b.week > (prev.week || 0));
    const order = { lost: 0, taken: 1, held: 2, repulsed: 3 };
    const shown = new Set();
    for (const b of fresh.slice().sort((a, c) => (order[a.result] ?? 4) - (order[c.result] ?? 4) || c.week - a.week)) {
        if (shown.has(b.region) || shown.size >= 6) continue;
        shown.add(b.region);
        const [res, , icon] = BATTLE_RESULT[b.result] || [b.result, '', '⚔'];
        items.push({ r: b.region, icon, text: `${res}: ${b.name} (week ${b.week}, ${num(b.attack / Math.max(b.defence, 1), 1)}:1)`,
            color: { taken: '#7fbf6a', repulsed: '#7fc4ff', held: '#e0a050', lost: '#e06a5a' }[b.result] || '#ff8c3a' });
    }
    // At sea: battles, raids, landings and airdrops.
    for (const b of cur.sea_battles || []) {
        const icon = { battle: '⚓', raid: '🌊', landing: '🚢', airdrop: '🪂' }[b.kind] || '⚓';
        const what = { battle: `Naval battle in the ${b.name}${b.won ? ' — won' : ' — lost'}`, raid: `Raiders in the ${b.name}`,
            landing: `Landing in ${b.name}${b.won ? ' — ashore' : ' — thrown back'}`, airdrop: `Airdrop on ${b.name}${b.won ? ' — taken' : ' — failed'}` }[b.kind];
        items.push({ x: b.x, y: b.y, icon, text: what, color: b.won ? '#7fc4ff' : '#e06a5a' });
    }
    for (const r of cur.air?.raids || []) {
        items.push({ r: r.to, icon: r.polish ? '✈' : '💣', text: r.polish ? `Polish bombers over ${regs[r.to]?.name}` : `Air raid on ${regs[r.to]?.name}`,
            color: r.polish ? '#9fc4ff' : '#e06a5a', kind: 'news' });
    }
    const cap = polishCapital();
    const units = [];
    for (const [id, n] of Object.entries(cur.military?.units || {})) {
        const d = Math.round(n - (prev.military?.units?.[id] || 0));
        if (d >= 1) units.push(`${d} ${cur.derived.unit_types.find((u) => u.id === id)?.name || id}`);
    }
    if (units.length && cap) items.push({ ...cap, icon: '🎖', text: `New formations: ${units.join(', ')}`, color: '#9fc4ff' });
    for (const t of Object.keys(cur.tech?.researched || {})) {
        if (!prev.tech?.researched?.[t] && cap) {
            items.push({ ...cap, icon: '💡', text: `Research: ${cur.derived.techs.find((x) => x.id === t)?.name || t}`, color: '#c9a2ff' });
        }
    }
    for (const it of items) {
        if (it.r !== undefined) Object.assign(it, regionXY(it.r) || {});
    }
    const located = items.filter((it) => it.x !== undefined);
    const box = $('map-news');
    if (!located.length) { box.classList.add('hidden'); return; }
    // Bursts where things happened, one after another.
    located.forEach((it, i) => mapFx?.burst(it.x, it.y, it.kind || 'news', `${it.icon} ${it.text}`, it.color, i * 700));
    box.innerHTML = `<h4><span>${esc(cur.week ? `${dateText(cur.date)}, week ${cur.week}` : dateText(prev.date))} on the map</span><button class="small close" id="map-news-close">✕</button></h4>` +
        located.map((it, i) => `<button class="item" data-news="${i}"><span class="ic">${it.icon}</span>${esc(it.text)}</button>`).join('');
    box.classList.remove('hidden');
    $('map-news-close').onclick = () => box.classList.add('hidden');
    box.querySelectorAll('[data-news]').forEach((b) => b.onclick = () => {
        const it = located[+b.dataset.news];
        showTab('map');
        mapView.flyTo(it.x, it.y, Math.max(mapView.zoom, 24));
        setTimeout(() => mapFx.burst(it.x, it.y, it.kind || 'news', `${it.icon} ${it.text}`, it.color), 700);
    });
}

function dateText(d) {
    return `${['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'][d.month - 1]} ${d.year}`;
}

// ---------- charts ----------

function drawChart(canvasId, title, series, fmt = (v) => num(v)) {
    const cv = $(canvasId);
    const ctx = cv.getContext('2d');
    const W = cv.width, H = cv.height, L = 60, R = 12, T = 28, B = 24;
    ctx.clearRect(0, 0, W, H);
    ctx.font = '13px Georgia';
    ctx.fillStyle = '#d4a94a';
    ctx.fillText(title, L, 17);
    const hist = state.history;
    if (hist.length < 2) return;
    let max = -Infinity, min = Infinity;
    for (const s of series) for (const h of hist) { const v = s.get(h); max = Math.max(max, v); min = Math.min(min, v); }
    min = Math.min(0, min);
    if (max === min) max = min + 1;
    const x = (i) => L + (i / (hist.length - 1)) * (W - L - R);
    const y = (v) => T + (1 - (v - min) / (max - min)) * (H - T - B);
    ctx.strokeStyle = '#4d4030';
    ctx.fillStyle = '#a8977a';
    ctx.font = '11px Georgia';
    for (let k = 0; k <= 4; k++) {
        const v = min + (k / 4) * (max - min);
        ctx.beginPath(); ctx.moveTo(L, y(v)); ctx.lineTo(W - R, y(v)); ctx.stroke();
        ctx.fillText(fmt(v), 4, y(v) + 4);
    }
    hist.forEach((h, i) => {
        if (h.date.startsWith('Jan') && (hist.length < 150 || parseInt(h.date.slice(4), 10) % 2 === 1)) {
            ctx.fillText(h.date.slice(4), x(i) - 12, H - 6);
        }
    });
    let lx = W - R;
    for (const s of [...series].reverse()) {
        ctx.font = '12px Georgia';
        const w = ctx.measureText(s.name).width;
        lx -= w + 26;
        ctx.fillStyle = s.color; ctx.fillRect(lx, 9, 12, 3);
        ctx.fillStyle = '#efe3c8'; ctx.fillText(s.name, lx + 16, 15);
    }
    for (const s of series) {
        ctx.strokeStyle = s.color;
        ctx.lineWidth = 2;
        ctx.beginPath();
        hist.forEach((h, i) => (i ? ctx.lineTo(x(i), y(s.get(h))) : ctx.moveTo(x(i), y(s.get(h)))));
        ctx.stroke();
        ctx.lineWidth = 1;
    }
}

function renderCharts() {
    drawChart('chart-economy', 'Economy (mln zł)', [
        { name: 'GDP', color: '#d4a94a', get: (h) => h.gdp },
        { name: 'Foreign debt', color: '#c0453a', get: (h) => h.debt },
        { name: 'Treasury', color: '#6fae5b', get: (h) => h.treasury },
    ]);
    drawChart('chart-military', 'Military strength', [
        { name: meInfo().name, color: '#dc143c', get: (h) => h.military },
        { name: 'Germany', color: '#9a9a9a', get: (h) => h.german_military },
        { name: 'Soviet Union', color: '#8b2be2', get: (h) => h.soviet_military },
    ]);
    drawChart('chart-society', 'Stability & inflation (%)', [
        { name: 'Stability', color: '#5b8fc9', get: (h) => h.stability },
        { name: 'Inflation % (capped 100)', color: '#c0453a', get: (h) => Math.min(100, h.inflation * 100) },
    ]);
}

// ---------- map ----------

const PARTITIONS = { prussian: 'Prussian', austrian: 'Austrian', russian: 'Russian' };

function initMap() {
    mapView = new WorldMapView($('map-canvas'), {
        onSelect: (r) => { selectedRegion = r; renderProvincePanel(); },
        onArmy: (id) => { if (selectedFleet) chooseFleet(null); chooseArmy(id === selectedArmy ? null : id); },
        onOrder: (id, r) => orderOnMap(id, r),
        onFleet: (id) => chooseFleet(id === selectedFleet ? null : id),
        onFleetOrder: (id, info) => orderFleetOnMap(id, info),
        onBattle: (r) => mapView.selectRegion(r),
        onHover: (info, e) => {
            const tip = $('map-tooltip');
            if (!info || !e) { tip.classList.add('hidden'); return; }
            const lat = `${Math.abs(info.lat).toFixed(1)}°${info.lat >= 0 ? 'N' : 'S'}`;
            const lon = `${Math.abs(info.lon).toFixed(1)}°${info.lon >= 0 ? 'E' : 'W'}`;
            tip.innerHTML = loc(`<b>${esc(info.regionName || 'Sea')}</b>${info.owner?.name ? ` · ${esc(info.owner.id === 'POL' ? nationName('POL') : info.owner.name)}` : ''}<br>
                ${esc(info.terrain)}${info.river ? ', river' : ''} · ${lat} ${lon}${hoverAction(info)}`);
            tip.style.left = `${e.offsetX + 14}px`;
            tip.style.top = `${e.offsetY + 14}px`;
            tip.classList.remove('hidden');
        },
    });
    mapReady = mapView.load('data/world.json').then(() => syncMapFx()).catch((e) => toast('Map failed to load: ' + e.message));
    document.querySelectorAll('.map-toolbar [data-mode]').forEach((b) => b.onclick = () => {
        mapView.mode = b.dataset.mode === 'diplomatic' ? 'diplomatic' : b.dataset.mode;
        document.querySelectorAll('.map-toolbar [data-mode]').forEach((x) => x.classList.toggle('active', x === b));
        if (state) syncMap();
        mapView.render();
    });
    const view = (lon, lat, zoom) => () => { mapView.zoom = zoom; mapView.centerOn(lon, lat); };
    $('map-home').onclick = () => view(...(HOME_VIEW[me()] || HOME_VIEW.POL))();
    $('map-europe').onclick = view(15, 50, 4.5);
    $('map-world').onclick = view(10, 20, 1.4);
    $('map-big').onclick = () => {
        document.body.classList.toggle('bigmap');
        $('map-big').classList.toggle('active', document.body.classList.contains('bigmap'));
    };
    mapFx = new MapFx(mapView, $('map-fx'));
}

function renderProvincePanel() {
    const panel = $('province-panel');
    if (!state || !selectedRegion || !mapView?.m) { panel.classList.add('hidden'); return; }
    const region = mapView.m.regions[selectedRegion];
    if (!region) { panel.classList.add('hidden'); return; }
    panel.classList.remove('hidden');
    const prov = (state.provinces || []).find((p) => p.region === selectedRegion);
    let html = `<button class="small close" id="pp-close">✕</button><h3>${esc(region.name)}</h3>` + battlesHere(selectedRegion);
    if (prov) {
        const minorities = Object.entries(prov.minorities || {}).sort((a, b) => b[1] - a[1])
            .map(([k, v]) => `${k} ${pct(v, 0)}`).join(', ') || '—';
        const rows = [
            ['Capital', esc(prov.capital)],
            ['Population', `${num(prov.population, 2)} mln`],
            ['Former partition', PARTITIONS[prov.partition] || prov.partition],
            ['Share of industry', pct(prov.industry)],
            ['Infrastructure', num(prov.infrastructure, 2)],
            ['Literacy', pct(prov.literacy, 0)],
            ['Loyalty to the state', num(prov.loyalty)],
            ['Fortification', `${prov.fortification} / 5`],
            ['Port', prov.port ? 'yes' : prov.coastal ? 'coast, no port' : '—'],
            ['Minorities', esc(minorities)],
            ['Resources', esc((prov.resources || []).join(', ') || '—')],
        ];
        html += `<table class="kv">${rows.map(([k, v]) => `<tr><td>${k}</td><td>${v}</td></tr>`).join('')}</table>`;
        const plants = plantList(prov);
        if (plants.length) {
            html += '<h3>Industry</h3>' + plants.map(([t, n]) => { const w = plantWorking(t, prov);
                return `<span class="plant-chip ${w < 0.999 ? 'idle' : ''}" title="${pct(w, 0)} working">${esc(plantName(t))} ${n}</span>`; }).join(' ');
        }
        const here = (state.projects || []).filter((p) => p.province === selectedRegion);
        if (here.length) {
            html += '<h3>Under construction</h3>' + here.map((p) => {
                const t = state.derived.project_types.find((x) => x.id === p.type);
                return `<div class="card"><div class="row"><span>${esc(t?.name)}</span>
                    <button class="small danger" data-cancel-project="${p.id}">Cancel</button></div>
                    <div class="progress"><div style="width:${(p.progress / p.months) * 100}%"></div></div>
                    <div class="note">${p.progress}/${p.months} months · ${num(p.cost / p.months, 1)} mln zł/month</div></div>`;
            }).join('');
        }
        const total = (state.projects || []).length;
        html += `<h3>Invest (${total}/8 projects nationwide)</h3>`;
        for (const t of state.derived.project_types) {
            let why = '';
            if (t.coastal_only && !prov.coastal) why = 'no coast';
            else if (t.id === 'port' && prov.port) why = 'already built';
            else if (t.id === 'fort' && prov.fortification >= 5) why = 'max level';
            else if (t.resource && !(prov.resources || []).includes(t.resource)) why = `no ${t.resource}`;
            else if (t.tech && !state.tech.researched[t.tech]) why = 'needs technology';
            else if (t.plant && (prov.plants?.[t.id] || 0) >= 6) why = 'max level';
            else if (here.some((p) => p.type === t.id)) why = 'in progress';
            else if (total >= 6) why = 'too many projects';
            html += `<button class="project-btn" data-project="${t.id}" ${why ? 'disabled' : ''} title="${esc(t.description)}">
                <span>${esc(t.name)}</span><span class="muted">${why || `${num(t.cost)} mln · ${t.months} mo`}</span></button>`;
        }
        html += '<div class="note">Project costs are paid monthly on top of the budget; deficits are printed.</div>';
    } else {
        const owner = region.owner;
        const n = state.nations[owner];
        const ownerName = owner === 'POL' ? nationName('POL') : mapView.m.owners.find((o) => o.id === owner)?.name || owner;
        html += `<div>${esc(ownerName)}</div>`;
        if (n && owner !== me()) {
            html += `<table class="kv" style="margin-top:6px">
                <tr><td>Relations with Poland</td><td class="${n.relations >= 0 ? 'pos' : 'neg'}">${num(n.relations)}</td></tr>
                <tr><td>GDP</td><td>${num(n.gdp)} mln zł</td></tr>
                <tr><td>Military strength</td><td>${num(n.military_stock)}</td></tr></table>
                <div class="note">${esc(n.agenda)}</div>
                <button id="pp-negotiate" class="primary" style="margin-top:8px">Negotiate with ${esc(n.name)}</button>`;
        } else if (owner !== me()) {
            html += '<div class="note">Not an active power in this phase of the game.</div>';
        }
    }
    html += attackSection(selectedRegion);
    panel.innerHTML = loc(html);
    $('pp-close').onclick = () => mapView.selectRegion(0);
    panel.querySelectorAll('[data-strike]').forEach((b) => b.onclick = () => {
        const [kind, id] = b.dataset.strike.split(':');
        if (kind === 'bombard') act('/fleet/order', { id, order: 'bombard', region: selectedRegion });
        else act('/army/order', { id, order: kind, target: selectedRegion });
    });
    panel.querySelectorAll('[data-project]').forEach((b) =>
        b.onclick = () => act('/project', { region: selectedRegion, type: b.dataset.project }));
    panel.querySelectorAll('[data-cancel-project]').forEach((b) =>
        b.onclick = () => confirm('Cancel? Money already spent is lost.') && act('/project/cancel', { id: b.dataset.cancelProject }));
    const neg = $('pp-negotiate');
    if (neg) neg.onclick = () => {
        document.querySelector('.tabs [data-tab=agreements]').click();
        $('p-partner').value = region.owner;
        $('p-partner').onchange();
    };
}

// attackSection: in a province's panel, who can attack it and how.
function regionController(r) {
    return state.region_control?.[r] || mapView.m.regions[r]?.owner;
}

function enemyEstimate(r) {
    for (const f of state.derived.fronts || []) {
        const e = (f.enemy_forces || []).find((x) => x.region === r);
        if (e) return e;
    }
    return null;
}

function attackSection(r) {
    const who = regionController(r);
    if (!who || who === me() || !state.nations[who]) return '';
    if (!state.wars.some((w) => w.enemy === who)) {
        return `<div class="attack-box"><b>⚔ Attack</b><div class="note">Poland is not at war with ${esc(nationName(who))}.
            Declare war in the <b>War</b> tab first; then your armies can attack its provinces.</div></div>`;
    }
    const armies = state.derived.armies || [];
    const fleets = state.derived.navy?.fleets || [];
    const est = enemyEstimate(r);
    const btns = [];
    for (const a of armies) {
        if ((a.attack_options || []).includes(r)) {
            const f = forecastFor(a, r);
            btns.push(`<button class="small danger" data-strike="attack:${a.id}" title="${f ? esc(f.advice) : ''}">⚔ Attack with ${esc(a.name)} (${num(a.strength)}${f ? ` · ${num(f.odds, 2)}:1, ${Math.round(f.chance * 100)}%` : ''})</button>`);
        }
        else if ((a.airdrop_options || []).includes(r)) btns.push(`<button class="small danger" data-strike="airdrop:${a.id}">🪂 Drop ${esc(a.name)} (${num(a.strength)})</button>`);
        else if ((a.landing_options || []).includes(r)) btns.push(`<button class="small danger" data-strike="land:${a.id}">🚢 Land ${esc(a.name)} (${num(a.strength)})</button>`);
    }
    for (const f of fleets) {
        if ((f.bombard_options || []).includes(r)) btns.push(`<button class="small" data-strike="bombard:${f.id}">💥 Bombard with ${esc(f.name)}</button>`);
    }
    const coastal = (mapView.m.regions[r]?.coastal);
    return `<div class="attack-box"><b>⚔ Attack this province</b> <span class="muted">held by ${esc(nationName(who))}${est ? ` · enemy here ~${num(est.strength)}` : ''}</span>
        ${btns.length ? `<div class="budget-buttons" style="margin-top:4px">${btns.join('')}</div>
        <div class="note">An attack goes in during the next weekly round. The odds count the armies already ordered here; the percentage is the chance of taking it in one week.</div>` :
        `<div class="note">No army can reach it yet. Armies attack a neighbouring province: select an army (click its card on the map) and click a
        Polish province next to this one to move it there${coastal ? ', or land from the sea: an army in a Polish port and a fleet holding the sea off this coast' : ''}.
        Airborne brigades can drop up to four provinces beyond the front.</div>`}</div>`;
}

// ---------- actions & init ----------

function bindTopbar() {
    $('btn-end-turn').onclick = () => act('/endturn', { months: 1 });
    $('btn-end-week').onclick = () => act('/endweek', {});
    $('btn-report').onclick = showReport;
    $('btn-walk').onclick = () => startWalkthrough();
    $('walk-prev').onclick = () => { stopWalkAuto(); showWalkStep(walk.i - 1); };
    $('walk-next').onclick = () => { stopWalkAuto(); showWalkStep(walk.i + 1); };
    $('walk-prev-hl').onclick = () => { stopWalkAuto(); walkJump(-1, 'highlight'); };
    $('walk-next-hl').onclick = () => { stopWalkAuto(); walkJump(1, 'highlight'); };
    $('walk-prev-turn').onclick = () => { stopWalkAuto(); walkJump(-1, 'turn'); };
    $('walk-next-turn').onclick = () => { stopWalkAuto(); walkJump(1, 'turn'); };
    $('walk-auto').onclick = toggleWalkAuto;
    $('walk-close').onclick = closeWalkthrough;
    $('walk-play').onclick = closeWalkthrough;
    $('btn-help').onclick = () => startTutorial(true);
    $('report-close').onclick = () => $('report').classList.add('hidden');
    $('btn-end-year').onclick = () => act('/endturn', { months: 12 });
    $('btn-new').onclick = () => {
        const list = state?.derived?.playable || [];
        $('newgame-nations').innerHTML = list.map((n) => `<label class="nation-pick"><input type="radio" name="nation" value="${n.id}"
            ${n.id === me() ? 'checked' : ''}><b>${esc(n.name)}</b><span title="${esc(n.intro || '')}">${esc(NATION_TAGLINE[n.id] || '')}</span></label>`).join('');
        $('newgame').classList.remove('hidden');
        api('/walkthrough').then((r) => {
            const dates = r.dates || [];
            if (dates.length) {
                const sel = $('newgame-date');
                sel.innerHTML = dates.map((d) => `<option value="${d.date.year}-${d.date.month}">${esc(d.label)}</option>`).join('');
                const note = () => {
                    const d = dates.find((x) => `${x.date.year}-${x.date.month}` === sel.value);
                    $('newgame-date-note').textContent = d ? d.note + (sel.selectedIndex > 0 ? ' Until then an autopilot plays your nation as history went.' : '') : '';
                };
                sel.onchange = note;
                note();
            }
            const starts = r.starts || [];
            $('newgame-starts').innerHTML = starts.length ? `<h3>Or start at a turning point</h3>
                <p class="note">The game as a recorded campaign left it; from there it is yours.</p>
                <div class="plan-cards">${starts.map((s) => `<button class="plan-card" data-start="${s.id}"><b>${esc(s.title)}</b>
                <span>${esc(s.summary)}</span></button>`).join('')}</div>` : '';
            $('newgame-starts').querySelectorAll('[data-start]').forEach((b) => b.onclick = async () => {
                $('newgame').classList.add('hidden');
                budgetDraft = null;
                closeWalkthrough();
                toast('Preparing the turning point: the campaign is played up to it (a few seconds, the first time only)…');
                const data = await act('/walkthrough/load', { start: b.dataset.start });
                if (data) { toast(`${b.querySelector('b').textContent}: the game is yours.`); showTab('map'); }
            });
        }).catch(() => { $('newgame-starts').innerHTML = ''; });
    };
    $('newgame-cancel').onclick = () => $('newgame').classList.add('hidden');
    document.querySelectorAll('#newgame [data-free]').forEach((b) => b.onclick = async () => {
        $('newgame').classList.add('hidden');
        budgetDraft = null;
        const nation = document.querySelector('#newgame input[name=nation]:checked')?.value || 'POL';
        const [year, month] = ($('newgame-date').value || '1921-1').split('-').map(Number);
        const later = year > 1921 || month > 1;
        if (later) toast(`Playing history up to ${$('newgame-date').selectedOptions[0].textContent}…`);
        const data = await act('/new', { free: b.dataset.free === '1', nation, start: later ? { year, month } : undefined });
        if (data && later) { toast(`${$('newgame-date').selectedOptions[0].textContent}: the game is yours.`); showTab('map'); }
        $('propose-result').innerHTML = '';
    });
    $('btn-save').onclick = async () => {
        const r = await act('/save', {});
        if (r) toast(`Saved as ${r.filename}`);
    };
    $('btn-load').onclick = async () => {
        const r = await act('/saves');
        if (!r) return;
        if (!r.saves.length) { toast('No campaign saves yet.'); return; }
        const list = r.saves.slice(0, 15).map((s, i) => `${i + 1}. ${s}`).join('\n');
        const pick = prompt(`Load which save?\n${list}`, '1');
        const idx = parseInt(pick, 10) - 1;
        if (r.saves[idx]) { budgetDraft = null; await act('/load', { filename: r.saves[idx] }); }
    };
    document.querySelectorAll('.tabs button').forEach((b) => b.onclick = () => {
        activeTab = b.dataset.tab;
        document.querySelectorAll('.tabs button').forEach((x) => x.classList.toggle('active', x === b));
        document.querySelectorAll('.tab').forEach((t) => t.classList.toggle('hidden', t.id !== 'tab-' + activeTab));
        if (activeTab === 'charts') renderCharts();
        if (activeTab === 'map' && mapView) mapView.resize();
    });
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && selectedArmy) chooseArmy(null);
        if (!$('walk').classList.contains('hidden') && walk.steps && walk.i >= 0 && e.target === document.body) {
            if (e.key === 'ArrowRight') { stopWalkAuto(); showWalkStep(walk.i + 1); e.preventDefault(); return; }
            if (e.key === 'ArrowLeft') { stopWalkAuto(); showWalkStep(walk.i - 1); e.preventDefault(); return; }
        }
        if (e.key === 'Enter' && e.target === document.body && !state?.pending_events.length) act('/endturn', { months: 1 });
    });
}

(async function init() {
    bindTopbar();
    initMap();
    try {
        state = await api('');
        buildProposeForm();
        render();
        const tabBtn = document.querySelector(`.tabs [data-tab="${location.hash.slice(1)}"]`);
        if (tabBtn) tabBtn.click();
        const q = new URLSearchParams(location.search);
        const walkAt = parseInt(q.get('walk'), 10);
        if (walkAt > 0) startWalkthrough(walkAt, q.get('plan') || 'careful');
        else if (location.hash === '#report') showReport();
        else if (state.turn === 0 && !location.hash) startTutorial(false);
    } catch (e) {
        toast('Cannot reach the server: ' + e.message);
    }
})();
