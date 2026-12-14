// The Century of Nations — campaign UI. Talks to the REST API at /api/campaign.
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
// Names of the states in the wars that are not nations of the game.
const OTHER_NAMES = { NLD: 'Netherlands', DAN: 'Danzig', AUT: 'Austria' };
const nationName = (id) => {
    const n = state.nations[id]?.name ?? OTHER_NAMES[id] ?? id;
    return id === 'POL' && me() !== 'POL' ? n.replace('Poland', 'Pol\u200dand') : n;
};
// loc rewrites UI text written for Poland for the nation played.
function loc(s) {
    if (me() === 'POL' || typeof s !== 'string') return s;
    const p = meInfo();
    return s.replace(/Poland/g, p.name).replace(/Polish/g, p.adjective).replace(/Warsaw/g, p.capital_city).replace(/Gdynia/g, 'home');
}
// Money: every figure is in millions of the player's currency. Texts are
// written in złoty; the page rewrites the unit for the nation played.
const MONEY = { SOV: 'rub.', GER: 'RM', FRA: 'F', GBR: '£', USA: '$', ITA: 'L.', JPN: '¥' };
function moneyUnit() { return (typeof state !== 'undefined' && state && MONEY[me()]) || 'zł'; }
function fixMoney(node) {
    const unit = moneyUnit();
    if (unit === 'zł') return;
    const re = /zł(?!oty)/g;
    const fix = (s) => s && s.includes('zł') ? s.replace(re, unit) : s;
    if (node.nodeType === Node.TEXT_NODE) {
        const t = fix(node.nodeValue);
        if (t !== node.nodeValue) node.nodeValue = t;
        return;
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return;
    const walker = document.createTreeWalker(node, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
    for (let n = node; n; n = walker.nextNode()) {
        if (n.nodeType === Node.TEXT_NODE) {
            const t = fix(n.nodeValue);
            if (t !== n.nodeValue) n.nodeValue = t;
        } else if (n.title && n.title.includes('zł')) {
            n.title = fix(n.title);
        }
    }
}
new MutationObserver((muts) => {
    for (const m of muts) {
        if (m.type === 'childList') m.addedNodes.forEach(fixMoney);
        else fixMoney(m.target);
    }
}).observe(document.documentElement, { childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ['title'] });
// One line on each playable nation (the New game screen).
const NATION_TAGLINE = {
    POL: 'The original campaign, with its own events, goals and walkthroughs.',
    SOV: 'Ruined by civil war: the NEP, the Five-Year Plans, the pact with Hitler, Barbarossa.',
    GER: 'Weimar under Versailles: reparations, inflation and every road from there.',
    FRA: 'The victor of 1918, guarding the peace with allies in the east.',
    GBR: 'An empire in debt with the largest navy in the world.',
    USA: 'The largest economy in the world, outside the League of Nations.',
    ITA: 'A "mutilated victory", occupied factories and Mussolini\'s squads.',
    JPN: 'An island empire short of oil: party cabinets, the Kwantung Army, China and the Pacific.',
};
// The stable currency each nation can introduce.
const CURRENCY = { POL: 'złoty', SOV: 'chervonets', GER: 'Rentenmark', FRA: 'Poincaré franc', GBR: 'gold standard', USA: 'gold dollar', ITA: 'quota novanta lira', JPN: 'gold yen' };
// Home view of each nation: longitude, latitude, zoom.
const HOME_VIEW = { POL: [22.5, 52.0, 14], SOV: [45, 55, 4], GER: [10.5, 51.2, 12], FRA: [2.5, 46.6, 10],
    GBR: [-2.5, 54, 10], USA: [-97, 39, 4], ITA: [12.5, 42.5, 10], JPN: [128, 37, 5] };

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
        document.title = n.name;
        document.querySelector('.brand').textContent = n.name;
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
    renderAdvisers();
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
    const h = state.history || [];
    const last = h[h.length - 1], before = h[h.length - 2];
    // trend: an arrow for the change over the last month; good is green.
    const trend = (key, cur, invert = false, tol = 0.005) => {
        if (!last || !before) return '';
        const a = before[key], b = key === 'treasury' || key === 'stability' || key === 'inflation' ? cur : last[key];
        if (a === undefined || b === undefined) return '';
        const rel = (b - a) / Math.max(Math.abs(a), 1);
        if (Math.abs(rel) < tol) return '<span class="trend flat">■</span>';
        const up = b > a;
        return `<span class="trend ${up !== invert ? 'good' : 'bad'}">${up ? '▲' : '▼'}</span>`;
    };
    const stab = p.stability;
    const stabCls = stab < 35 ? 'bad' : stab < 55 ? 'warn' : 'good';
    const infl = p.inflation;
    const inflCls = infl > 0.2 ? 'bad' : infl > 0.06 ? 'warn' : 'good';
    const debtCls = d.debt_ratio > 0.6 ? 'bad' : d.debt_ratio > 0.3 ? 'warn' : '';
    const gauges = [
        ['coin', 'Treasury', `${short(p.treasury)}`, trend('treasury', p.treasury), p.treasury < 0 ? 'bad' : '',
            `Treasury: ${num(p.treasury)} mln zł in reserve. Deficits are paid from it; when it is empty, money is printed.`],
        ['gdp', 'Economy', short(p.gdp), `<span class="sub ${p.gdp_growth >= 0 ? 'good' : 'bad'}">${p.gdp_growth >= 0 ? '+' : ''}${num(p.gdp_growth * 100, 1)}%</span>`, '',
            `GDP: ${num(p.gdp)} mln zł a year (${num(p.gdp / p.population)} zł a head), growth ${num(p.gdp_growth * 100, 1)}% a year.`],
        ['thermo', 'Inflation', pct(infl, infl < 0.1 ? 1 : 0), trend('inflation', infl, true, 0.02), inflCls,
            `Inflation: ${pct(infl)} a year. Printing money to cover deficits raises it; high inflation hurts stability and growth.`],
        ['stability', 'Stability', `<span class="meter ${stabCls}"><i style="width:${Math.max(0, Math.min(100, stab))}%"></i></span>${num(stab)}`,
            trend('stability', stab, false, 0.01), stabCls,
            `Stability: ${num(stab)} / 100. Below 35 governments fall, strikes and coups follow.`],
        ['debt', 'Debt', short(d.foreign_debt), `<span class="sub">${pct(d.debt_ratio, 0)}</span>`, debtCls,
            `Foreign debt: ${num(d.foreign_debt)} mln zł, ${pct(d.debt_ratio, 0)} of GDP. Credit rating ${p.rating}.`],
        ['star', 'Rating', esc(p.rating), '', '', `Credit rating ${p.rating}: lenders' view of you. It sets the interest you pay.`],
        ['flask', 'Research', short(state.tech.last_points), '', '', `Research: ${num(state.tech.last_points)} points a month, from the science budget and education.`],
    ];
    $('indicators').innerHTML = gauges.map(([ic, l, v, t, cls, tip]) =>
        `<div class="gauge ${cls}" title="${esc(tip)}">${icon(ic, 20)}<div class="gv"><span class="value">${v}${t}</span><span class="label">${l}</span></div></div>`).join('');
}

function renderEconomy(p) {
    const d = state.derived;
    // Shares of 0–1 as bars; the rest as tiles.
    const bar = (ic, label, v, tip, cls = '') => `<div class="eco-bar ${cls}" title="${esc(tip)}">${icon(ic, 16)}<span class="l">${label}</span>
        <span class="track"><i style="width:${Math.max(0, Math.min(1, v)) * 100}%"></i></span><span class="v">${pct(v, 0)}</span></div>`;
    const tile = (ic, label, v, tip) => `<div class="eco-tile" title="${esc(tip)}">${icon(ic, 18)}<b>${v}</b><span>${label}</span></div>`;
    const integ = me() === 'POL' ? 'Partitions united' : 'Integration';
    const currency = me() !== 'POL' ? (p.currency_reformed ? 'stable' : 'unstable') : p.currency_reformed ? 'złoty' : 'Polish mark';
    let html = `<div class="eco-tiles">
        ${tile('people', 'Population', `${num(p.population, 1)} mln`, 'People, in millions.')}
        ${tile('helmet', 'Military', short(p.military_stock), 'Military strength: equipment and trained men.')}
        ${tile('money', 'Currency', currency, p.currency_reformed ? 'A stable currency.' : 'An unstable currency: reform it once inflation is low and the reserves are there.')}
        </div>
        ${bar('chain', integ, p.integration, 'How far the regions work as one country: more taxes collected and a little more output. Administration spending and railways raise it.', 'good')}
        ${bar('factory', 'Factories busy', p.utilization, 'Capacity utilisation: how much of the factories and farms is working. Low in a depression.', p.utilization < 0.8 ? 'warn' : 'good')}
        ${bar('work', 'Unemployed', p.unemployment, 'Share of workers without a job. High unemployment costs stability.', p.unemployment > 0.12 ? 'bad' : '')}
        ${bar('book', 'Education', Math.min(1, (p.human_capital - 1) / 1.5), `Human capital ${num(p.human_capital, 2)}: education spending raises it; it multiplies research and output.`)}
        ${bar('rail', 'Infrastructure', Math.min(1, p.infrastructure / 3), `Infrastructure ${num(p.infrastructure, 2)}: railways, roads, power. Infrastructure spending raises it.`)}
        <details class="more"><summary>More figures</summary><table class="kv">
            <tr><td>Capital stock</td><td>${num(p.capital)} mln zł</td></tr>
            <tr><td>Human capital</td><td>${num(p.human_capital, 3)}</td></tr>
            <tr><td>Infrastructure</td><td>${num(p.infrastructure, 3)}</td></tr>
            <tr><td>Trade factor</td><td>${num(d.trade_factor, 3)}</td></tr>
            <tr><td>World economy</td><td>${num(d.world_cycle, 3)}</td></tr></table></details>`;
    if (state.flags.customs_war_germany) html += `<div class="eco-alert">${icon('anchor', 16)} Customs war with Germany</div>`;
    $('economy-table').innerHTML = '';
    let box = $('economy-visual');
    if (!box) {
        box = document.createElement('div');
        box.id = 'economy-visual';
        $('economy-table').before(box);
    }
    box.innerHTML = html;

    const reform = $('reform-box');
    if (p.currency_reformed) {
        reform.innerHTML = '';
    } else {
        reform.innerHTML = `<div class="card reform ${d.can_reform ? 'ready' : ''}"><div class="title">${icon('money', 16)} Currency reform</div>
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
    const total = BUDGET_LINES.reduce((s, [k]) => s + draft.shares[k], 0) || 1;
    let html = `<div class="preset-row">${BUDGET_PRESETS.map(([name, ic], i) =>
        `<button class="small preset" data-preset="${i}" title="Split the spending for: ${name.toLowerCase()}">${icon(ic, 14)} ${name}</button>`).join('')}</div>`;
    html += `<div class="split-bar">${BUDGET_LINES.map(([k, label]) => {
        const sh = draft.shares[k] / total;
        return sh > 0.001 ? `<div style="width:${sh * 100}%;background:${BUDGET_COLOURS[k]}" title="${label}: ${num(sh * 100)}% · ${num(spending * sh, 1)} mln/mo">${sh > 0.09 ? icon(BUDGET_ICONS[k], 13) : ''}</div>` : '';
    }).join('')}</div>`;
    html += slider('tax_rate', `${icon('coin', 14)} Taxes (% of GDP)`, draft.tax_rate * 100, 5, 25, 0.5, `${num(draft.tax_rate * 100, 1)}%`);
    html += slider('spending_ratio', `${icon('money', 14)} Spend vs income`, draft.spending_ratio * 100, 50, adviser ? 100 : 200, 1,
        `${num(draft.spending_ratio * 100)}%`);
    if (adviser) html += '<div class="note">The foreign financial adviser forbids deficits.</div>';
    html += budgetProjection(draft, b);
    html += `<details class="more" id="budget-shares"${budgetShares.open ? ' open' : ''}><summary>Fine-tune the split</summary>`;
    for (const [k, label] of BUDGET_LINES) {
        const share = draft.shares[k] / total;
        html += slider('share-' + k, `<span class="swatch" style="background:${BUDGET_COLOURS[k]}"></span>${label}`, draft.shares[k] * 100, 0, 80, 1,
            `${num(share * 100)}% · ${num(spending * share, 1)}`);
    }
    html += '<div class="note">Deficits are covered from the treasury, then by printing money (inflation).</div></details>';
    html += `<div class="budget-buttons">
        <button id="btn-budget-apply" class="ok" ${budgetDraft ? '' : 'disabled'}>Apply budget</button>
        <button id="btn-budget-reset" ${budgetDraft ? '' : 'disabled'}>Reset</button></div>`;
    $('budget-form').innerHTML = loc(html);

    $('budget-shares').ontoggle = () => { budgetShares.open = $('budget-shares').open; };
    const onInput = (key, value) => {
        budgetDraft = budgetDraft ?? JSON.parse(JSON.stringify(state.nations[me()].budget));
        if (key === 'tax_rate' || key === 'spending_ratio') budgetDraft[key] = value / 100;
        else budgetDraft.shares[key.slice(6)] = value / 100;
        renderBudgetForm(state.nations[me()].budget);
    };
    $('budget-form').querySelectorAll('input[type=range]').forEach((el) => {
        el.oninput = () => onInput(el.dataset.key, parseFloat(el.value));
    });
    $('budget-form').querySelectorAll('[data-preset]').forEach((el) => el.onclick = () => {
        budgetDraft = budgetDraft ?? JSON.parse(JSON.stringify(state.nations[me()].budget));
        Object.assign(budgetDraft.shares, BUDGET_PRESETS[+el.dataset.preset][2]);
        renderBudgetForm(state.nations[me()].budget);
    });
    $('btn-budget-apply').onclick = async () => {
        const draftCopy = budgetDraft;
        budgetDraft = null;
        if (!(await act('/budget', draftCopy))) budgetDraft = draftCopy;
        render();
    };
    $('btn-budget-reset').onclick = () => { budgetDraft = null; render(); };
}
const budgetShares = { open: false };

// budgetProjection estimates next month's balance under the draft budget.

// budgetProjection estimates next month's balance under the draft budget.
function budgetProjection(draft, b) {
    const r = state.last_budget;
    const p = state.nations[me()];
    const revenue = (r.revenue || 0) + (r.tax_revenue || 0) * (draft.tax_rate / Math.max(b.tax_rate, 0.01) - 1);
    const spending = Math.max(0, revenue) * draft.spending_ratio;
    const balance = revenue - spending - (r.projects || 0) - (r.debt_service || 0);
    const months = balance < 0 ? (p.treasury || 0) / -balance : Infinity;
    let cls, text;
    if (balance >= 0) { cls = 'good'; text = `Surplus ${num(balance, 1)} mln a month`; }
    else if (months >= 12) { cls = 'warn'; text = `Deficit ${num(-balance, 1)} mln a month · the treasury lasts over a year`; }
    else if (months >= 1) { cls = 'bad'; text = `Deficit ${num(-balance, 1)} mln a month · treasury empty in ${num(months)} months, then printing`; }
    else { cls = 'bad'; text = `Deficit ${num(-balance, 1)} mln a month will be printed · inflation rises`; }
    return `<div class="projection ${cls}" title="Next month, with province projects and debt service">${icon(balance >= 0 ? 'growth' : 'thermo', 15)} ${text}</div>`;
}

function slider(key, label, value, min, max, step, shown) {
    return `<div class="slider-row"><div class="head"><span>${label}</span><span>${shown}</span></div>
        <input type="range" data-key="${key}" min="${min}" max="${max}" step="${step}" value="${value}"></div>`;
}

function renderBudgetReport() {
    const r = state.last_budget;
    const income = (r.tax_revenue || 0) + Math.max(0, r.raw_trade || 0);
    const costs = [
        ['Spending', r.spending, '#b98a3e'],
        ['Debt service', r.debt_service, '#9b4a3c'],
        ['Projects', r.projects || 0, '#6f8a4a'],
        ['Tariffs & concessions', (r.customs_loss || 0) + (r.concession_cost || 0) + Math.max(0, -(r.raw_trade || 0)), '#8a8070'],
    ].filter(([, v]) => v > 0.05);
    const outgo = costs.reduce((s, [, v]) => s + v, 0);
    const scale = Math.max(income, outgo, 1);
    const balance = r.balance || 0;
    let html = `<div class="flow"><div class="flow-row"><span class="l">${icon('coin', 14)} In</span><span class="track"><i style="width:${income / scale * 100}%;background:#6fae5b"></i></span><span class="v">${num(income)}</span></div>
        <div class="flow-row"><span class="l">${icon('money', 14)} Out</span><span class="track">${costs.map(([l, v, c]) =>
            `<i style="width:${v / scale * 100}%;background:${c}" title="${l}: ${num(v, 1)}"></i>`).join('')}</span><span class="v">${num(outgo)}</span></div>
        <div class="flow-total ${balance < -0.05 ? 'bad' : 'good'}">${balance < -0.05 ? 'Deficit' : 'Surplus'} <b>${num(Math.abs(balance), 1)}</b> mln zł
            ${r.printed > 0.05 ? `<span class="bad"> · ${num(r.printed, 1)} printed</span>` : ''}</div></div>`;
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
    html += `<details class="more"><summary>The whole account (mln zł a month)</summary><table class="kv">${rows.map(([k, v]) =>
        `<tr><td>${k}</td><td class="${v < -0.05 ? 'neg' : ''}">${num(Math.abs(v) < 0.05 ? 0 : v, 1)}</td></tr>`).join('')}</table></details>`;
    $('budget-report').innerHTML = '';
    let box = $('budget-visual');
    if (!box) {
        box = document.createElement('div');
        box.id = 'budget-visual';
        $('budget-report').before(box);
    }
    box.innerHTML = html;
}

function renderOffers() {
    const offers = state.proposals || [];
    if (!offers.length) {
        $('offers').innerHTML = loc(`<div class="no-offers">${icon('scroll', 14)} No offers waiting. Lenders and partners approach Poland from time to time; you can also ask below.</div>`);
        return;
    }
    $('offers').innerHTML = `<div class="offers">${offers.map((o) => {
        const left = o.expires_turn - state.turn;
        return `<div class="offer-card"><div class="oc-ic">${icon(DEAL_ICONS[o.type] || 'scroll', 26)}</div>
        <div class="oc-main"><div class="row"><span class="title">${esc(nationName(o.partner))}</span>
            <span class="tag">${o.kind === 'counter' ? 'counter-offer' : 'offer'} · ${DEAL_NAMES[o.type] || o.type}</span>
            <span class="tag ${left <= 1 ? 'bad' : ''}" title="${esc(o.message)}">${left} mo left</span></div>
            ${termChips(o.type, o.terms)}<div class="note">${esc(o.message)}</div></div>
        <div class="oc-btns"><button class="ok" data-accept="${o.id}">✓ Accept</button><button class="small danger" data-decline="${o.id}">Decline</button></div></div>`;
    }).join('')}</div>`;
    $('offers').querySelectorAll('[data-accept]').forEach((b) => b.onclick = () => act('/respond', { id: b.dataset.accept, accept: true }));
    $('offers').querySelectorAll('[data-decline]').forEach((b) => b.onclick = () => act('/respond', { id: b.dataset.decline, accept: false }));
}

function renderAgreements() {
    const all = state.agreements || [];
    const active = all.filter((a) => a.status !== 'completed' && a.status !== 'cancelled');
    const done = all.filter((a) => !active.includes(a));
    if (!all.length) { $('agreements').innerHTML = '<div class="muted">None yet.</div>'; return; }
    const isDebt = (a) => a.type === 'loan' || (a.type === 'arms' && a.terms.duration_months > 0);
    const totalDebt = active.filter(isDebt).reduce((s, a) => s + a.outstanding, 0);
    const totalPay = active.filter((a) => isDebt(a) && a.status === 'active').reduce((s, a) => s + (a.last_payment || 0), 0);
    const card = (a) => {
        const on = a.status === 'active';
        const debt = isDebt(a);
        let bar, figs, actions = '';
        if (debt) {
            const paid = a.terms.amount ? Math.max(0, Math.min(1, 1 - a.outstanding / a.terms.amount)) : 0;
            bar = `<span class="track" title="Repaid ${pct(paid, 0)}"><i style="width:${paid * 100}%"></i></span>`;
            figs = `<span title="Still owed">${icon('debt', 12)} <b>${num(a.outstanding)}</b> owed</span>${on ? `<span title="Paid last month">${icon('money', 12)} ${num(a.last_payment, 1)}/mo</span>` : ''}`;
            if (on) actions = `<button class="small" data-repay="${a.id}" ${state.nations[me()].treasury >= a.outstanding ? '' : 'disabled'} title="Repay it all now: ${num(a.outstanding)} mln zł">Repay</button>
                <button class="small danger" data-cancel="${a.id}" title="Stop paying: a default">Suspend</button>`;
        } else {
            const total = a.terms.duration_months || 1, left = Math.max(0, total - a.months_elapsed);
            bar = `<span class="track" title="${left} months left"><i style="width:${Math.min(1, a.months_elapsed / total) * 100}%"></i></span>`;
            figs = `<span>${icon('scroll', 12)} ${left} mo left</span>`;
            if (on) actions = `<button class="small danger" data-cancel="${a.id}">${a.type === 'trade' ? 'Denounce' : 'Nationalise'}</button>`;
        }
        return `<div class="deal-card ${on ? '' : 'off'} ${a.missed_in_a_row ? 'missed' : ''}">
            <div class="dc-ic">${icon(DEAL_ICONS[a.type] || 'scroll', 20)}</div>
            <div class="dc-main"><div class="row"><b>${esc(a.name)}</b><span class="muted">${esc(a.signed_date)}</span>
              ${a.status !== 'active' ? `<span class="tag">${esc(a.status)}</span>` : ''}${a.missed_in_a_row ? `<span class="tag bad">${a.missed_in_a_row} missed</span>` : ''}</div>
              ${termChips(a.type, a.terms)}${bar}<div class="dc-figs">${figs}</div></div>
            <div class="dc-btns">${actions}</div></div>`;
    };
    $('agreements').innerHTML = `${totalDebt > 0 ? `<div class="chips"><span class="chip">${icon('debt', 14)}<span>Owed abroad</span><b>${num(totalDebt)} mln</b></span>
        <span class="chip">${icon('money', 14)}<span>Instalments</span><b>${num(totalPay, 1)}/mo</b></span></div>` : ''}
        <div class="deals">${active.map(card).join('') || '<div class="muted">No agreement in force.</div>'}</div>
        ${done.length ? `<details class="more"><summary>Finished (${done.length})</summary><div class="deals">${done.map(card).join('')}</div></details>` : ''}`;
    $('agreements').querySelectorAll('[data-repay]').forEach((b) => b.onclick = () => act('/agreement/repay', { id: b.dataset.repay }));
    $('agreements').querySelectorAll('[data-cancel]').forEach((b) => b.onclick = () => {
        if (confirm('Are you sure? This will damage relations (and suspending a loan is a default).')) act('/agreement/cancel', { id: b.dataset.cancel });
    });
}

// renderLenders: the capital markets as cards to pick a lender from.

function renderLenders() {
    const sel = $('p-partner')?.value;
    const cards = state.derived.lenders.map((l) => {
        const n = state.nations[l.id];
        const used = l.limit ? Math.min(1, l.exposure / l.limit) : 1;
        const tip = `${l.name}: relations ${num(n.relations)}; lends up to ${num(l.limit)} mln zł, we owe ${num(l.exposure)}.` +
            (l.condition ? ` For loans above ${num(l.condition_above)} it asks: ${state.derived.conditions[l.condition].name}.` : '') +
            ((l.sectors || []).length ? ` Would invest in: ${l.sectors.map((s) => state.derived.sectors[s]).join(', ')}.` : '');
        return `<button class="lender ${l.id === sel ? 'on' : ''} ${l.free <= 0 ? 'full' : ''}" data-lender="${l.id}" title="${esc(tip)}">
            <span class="ln-name">${esc(nationName(l.id))}</span>
            <span class="ln-rate">${num(l.indicative_rate * 100, 2)}%</span>
            <span class="track"><i style="width:${(1 - used) * 100}%"></i></span>
            <span class="ln-free">${l.free > 0 ? `${num(l.free)} mln free` : 'no more credit'}</span>
            ${l.condition ? `<span class="ln-cond">${icon('scroll', 11)} conditions above ${num(l.condition_above)}</span>` : ''}</button>`;
    }).join('');
    $('lenders').innerHTML = `<div class="lender-head">${icon('coin', 14)} Lenders ${helpTip('The rate is indicative: for 100 mln zł over 15 years without conditions. It depends on our credit rating, relations, the lender\'s interest in us and the conditions we offer. The bar is the credit still free. Lending dries up in a depression. Click a lender to ask it.')}</div>
        <div class="lenders">${cards}</div>`;
    $('lenders').querySelectorAll('[data-lender]').forEach((b) => b.onclick = () => {
        $('p-partner').value = b.dataset.lender;
        if ($('p-type').value === 'trade') $('p-type').value = 'loan';
        $('p-partner').onchange();
    });
}

function buildProposeForm() {
    // The static sections of the tab: icons once, and their open state.
    document.querySelectorAll('#tab-agreements summary[data-ic]').forEach((s) => { s.insertAdjacentHTML('afterbegin', icon(s.dataset.ic, 17)); s.removeAttribute('data-ic'); });
    bindSections($('tab-agreements'));
    const partners = state.nation_order.filter((id) => id !== me());
    const condBoxes = Object.values(state.derived.conditions).map((c) =>
        `<label class="cond-toggle" title="${esc(c.description)}"><input type="checkbox" name="cond" value="${c.id}"> ${esc(c.name)}</label>`).join('');
    const field = (cls, ic, label, input) => `<label class="pf ${cls}">${icon(ic, 13)}<span>${label}</span>${input}</label>`;
    $('propose-form').innerHTML = `<div class="pf-top">
        <label class="pf">${icon('flag', 13)}<span>Partner</span><select id="p-partner">${partners.map((id) => `<option value="${id}">${esc(nationName(id))}</option>`).join('')}</select></label>
        <input type="hidden" id="p-type" value="loan">
        <div class="switch pf-type">${['loan', 'trade', 'concession'].map((t) => `<button data-ptype="${t}">${icon(DEAL_ICONS[t], 14)} ${DEAL_NAMES[t]}</button>`).join('')}</div></div>
        <div class="f-presets preset-row">
            <button class="small preset" data-loan="150,5,0" title="150 mln zł over 5 years, repaid from the first month: cheap overall, heavy instalments">${icon('coin', 14)} Quick cash</button>
            <button class="small preset" data-loan="300,15,12" title="300 mln zł over 15 years with a year of interest only">${icon('scroll', 14)} Standard</button>
            <button class="small preset" data-loan="500,25,24" title="500 mln zł over 25 years with two years of interest only: light instalments, more interest in all">${icon('anchor', 14)} Long and patient</button></div>
        <div class="pf-fields">
          ${field('f-amount', 'coin', 'Amount, mln zł', '<input id="p-amount" type="number" value="200" min="10" step="10">')}
          ${field('f-rate', 'growth', '<span class="f-rate-l">Interest % a year</span>', '<input id="p-rate" type="number" value="7" min="0" max="30" step="0.25">')}
          ${field('', 'scroll', 'Years', '<input id="p-years" type="number" value="15" min="1" max="40">')}
          ${field('f-grace', 'star', 'Grace, months', '<input id="p-grace" type="number" value="12" min="0" max="60">')}
          ${field('f-tariff hidden', 'anchor', 'Tariff cut %', '<input id="p-tariff" type="number" value="20" min="5" max="50" step="5">')}
          ${field('f-sector hidden', 'factory', 'Sector', `<select id="p-sector">${Object.entries(state.derived.sectors).map(([k, v]) => `<option value="${k}">${esc(v)}</option>`).join('')}</select>`)}
        </div>
        <div id="p-preview" class="projection"></div>
        <div class="pf-conds"><span class="note">Conditions we offer (each lowers the rate):</span> ${condBoxes}</div>
        <div class="pf-go"><button id="btn-propose" class="primary">${icon('scroll', 14)} Propose</button><span id="p-hint" class="talks"></span></div>`;
    const preview = () => {
        const t = $('p-type').value;
        const P = parseFloat($('p-amount').value) || 0, rate = (parseFloat($('p-rate').value) || 0) / 100;
        const months = Math.round((parseFloat($('p-years').value) || 0) * 12), grace = Math.min(months, parseInt($('p-grace').value, 10) || 0);
        let s = '';
        if (t === 'loan' && P > 0 && months > 0) {
            const r = rate / 12, n = months - grace;
            const pay = n <= 0 ? 0 : r ? (P * r) / (1 - Math.pow(1 + r, -n)) : P / n;
            const total = P * r * grace + pay * n - P;
            s = `${icon('money', 15)} ${grace ? `<b>${num(P * r, 1)}</b>/mo interest only for ${grace} months, then ` : ''}<b>${num(pay, 1)}</b>/mo for ${num(n / 12, 1)} years
                · <span title="Interest paid over the whole loan">${num(total)} mln interest in all</span>`;
        } else if (t === 'trade') {
            s = `${icon('anchor', 15)} Both sides cut tariffs by ${num(parseFloat($('p-tariff').value) || 0)}%: more exports, less customs revenue.`;
        } else if (t === 'concession' && P > 0) {
            s = `${icon('factory', 15)} The investor puts in <b>${num(P)}</b> mln and takes ${num(rate * 100, 1)}% of it a year (${num(P * rate / 12, 1)}/mo) for ${num(months / 12)} years.`;
        }
        $('p-preview').innerHTML = s;
        $('p-preview').classList.toggle('hidden', !s);
    };
    const sync = () => {
        const t = $('p-type').value;
        document.querySelectorAll('.f-amount,.f-rate').forEach((e) => e.classList.toggle('hidden', t === 'trade'));
        document.querySelector('.f-grace').classList.toggle('hidden', t !== 'loan');
        document.querySelector('.f-presets').classList.toggle('hidden', t !== 'loan');
        document.querySelector('.f-tariff').classList.toggle('hidden', t !== 'trade');
        document.querySelector('.f-sector').classList.toggle('hidden', t !== 'concession');
        document.querySelector('.f-rate-l').textContent = t === 'concession' ? 'Revenue share % a year' : 'Interest % a year';
        document.querySelectorAll('[data-ptype]').forEach((b) => b.classList.toggle('on', b.dataset.ptype === t));
        document.querySelectorAll('[data-lender]').forEach((b) => b.classList.toggle('on', b.dataset.lender === $('p-partner').value));
        const left = state.negotiations?.[$('p-partner').value] ?? 0;
        $('p-hint').innerHTML = `Talks this month ${[0, 1, 2].map((i) => `<i class="${i < left ? 'used' : ''}"></i>`).join('')}`;
        $('p-hint').title = `${left} of 3 rounds of talks with this partner used this month`;
        preview();
    };
    $('propose-form').querySelectorAll('[data-ptype]').forEach((b) => b.onclick = () => { $('p-type').value = b.dataset.ptype; sync(); });
    $('propose-form').querySelectorAll('[data-loan]').forEach((b) => b.onclick = () => {
        const [amount, years, grace] = b.dataset.loan.split(',');
        $('p-amount').value = amount;
        $('p-years').value = years;
        $('p-grace').value = grace;
        // Ask for about what the lender indicates; asking less is a gamble.
        const l = state.derived.lenders.find((x) => x.id === $('p-partner').value);
        if (l) $('p-rate').value = (Math.ceil(l.indicative_rate * 400) / 4).toFixed(2);
        $('propose-form').querySelectorAll('[data-loan]').forEach((x) => x.classList.toggle('on', x === b));
        preview();
    });
    $('propose-form').querySelectorAll('.pf-fields input').forEach((e) => e.oninput = preview);
    $('p-type').onchange = sync;
    $('p-partner').onchange = sync;
    const first = state.derived.lenders.find((l) => l.free > 0) || state.derived.lenders[0];
    if (first) $('p-partner').value = first.id;
    for (const id of ['p-amount', 'p-rate', 'p-years', 'p-grace', 'p-tariff']) $(id).onchange = preview;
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
    // The strongest armies of the world next to ours.
    const others = Object.keys(state.nations).filter((id) => id !== me() && state.nations[id].military_stock > 0)
        .sort((a, b) => state.nations[b].military_stock - state.nations[a].military_stock).slice(0, 5);
    let html = `<div class="card mil-head"><div class="mil-power"><span class="big">${short(m.power)}</span><span class="label">our strength</span></div>
        ${strengthBars([me(), ...others])}</div>
        <div class="chips mil-chips">
          <span class="chip" title="Military budget last month">${icon('coin', 14)}<span>Budget</span><b>${num(state.last_budget.lines.military, 1)}</b></span>
          <span class="chip ${m.free < 0 ? 'bad' : ''}" title="Upkeep of the formations">${icon('money', 14)}<span>Upkeep</span><b>${num(m.upkeep, 1)}</b></span>
          <span class="chip ${m.free < 0 ? 'bad' : 'good'}" title="Left for training and production after upkeep">${icon('factory', 14)}<span>Free</span><b>${num(m.free, 1)}</b></span>
          <span class="chip" title="Trained reservists, millions: they count much more once mobilised">${icon('people', 14)}<span>Reserves</span><b>${num(m.reserves, 2)} mln</b></span>
          <span class="chip" title="Spare equipment, mln zł: it replaces war losses">${icon('helmet', 14)}<span>Spares</span><b>${short(m.stockpile)}</b></span>
        </div>
        ${m.free < 0 ? `<div class="projection bad">${icon('thermo', 15)} Upkeep exceeds the military budget: formations are being disbanded.</div>` : ''}`;

    if (state.tech.researched.nuclear_weapon) {
        const bombers = m.units.bomber || 0;
        html += `<div class="card nuke"><div class="row"><div>${icon('atom', 18)} <b>Atomic bombs ready: ${m.nukes || 0}</b>
            · bombers to carry them: ${num(bombers, bombers % 1 ? 1 : 0)}${helpTip('Paid from the treasury. A bomb is dropped from the War tab on an enemy army or capital, carried by a bomber squadron. The bomb also deters: a nuclear power is rarely attacked.')}</div>
            <div>${m.nuke_build ? `<span class="muted">Next bomb in ${m.nuke_build} month(s)</span>` :
            `<button id="btn-nuke-build" class="small">Build an atomic bomb · 300 mln zł, 6 months</button>`}</div></div>
            ${bombers < 1 ? '<div class="note neg">Without a bomber squadron a bomb cannot be delivered.</div>' : ''}</div>`;
    }

    // Doctrine: three cards; training as a slider.
    const doc = militaryDraft.doctrine ?? m.doctrine;
    const training = militaryDraft.training ?? Math.round(m.training_share * 100);
    let body = `<div class="doc-cards">${Object.entries(d.doctrines).map(([k, v]) => `<button class="doc-card ${k === doc ? 'on' : ''}" data-doctrine="${k}" title="${esc(v.description)}">
        ${Art.has('doctrines', k) ? `<img loading="lazy" src="${Art.url('doctrines', k)}" alt="">` : ''}<b>${esc(v.name)}</b><span>${esc(v.description)}</span></button>`).join('')}</div>
        <input type="hidden" id="m-doctrine" value="${doc}">
        <div class="doc-train">${slider('m-training', `${icon('people', 14)} Training (share of the free money)`, training, 0, 100, 5, `${training}%`).replace('data-key="m-training"', 'id="m-training" data-key="m-training"')}
        <button id="m-policy" class="${militaryDraft.doctrine !== undefined || militaryDraft.training !== undefined ? 'ok' : ''}">Apply</button></div>
        ${m.doctrine_months > 0 ? `<div class="note">Adapting to the doctrine: ${m.doctrine_months} months left (−10%).</div>` : ''}`;
    html += section('doctrine', 'Doctrine & training', 'stability', body, false, 'A change of doctrine takes months of adaptation, at −10%. Training spends part of the money left after upkeep on reservists.');

    // Forces: a card per formation that can be built; the rest in one line.
    const open = [], later = [];
    for (const u of d.unit_types) {
        const locked = u.requires && !state.tech.researched[u.requires];
        (locked && !(m.units[u.id] >= 0.05) ? later : open).push(u);
    }
    body = `<div class="unit-grid">${open.map((u) => {
        const n = m.units[u.id] || 0;
        const q = d.unit_quality[u.id];
        const locked = u.requires && !state.tech.researched[u.requires];
        const bonus = u.tech_bonus && !state.tech.researched[u.tech_bonus] ? d.techs.find((t) => t.id === u.tech_bonus)?.name : '';
        return `<div class="unit-card ${n >= 0.05 ? 'has' : ''}" title="${esc(u.name)}: power ${num(n * u.power * q)} · cost ${num(u.cost)} mln zł · upkeep ${num(u.upkeep, 1)} a month${bonus ? ` · +30% with ${bonus}` : ''}">
            ${unitPic(u, 64)}<div class="uc-name">${esc(u.name)}</div>
            <div class="uc-count">${num(n, n % 1 ? 1 : 0)}</div>
            <div class="uc-q" title="Quality ${num(q * 100)}%"><span class="track"><i style="width:${Math.min(1, q / 2.5) * 100}%"></i></span><span>${num(q * 100)}%</span></div>
            <div class="uc-btns">${locked ? '' : `<button class="small" data-build="${u.id}" data-n="1">+1</button><button class="small" data-build="${u.id}" data-n="5">+5</button>`}
            ${n >= 1 ? `<button class="small danger" data-disband="${u.id}">−1</button>` : ''}</div></div>`;
    }).join('')}</div>`;
    if (later.length) body += `<div class="note later">${icon('flask', 14)} Not yet: ${later.map((u) => `${esc(u.name)} <span class="muted">(${esc(d.techs.find((t) => t.id === u.requires)?.name)})</span>`).join(', ')}</div>`;
    html += section('forces', 'Forces', 'helmet', body, true, 'Count, quality (training, equipment, technology) and buttons to order more. Hover a card for its power, cost and upkeep.');

    const air = renderAir().replace(/<h3>.*?<\/h3>/, '');
    if (air) html += section('air', 'Air force', 'plane', air, false);
    const navy = renderNavy().replace(/<h3>.*?<\/h3>/, '');
    if (navy) html += section('navy', 'Navy', 'anchor', navy, false);

    const ind = state.industry || {};
    body = m.queue.length ? `<div class="queue">${m.queue.map((o, i) => {
        const u = d.unit_types.find((x) => x.id === o.unit);
        return `<div class="q-item" title="${esc(u.name)}: ${num(o.progress)} of ${num(u.cost)} mln zł">${unitPic(u, 36)}<span class="q-name">${i + 1}. ${esc(u.name)}</span>
            <span class="track"><i style="width:${(o.progress / u.cost) * 100}%"></i></span><button class="small danger" data-dequeue="${i}">✕</button></div>`;
    }).join('')}</div>` : '<div class="muted">Empty: free money buys spare equipment.</div>';
    html += section('queue', `Production queue (${m.queue.length})`, 'factory', body, true,
        `Domestic capacity a month: ${Object.entries(BRANCH_NAMES).map(([b, name]) => `${name.toLowerCase()} ${num(ind.capacity?.[b] || 0)}`).join(', ')} mln zł. What the factories cannot make is bought abroad at +40%${ind.import_access < 1 ? ', now limited by the blockade' : ''}.`);

    body = armsMarket();
    html += section('arms', 'Buy abroad', 'globe', body, !!armsOrder, 'Prices in mln zł a formation, paid in cash or on credit (an arms loan). A licence gives 70% of a technology at once. The number by the seller is its relations with us.');

    const tab = $('tab-military');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    bindSections(tab);

    $('btn-nuke-build') && ($('btn-nuke-build').onclick = () => act('/military/nuke', {}));
    tab.querySelectorAll('[data-doctrine]').forEach((b) => b.onclick = () => { militaryDraft.doctrine = b.dataset.doctrine; renderMilitary(); });
    $('m-training').oninput = (e) => {
        militaryDraft.training = +e.target.value;
        e.target.closest('.slider-row').querySelector('.head span:last-child').textContent = `${e.target.value}%`;
        $('m-policy').classList.add('ok');
    };
    $('m-policy').onclick = async () => {
        const body = { doctrine: $('m-doctrine').value, training: (parseFloat($('m-training').value) || 0) / 100 };
        militaryDraft.doctrine = militaryDraft.training = undefined;
        await act('/military/policy', body);
    };
    tab.querySelectorAll('[data-build]').forEach((b) => b.onclick = () => act('/military/queue', { unit: b.dataset.build, count: parseInt(b.dataset.n, 10) }));
    tab.querySelectorAll('[data-disband]').forEach((b) => b.onclick = () => confirm('Disband one formation? Its soldiers go to the reserve.') &&
        act('/military/disband', { unit: b.dataset.disband, count: 1 }));
    tab.querySelectorAll('[data-dequeue]').forEach((b) => b.onclick = () => act('/military/dequeue', { index: parseInt(b.dataset.dequeue, 10) }));
    bindNavy(tab);
    tab.querySelectorAll('[data-air]').forEach((b) => b.onclick = () => {
        const air = { fighters: state.air?.fighters || 'front', bombers: state.air?.bombers || 'support', target: state.air?.target || '' };
        air[b.dataset.air] = b.dataset.airValue;
        act('/air/missions', air);
    });
    bindArms(tab);
}
const militaryDraft = {};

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
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    const gov = pol.government.length ? pol.government.map((id) => `<span class="swatch" style="background:${party(id).color}"></span>${esc(party(id).name)}`).join(' + ')
        : '<span class="neg">Non-party cabinet of experts</span>';
    const meter = (ic, label, v, max, cls, tip) => `<div class="pol-meter ${cls}" title="${esc(tip)}">${icon(ic, 18)}<div><div class="pm-v">${v}</div>
        <span class="track"><i style="width:${Math.max(0, Math.min(1, max))*100}%"></i></span><div class="pm-l">${label}</div></div></div>`;
    let html = `<div class="card pol-head"><div><div class="pol-regime">${esc(REGIME_NAMES[pol.regime])}</div>
        <div class="pol-gov">${gov}</div>
        <div class="note">${pol.regime === 'dictatorship' ? 'No elections' : `Next election: ${months[pol.next_election.month - 1]} ${pol.next_election.year}`}</div></div>
        <div class="pol-meters">
          ${meter('stability', 'Legitimacy', num(pol.legitimacy), pol.legitimacy / 100, pol.legitimacy < 35 ? 'bad' : pol.legitimacy < 55 ? 'warn' : 'good', 'How far people accept the government\'s right to rule.')}
          ${meter('helmet', 'Army loyalty', num(pol.army_loyalty), pol.army_loyalty / 100, pol.army_loyalty < 40 ? 'bad' : pol.army_loyalty < 60 ? 'warn' : 'good', 'A disloyal army can make a coup when stability falls below 22.')}
          ${meter('thermo', 'Unrest', pct(pol.unrest), pol.unrest * 5, pol.unrest > 0.01 ? 'bad' : 'good', 'Taxes lost in disloyal provinces.')}
          ${meter('chain', 'Coalition patience', `${pol.patience}/6`, pol.patience / 6, pol.patience <= 2 ? 'bad' : 'good', 'Months the coalition still tolerates broken demands; at zero the government falls.')}
        </div></div>`;

    // Parliament: seats as a hemicycle; support on hover.
    const shares = pol.seats || pol.support;
    let body = `<div class="parliament">${hemicycle(d.parties, shares)}<div class="party-legend">${d.parties.filter((x) => (pol.support[x.id] || 0) > 0.003 || (shares[x.id] || 0) > 0.003).map((x) =>
        `<div class="pl-row ${pol.government.includes(x.id) ? 'gov' : ''}" title="${esc(x.description)}"><span class="swatch" style="background:${x.color}"></span>
            <span class="pl-name">${esc(x.name)}${pol.government.includes(x.id) ? ' <span class="tag cond">govt</span>' : ''}</span>
            <span class="pl-v" title="Seats">${pol.seats ? pct(pol.seats[x.id] || 0, 0) : '—'}</span><span class="pl-s" title="Support today">${pct(pol.support[x.id], 0)}</span></div>`).join('')}
        <div class="note">${pol.seats ? `Seats after the ${esc(pol.last_election)} election · support today on the right` : 'Support today'}</div></div></div>`;
    html += section('parliament', 'Parliament', 'stability', body, true, 'Hover a party for its programme.');

    body = d.demands.length ? `<div class="chips">${d.demands.map((x) => `<span class="chip ${x.met ? 'good' : 'bad'}"><b>${x.met ? '✓' : '✗'}</b><span>${esc(party(x.party).name)}: ${esc(x.text)}</span></span>`).join('')}</div>`
        : '<div class="muted">No coalition to satisfy.</div>';
    html += section('demands', 'Coalition demands', 'scroll', body, true, 'Each broken demand costs stability every month and wears down the coalition\'s patience. When it runs out the government falls.');

    body = '<div class="policies">';
    for (const [key, [label, names]] of Object.entries(POLICY_LABELS)) {
        body += `<div class="policy"><div class="po-l">${label}</div><div class="switch">${d.policy_options[key].map((v) =>
            `<button class="${pol.policies[key] === v ? 'on' : ''}" data-policy="${key}" data-value="${v}" title="${esc(names[v])}">${esc(names[v].split(' (')[0])}</button>`).join('')}</div></div>`;
    }
    body += '</div>';
    html += section('policies', 'Policies', 'scroll', body, true, 'Policies move party support and the loyalty of the provinces.');

    body = `<div class="budget-buttons">
        ${pol.regime !== 'dictatorship' ? '<button data-pact="early_election">Dissolve parliament</button>' : ''}
        ${pol.regime === 'democracy' ? '<button data-pact="authoritarian" title="Needs army loyalty ≥ 50">Strengthen the executive</button>' : ''}
        ${pol.regime !== 'dictatorship' ? '<button class="danger" data-pact="rule_by_decree" title="Needs army loyalty ≥ 60">Rule by decree</button>' : ''}
        ${pol.regime !== 'democracy' ? '<button class="ok" data-pact="restore_democracy">Restore democracy</button>' : ''}</div>`;
    html += section('regime', 'Regime', 'stability', body, false, 'A coup becomes possible when stability falls below 22 and the army is disloyal.');

    const provs = [...state.provinces].filter((p) => !p.ceded).sort((a, b) => a.loyalty - b.loyalty);
    const disloyal = provs.filter((p) => p.loyalty < 40).length;
    body = `<div class="loyalty">${provs.map((p) => `<div class="eco-bar ${p.loyalty < 40 ? 'bad' : p.loyalty < 60 ? 'warn' : 'good'}" title="${esc(p.name)}: loyalty ${num(p.loyalty)}${Object.keys(p.minorities || {}).length ? ' · minorities ' + Object.entries(p.minorities).map(([k, v]) => `${k} ${pct(v, 0)}`).join(', ') : ''}">
        ${icon('flag', 14)}<span class="l">${esc(p.name)}</span><span class="track"><i style="width:${p.loyalty}%"></i></span><span class="v">${num(p.loyalty)}</span></div>`).join('')}</div>`;
    html += section('loyalty', `Loyalty of the provinces${disloyal ? ` (${disloyal} disloyal)` : ''}`, 'flag', body, disloyal > 0, 'Below 40 a province is disloyal and its taxes are lost. Hover for its minorities.');

    const tab = $('tab-politics');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    bindSections(tab);
    tab.querySelectorAll('[data-policy]').forEach((b) => b.onclick = () => !b.classList.contains('on') && act('/politics/policy', { key: b.dataset.policy, value: b.dataset.value }));
    tab.querySelectorAll('[data-pact]').forEach((b) => b.onclick = () => confirm(`${b.textContent}?`) && act('/politics/action', { action: b.dataset.pact }));
}

// hemicycle: a parliament of 100 seats in five arcs, parties left to right.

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
    let html = `<div class="chips ind-chips">
        <span class="chip ${trade >= 0 ? 'good' : 'bad'}" title="Raw-material trade: ${num(ind.trade, 1)} mln zł a month; ${trade >= 0 ? '+' : ''}${num(trade, 1)} against 1921, in the budget">${icon('anchor', 14)}<span>Trade</span><b>${trade >= 0 ? '+' : ''}${num(trade, 1)}</b></span>
        <span class="chip ${ind.import_access < 1 ? 'bad' : 'good'}" title="How much of what we lack can be imported (wartime blockades close the sea)">${icon('globe', 14)}<span>Imports</span><b>${pct(ind.import_access, 0)}</b></span>
        <span class="chip ${ind.fuel_factor < 0.995 ? 'bad' : 'good'}" title="Fuel for tanks and aircraft: a shortage grounds them">${icon('tank', 14)}<span>Fuel for the army</span><b>${pct(ind.fuel_factor, 0)}</b></span>
        <span class="chip ${ind.shortage > 0.005 ? 'bad' : 'good'}" title="Factories idle for lack of inputs">${icon('factory', 14)}<span>Idle for lack of inputs</span><b>${pct(ind.shortage, 0)}</b></span>
        ${helpTip('Mines and wells extract what a province has; power plants, steelworks and refineries turn it into power, steel and fuel for factories and armament works. In peacetime shortages are imported and surpluses exported. In wartime the sea is closed: only friendly neighbours can supply, plants in occupied provinces stop, and a fuel shortage grounds tanks and aircraft. Build plants from a province\'s panel on the map.')}</div>`;

    // Goods: a tile each, with supply against demand.
    let body = `<div class="goods">${d.goods.map((g) => {
        const s = ind.goods[g.id];
        const art = GOOD_ART[g.id] || g.id;
        const pic = Art.has('goods', art) ? `<img loading="lazy" src="${Art.url('goods', art)}" alt="">` : icon('factory', 30);
        const short_ = s.satisfied < 0.999;
        return `<div class="good-tile ${short_ ? 'short' : ''}" title="${esc(g.name)}: produced ${num(s.production, 1)}, needed ${num(s.demand, 1)}${s.imports > 0.05 ? `, imported ${num(s.imports, 1)}` : ''}${s.exports > 0.05 ? `, exported ${num(s.exports, 1)}` : ''}${g.price ? ` · price ${num(g.price, 1)}` : ' · not traded'}${g.id === 'fuel' && s.military_use ? ` · the army uses ${num(s.military_use, 1)}` : ''}">
            ${pic}<div class="g-name">${esc(g.name)}</div>
            <div class="g-flow"><b>${num(s.production)}</b><span>/ ${num(s.demand)}</span></div>
            <span class="track"><i style="width:${Math.min(1, s.satisfied) * 100}%"></i></span>
            <div class="g-sup">${pct(s.satisfied, 0)} supplied${s.imports > 0.05 ? ` · ${icon('anchor', 11)} in` : ''}${s.exports > 0.05 ? ` · ${icon('anchor', 11)} out` : ''}</div></div>`;
    }).join('')}</div>`;
    html += section('goods', 'Goods', 'factory', body, true, 'Units a month: production against demand. Hover a good for imports, exports and price.');

    body = Object.entries(BRANCH_NAMES).map(([b, name]) => {
        const cap = ind.capacity?.[b] || 0, used = ind.capacity_used?.[b] || 0;
        return `<div class="eco-bar" title="${name}: used ${num(used, 1)} of ${num(cap, 1)} mln zł a month">${icon(b === 'air' ? 'plane' : b === 'navy' ? 'anchor' : b === 'armour' ? 'tank' : 'helmet', 16)}
            <span class="l">${name}</span><span class="track"><i style="width:${cap ? Math.min(1, used / cap) * 100 : 0}%"></i></span><span class="v">${num(cap)}</span></div>`;
    }).join('') + `<div class="note">${icon('globe', 12)} Bought abroad last month: ${num(ind.arms_imports || 0, 1)} mln zł</div>`;
    html += section('capacity', 'Arms production capacity', 'helmet', body, true,
        `Mln zł a month; the bar is the part used last month. Formations beyond domestic capacity are bought abroad at +40%${ind.import_access < 1 ? ', now only as far as imports reach' : ''}.`);

    // Plants: each province's buildings; a plant can be moved with "Move…".
    const provs = (state.provinces || []).filter((p) => !p.ceded);
    body = '<div class="plant-provs">';
    for (const p of provs) {
        const list = plantList(p);
        const held = provinceHeld(p);
        const movable = list.filter(([t]) => !d.plant_types.find((x) => x.id === t)?.resource);
        if (!list.length && !(p.resources || []).length) continue;
        body += `<div class="plant-prov ${held ? '' : 'occupied'}"><div class="pp-name">${esc(p.name)}${held ? '' : ' <span class="tag bad">occupied</span>'}
            ${(p.resources || []).length ? `<span class="pp-res">${p.resources.map((r) => Art.has('goods', GOOD_ART[r] || r) ? `<img loading="lazy" src="${Art.url('goods', GOOD_ART[r] || r)}" title="Deposits: ${esc(r)}" alt="">` : esc(r)).join('')}</span>` : ''}</div>
            <div class="built-row">${list.map(([t, n]) => { const w = plantWorking(t, p);
                return `<div class="built ${w < 0.5 ? 'idle' : ''}" title="${esc(plantName(t))}: level ${n}, ${pct(w, 0)} working">${buildingImg(t, 40)}<b>${n}</b></div>`; }).join('')}</div>
            ${held && movable.length ? `<details class="move-plant"><summary class="small">Move…</summary><div>
                <select data-ev-type="${p.region}">${movable.map(([t]) => `<option value="${t}">${esc(plantName(t))}</option>`).join('')}</select>
                → <select data-ev-to="${p.region}">${provs.filter((q) => q !== p && provinceHeld(q)).map((q) =>
                    `<option value="${q.region}">${esc(q.name)}</option>`).join('')}</select>
                <button class="small" data-evacuate="${p.region}">Move</button></div></details>` : ''}</div>`;
    }
    body += '</div>';
    if ((ind.relocations || []).length) {
        body += '<div class="note">In transit: ' + ind.relocations.map((r) =>
            `${esc(plantName(r.type))} ${esc(regionName(r.from))} → ${esc(regionName(r.to))} (${r.months_left} mo)`).join(' · ') + '</div>';
    }
    html += section('plants', 'Plants by province', 'factory', body, true,
        'Greyed buildings stand idle. Moving a plant away from the border takes three months by rail and costs 30% of its price; it does not work meanwhile. Mines and wells stay where the deposits are.');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    bindSections(tab);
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
        if (!reg) return null; // a province the loaded map does not draw
        return { x: reg.x, y: reg.y, items: plantList(p).map(([t, n]) => ({
            label: `${PLANT_ICONS[t]?.[0] || t} ${n}`, color: PLANT_ICONS[t]?.[1] || '#444', dim: plantWorking(t, p) < 0.5,
            img: Art.has('buildings', t) ? Art.url('buildings', t) : null, n })) };
    }).filter((x) => x && x.items.length);
    mapView.render();
}

const ORDER_NAMES = { hold: 'Hold', delay: 'Fighting retreat', move: 'Move', attack: 'Attack', land: 'Landing', airdrop: 'Airdrop', ship: 'By sea' };
const FLEET_ORDER_NAMES = { hold: 'Hold the zone', move: 'Sail', raid: 'Raid shipping', bombard: 'Bombard', strike: 'Strike' };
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
    const d = state.derived;
    const enemies = state.wars.map((w) => w.enemy);
    const fm = air.fighters || 'front', bm = air.bombers || 'support', tg = air.target || '';
    const tile = (id, v, label) => {
        const u = d.unit_types.find((x) => x.id === id);
        return `<div class="air-tile ${v >= 0.5 ? '' : 'none'}" title="${esc(label)}: strength ${num(v)}">${u ? unitPic(u, 72) : icon('plane', 40)}
            <b>${num(v)}</b><span>${label}</span></div>`;
    };
    const sw = (key, list, cur) => `<div class="switch air-switch">${list.map((k) =>
        `<button class="${cur === k ? 'on' : ''}" data-air="${key}" data-air-value="${k}" title="${esc(av.missions[k] || AIR_NAMES[k])}">${icon(AIR_ICONS[k], 14)} ${AIR_SHORT[k]}</button>`).join('')}</div>`;
    let html = `<div class="air-head">
        <div class="air-tiles">${tile('fighter', av.fighters, 'Fighters')}${tile('bomber', av.bombers, 'Bombers')}${tile('aa', av.aa, 'Anti-aircraft')}</div>
        <div class="air-orders">
          <div class="po-l">${icon('plane', 13)} Fighters ${helpTip('Aircraft fly from the armies and the garrison alike; their missions decide what they do in a war. Build fighters, bombers and anti-aircraft regiments in Forces.')}</div>
          ${sw('fighters', ['front', 'defend'], fm)}
          <div class="air-desc">${esc(av.missions[fm] || '')}</div>
          <div class="po-l">${icon('plane', 13)} Bombers</div>
          ${sw('bombers', ['support', 'strategic', 'naval', 'reserve'], bm)}
          <div class="air-desc">${esc(av.missions[bm] || '')}</div>
          ${enemies.length ? `<div class="po-l">${icon('flag', 13)} Bombing target</div><div class="chips">${['', ...enemies].map((id) =>
              `<button class="chip ${tg === id ? 'on' : ''}" data-air="target" data-air-value="${id}">${id ? esc(nationName(id)) : 'Every enemy'}</button>`).join('')}</div>` : ''}
        </div></div>`;
    const fronts = (d.fronts || []).filter((f) => f.air_report);
    if (fronts.length) {
        html += `<div class="sky-fronts">${fronts.map((f) => {
            const sky = f.sky || 0;
            const word = sky > 0.25 ? 'we rule the sky' : sky < -0.25 ? 'the enemy rules the sky' : 'contested';
            return `<div class="sky-front" title="${esc(f.air_report)}"><div class="row"><b>${esc(f.name)}</b><span class="${sky > 0.25 ? 'pos' : sky < -0.25 ? 'neg' : 'muted'}">${word}</span></div>
                <div class="th-label"><span>Ours</span><span>Theirs</span></div><div class="tug sky-tug"><span class="tug-us" style="width:${(sky + 1) * 50}%"></span><span class="tug-them" style="width:${(1 - sky) * 50}%"></span></div></div>`;
        }).join('')}</div>`;
    } else if (state.wars.length) {
        html += `<div class="muted">${icon('plane', 13)} No enemy within reach of our aircraft.</div>`;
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
    const atWar = state.wars.length > 0;
    let html = `<div class="chips navy-chips">
        <span class="chip ${nv.home_port ? '' : 'bad'}" title="The fleet's base">${icon('anchor', 14)}<span>Home port</span><b>${esc(nv.home_port || 'none')}</b></span>
        <span class="chip" title="Shipyards build warships without the 40% import premium">${icon('factory', 14)}<span>Shipyards</span><b>${nv.shipyards}</b></span>
        ${atWar ? `<span class="chip ${nv.sea_lane ? 'good' : 'bad'}" title="Imports by sea">${icon('globe', 14)}<span>Sea lane to Gdynia</span><b>${nv.sea_lane ? 'open' : 'closed'}</b></span>` : ''}
        ${helpTip('Build destroyers, submarines and — with Naval Aviation — aircraft carriers in Forces. Carriers strike first in a battle at sea, cover landings from the air and bomb the coast. Form a fleet from the ships in port and command it here or on the map: click the fleet, then a sea to sail there or an enemy coast to bombard it. Strike sends the carriers against a foreign fleet base: as the opening blow of a war we start, the ships are caught at anchor. A fleet holding a zone keeps it for our shipping, supplies troops ashore and lets armies in a Polish port land on an enemy coast there.')}</div>
        <div class="in-port">${icon('anchor', 14)} In port: ${shipTiles(nv.port)}
          ${Object.keys(nv.port).length && nv.home_port ? `<span class="new-fleet"><input id="fleet-name" placeholder="Fleet name" maxlength="40">${(nv.port_zones || []).length > 1 ? `<select id="fleet-zone" title="The port it forms in">${nv.port_zones.map((z) => `<option value="${z.id}" ${z.id === nv.home_zone ? 'selected' : ''}>${esc(z.name)}</option>`).join('')}</select>` : ''}<button id="fleet-create" class="small">Form a fleet</button></span>` : ''}</div>`;

    html += `<div class="fleet-list">`;
    for (const f of nv.fleets) {
        const open = openFleet === f.id;
        html += `<div class="fleet-card ${selectedFleet === f.id ? 'selected' : ''}">
            <div class="fc-ships">${shipTiles(f.ships, 46)}</div>
            <div class="fc-main"><b>${esc(f.name)}</b><div class="ac-where">${icon('globe', 12)} ${esc(f.zone_name)} · ${icon(FLEET_ORDER_ICONS[f.order] || 'anchor', 12)} ${fleetOrderText(f)}</div>
              ${f.report ? `<div class="note">${esc(f.report)}</div>` : ''}</div>
            <div class="ac-str"><b>${short(f.strength)}</b></div>
            <div class="ac-btns"><button class="small" data-fleet-map="${f.id}">On map</button>
              <button class="small ${open ? 'ok' : ''}" data-fleet-edit="${f.id}">${open ? 'Close' : 'Command'}</button></div></div>`;
        if (open) {
            const order = fleetDraft[f.id] || f.order;
            html += `<div class="fleet-edit">`;
            if (f.at_home) {
                html += `<div class="ship-rows">${state.derived.unit_types.filter((t) => t.branch === 'navy').map((t) => {
                    const inF = f.ships[t.id] || 0, port = nv.port[t.id] || 0;
                    if (inF < 0.05 && port < 0.05) return '';
                    return `<div class="ship-row">${unitPic(t, 32)}<span>${esc(t.name)}</span><span class="muted">fleet <b>${num(inF, 1)}</b> · port <b>${num(port, 1)}</b></span>
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="-10" ${inF < 0.05 ? 'disabled' : ''}>−10</button>
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="-1" ${inF < 0.05 ? 'disabled' : ''}>−1</button>
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="1" ${port < 0.05 ? 'disabled' : ''}>+1</button>
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="10" ${port < 0.05 ? 'disabled' : ''}>+10</button>
                        <button class="small" data-ship="${f.id}" data-unit="${t.id}" data-count="${n999(port)}" ${port < 0.05 ? 'disabled' : ''}>all</button></div>`;
                }).join('')}</div>`;
            } else {
                html += `<div class="note">Ships join or leave a fleet in one of our ports: ${esc((nv.port_zones || []).map((z) => z.name).join(', '))}.</div>`;
            }
            html += `<input type="hidden" data-fo-order="${f.id}" value="${order}">
                <div class="switch fleet-orders">${Object.entries(FLEET_ORDER_NAMES).map(([k, v]) =>
                    `<button class="${order === k ? 'on' : ''}" data-fo-set="${f.id}" data-value="${k}" title="${esc(nv.orders[k] || '')}">${icon(FLEET_ORDER_ICONS[k], 14)} ${v}</button>`).join('')}</div>
                <div class="fleet-target">
                  <label class="${order === 'bombard' ? 'hidden' : ''}">${icon('globe', 13)} Sea<select data-fo-zone="${f.id}">${zones.map((z) => `<option value="${z.id}" ${(f.target || f.zone) === z.id ? 'selected' : ''}>${esc(z.name)}</option>`).join('')}</select></label>
                  <label class="${order === 'bombard' ? '' : 'hidden'}">${icon('factory', 13)} Coast<select data-fo-region="${f.id}">${f.bombard_options.length ? f.bombard_options.map((r) =>
                      `<option value="${r}" ${f.region === r ? 'selected' : ''}>${esc(regionName(r))}</option>`).join('') : '<option value="0">no enemy coast here</option>'}</select></label>
                  <button class="ok" data-fo-apply="${f.id}">Give the order</button>
                  <button class="small danger" data-fleet-disband="${f.id}">Disband</button></div>
                <div class="air-desc">${esc(nv.orders[order] || '')}</div></div>`;
        }
    }
    html += `</div>`;
    if (!nv.fleets.length) html += `<div class="muted">No fleet at sea.</div>`;
    if (atWar) {
        const contested = zones.filter((z) => z.control || z.enemy > 0.5);
        if (contested.length) {
            html += `<div class="sea-zones">${contested.map((z) => {
                const ours = z.control === me(), theirs = z.control && !ours;
                return `<span class="sea-zone ${ours ? 'ours' : theirs ? 'theirs' : ''}" title="${esc(z.name)}: ${z.control ? 'held by ' + esc(nationName(z.control)) : 'open'}${z.enemy > 0.5 ? ` · about ${num(z.enemy)} enemy warships` : ''}">
                    ${icon('anchor', 12)} ${esc(z.name)}${z.enemy > 0.5 ? ` <b>~${short(z.enemy)}</b>` : ''}</span>`;
            }).join('')}</div>`;
        }
    }
    return html;
}
const fleetDraft = {};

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
    tab.querySelectorAll('[data-fo-set]').forEach((b) => b.onclick = () => { fleetDraft[b.dataset.foSet] = b.dataset.value; renderMilitary(); });
    tab.querySelectorAll('[data-fo-apply]').forEach((b) => b.onclick = () => {
        const id = b.dataset.foApply;
        const order = tab.querySelector(`[data-fo-order="${id}"]`).value;
        if (order === 'strike' && !confirm('A surprise strike is an act of war: if we are at peace with the navy based there, the war begins when the carriers arrive. Give the order?')) return;
        act('/fleet/order', { id, order: tab.querySelector(`[data-fo-order="${id}"]`).value,
            zone: tab.querySelector(`[data-fo-zone="${id}"]`).value, region: parseInt(tab.querySelector(`[data-fo-region="${id}"]`).value, 10) || 0 });
    });
    const create = $('fleet-create');
    if (create) create.onclick = () => act('/fleet/create', { name: $('fleet-name').value, zone: $('fleet-zone')?.value || '' });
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
    let html = '<div class="army-list">';
    for (const a of d.armies) {
        const kind = armyMix(a.units)[0]?.kind;
        const art = kindArt(me(), kind);
        const pic = art ? `<img loading="lazy" class="unit-pic" src="${Art.url('units', art)}" alt="">` : `<span class="unit-pic fallback">${icon('helmet', 20)}</span>`;
        html += `<div class="army-card ${selectedArmy === a.id ? 'selected' : ''} ${a.supplied === false ? 'cut' : ''}">${pic}
            <div class="ac-main"><div class="ac-name"><b>${esc(a.name)}</b>${a.auto ? ' <span class="tag">auto</span>' : ''}${a.supplied === false ? ' <span class="tag bad">cut off</span>' : ''}</div>
              <div class="ac-where">${icon('flag', 12)} ${esc(a.location_name)} · ${armyOrderText(a)}</div>
              ${a.report ? `<div class="note">${esc(a.report)}</div>` : ''}</div>
            <div class="ac-str"><b>${short(a.strength)}</b>${orgBar(a)}</div>
            <div class="ac-btns"><button class="small" data-army-map="${a.id}">On map</button>
                <button class="small" data-army-edit="${a.id}">${openArmy === a.id ? 'Close' : 'Formations'}</button>
                ${a.auto ? '' : `<button class="small" data-army-auto="${a.id}" title="Hand the army back to the general staff">Auto</button>`}</div></div>`;
        if (openArmy === a.id) {
            html += `<div class="army-edit"><table class="grid"><tr><th>Formation</th><th class="num">In army</th><th class="num">Garrison</th><th></th></tr>`;
            for (const t of d.unit_types.filter((t) => t.branch !== 'navy')) {
                const inArmy = a.units[t.id] || 0, pool = d.garrison[t.id] || 0;
                if (inArmy < 0.05 && pool < 0.05) continue;
                html += `<tr><td>${esc(t.name)}</td><td class="num">${num(inArmy, 1)}</td><td class="num">${num(pool, 1)}</td><td>
                    ${[-5, -1, 1, 5].map((n) => `<button class="small" data-assign="${a.id}" data-unit="${t.id}" data-count="${n}"
                        ${(n < 0 ? inArmy < 0.05 : pool < 0.05) ? 'disabled' : ''}>${n > 0 ? '+' + n : n}</button>`).join('')}
                    <button class="small" data-assign="${a.id}" data-unit="${t.id}" data-count="${n999(pool)}" ${pool < 0.05 ? 'disabled' : ''}>all</button></td></tr>`;
            }
            html += `</table><div class="row" style="margin-top:6px"><div class="note">${unitSummary(a.units)}</div>
                <button class="small danger" data-army-disband="${a.id}">Disband army</button></div></div>`;
        }
    }
    html += `</div><div class="note" style="margin-top:6px">${icon('stability', 13)} Garrison: ${unitSummary(d.garrison)} · strength ${short(d.garrison_power)}</div>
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
    let html = '';
    for (const w of weeks) {
        html += `<div class="battle-week"><div class="bw-head">Week ${w}</div>`;
        list.forEach((b, i) => {
            if (b.week !== w) return;
            const [res, cls, ic] = BATTLE_RESULT[b.result] || [b.result, '', '⚔'];
            const { ours, theirs } = battleSides(b);
            html += `<button class="battle-row2 res-${b.result}" data-battle="${i}" title="${esc(b.armies?.length ? b.armies.join(', ') : 'garrison')} · losses ours ${num(b.our_loss, 1)}, theirs ${num(b.enemy_loss, 1)}. ${esc(b.note)}">
                <span class="br-ic">${ic}</span><span class="br-name">${esc(battleTitle(b))}</span>
                <span class="br-odds">${short(ours)} : ${short(theirs)}</span><span class="br-res ${cls}">${res}</span></button>`;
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

function forecastLine(f, landing) {
    const cls = f.odds >= (landing ? 1.7 : 1.3) ? 'pos' : f.odds > 1.12 ? '' : 'neg';
    if (landing) return `odds <b class="${cls}">${num(f.odds, 2)}:1</b> · chance of getting ashore <b class="${cls}">${Math.round(f.chance * 100)}%</b> · a failure costs ~${num(f.loss * 100 + 15, 0)}% of the army`;
    return `odds <b class="${cls}">${num(f.odds, 2)}:1</b> · chance this week <b class="${cls}">${Math.round(f.chance * 100)}%</b> · losses ~${num(f.loss * 100, 1)}%/week`;
}

function forecastBox(a, f) {
    const share = f.attack / Math.max(1, f.attack + f.defence);
    const cls = f.odds >= 1.3 ? 'pos' : f.odds > 1.12 ? '' : 'neg';
    const on = a.order === 'attack' && a.target === f.target;
    const why = [f.advice, `Ours ${num(f.attack)}${f.with?.length ? ` (with ${f.with.join(', ')})` : ''} against about ${num(f.defence)}: odds ${num(f.odds, 2)}:1.`,
        `Losses about ${num(f.loss * 100, 1)}% a week; organisation after a week of attacking ${num(f.org_after)}%.`, ...f.factors,
        'An attack succeeds when ours is more than 1.1× the defence; at most one or two provinces fall a week unless we are far stronger overall.'].join('\n');
    return `<div class="fc-row ${on ? 'on' : ''}" title="${esc(why)}">
        <span class="fc-name">${icon('sword', 13)} ${esc(f.name)}</span>
        <span class="fc-bar"><i style="width:${(share * 100).toFixed(0)}%"></i><em>${short(f.attack)} : ${short(f.defence)}</em></span>
        <b class="fc-chance ${cls}">${Math.round(f.chance * 100)}%</b>
        <button class="small ${on ? 'ok' : 'danger'}" data-ap-attack="${f.target}">${on ? 'Attacking' : 'Attack'}</button></div>`;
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
// provinceGlance: a few facts about one of our provinces for the map tooltip.
function provinceGlance(r) {
    const prov = r && (state?.provinces || []).find((p) => p.region === r);
    if (!prov) return '';
    const held = regionController(r);
    const plants = plantList(prov).map(([t, n]) => `<span class="tg-plant">${buildingImg(t, 20)}${n > 1 ? `<b>${n}</b>` : ''}</span>`).join('');
    const loyal = prov.loyalty >= 60 ? 'pos' : prov.loyalty < 40 ? 'neg' : '';
    return `<div class="tip-glance">
        ${held && held !== me() ? `<div class="neg">Held by ${esc(nationName(held))}</div>` : ''}
        <div>${icon('people', 12)} ${num(prov.population, 2)} mln · loyalty <b class="${loyal}">${num(prov.loyalty)}</b>${prov.fortification ? ` · fort ${prov.fortification}/5` : ''}${prov.port ? ` · ${icon('anchor', 12)} port` : ''}</div>
        ${plants ? `<div class="tg-plants">${plants}</div>` : ''}</div>`;
}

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
    if ((a.landing_options || []).includes(r)) {
        const f = forecastFor(a, r);
        return `<br><b class="neg">Click: 🚢 land here</b>${f ? (f.odds ? `<br>${forecastLine(f, true)}` : '') + `<br><i>${esc(f.advice || '')}</i>` : est}`;
    }
    if ((a.ship_options || []).includes(r)) return '<br><b class="pos">Click: ⛴ ship the army here by sea</b>';
    if (regionController(r) === me()) return '<br><b>Click: move here</b>';
    return '<br><span class="muted">Out of reach: attack only neighbouring provinces</span>';
}

// syncTargets: what the selected army can attack, land on or drop on.
function syncTargets() {
    const a = selectedArmy && state.derived.armies?.find((x) => x.id === selectedArmy);
    mapView.setTargets(a ? { from: a, attack: a.attack_options || [], land: a.landing_options || [], airdrop: a.airdrop_options || [], ship: a.ship_options || [] } : null);
}

function orderOnMap(id, region) {
    const a = state.derived.armies.find((x) => x.id === id);
    if (!a) return;
    if (region === a.location) act('/army/order', { id, order: 'hold' });
    else if ((a.attack_options || []).includes(region)) act('/army/order', { id, order: 'attack', target: region });
    else if ((a.airdrop_options || []).includes(region)) act('/army/order', { id, order: 'airdrop', target: region });
    else if ((a.landing_options || []).includes(region)) act('/army/order', { id, order: 'land', target: region });
    else if ((a.ship_options || []).includes(region)) act('/army/order', { id, order: 'ship', target: region });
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
    const kind = armyMix(a.units)[0]?.kind;
    const art = kindArt(me(), kind);
    const pic = art ? `<img loading="lazy" class="ap-pic" src="${Art.url('units', art)}" alt="">` : `<span class="ap-pic fallback">${icon('helmet', 26)}</span>`;
    const types = state.derived.unit_types.filter((t) => t.branch !== 'navy' && (a.units[t.id] || 0) >= 0.05);
    const tiles = types.map((t) => `<span class="ap-unit" title="${esc(t.name)}: ${num(a.units[t.id], 1)}">${unitPic(t, 30)}<b>${num(a.units[t.id], a.units[t.id] < 10 ? 1 : 0)}</b></span>`).join('');
    const order = a.auto ? 'auto' : a.order;
    const orders = [['hold', 'Hold', 'flag'], ['delay', 'Retreat', 'stability'], ['auto', 'General staff', 'star']].map(([k, label, ic]) =>
        `<button class="${order === k ? 'on' : ''}" data-ap="${k}" title="${esc(k === 'auto' ? 'The general staff commands the army by the front\'s directive' : state.derived.army_orders[k])}">${icon(ic, 13)} ${label}</button>`).join('');
    const help = `Click one of our provinces to move there (${state.wars.length ? 'two provinces a week' : 'arrives this month'}), a neighbouring enemy province to attack it${
        a.landing_options?.length ? ', an enemy coast to land there (a fleet of ours must hold the sea off it)' : ''}${
        a.airdrop_options?.length ? ', or an enemy province up to four beyond the front for an airdrop' : ''}. Right-click to deselect.`;
    let attacks = '';
    if (a.attack_options.length) {
        attacks = `<div class="ap-attacks"><div class="ap-label">Attack <span class="muted">· chance this week</span></div>${a.attack_options.map((r) => {
            const f = forecastFor(a, r);
            if (f) return forecastBox(a, f);
            const e = enemyEstimate(r);
            return `<div class="fc-row"><span class="fc-name">${icon('sword', 13)} ${esc(regionName(r))}</span><span class="muted">${e ? `~${short(e.strength)}` : ''}</span><span></span>
                <button class="small danger" data-ap-attack="${r}">Attack</button></div>`;
        }).join('')}</div>`;
    } else if (!state.wars.length) {
        attacks = `<div class="muted ap-peace">${icon('flag', 12)} At peace: declare war in the War tab before attacking.</div>`;
    }
    panel.innerHTML = loc(`<div class="ap-head">${pic}
          <div class="ap-title"><b>${esc(a.name)}</b><div class="ac-where">${icon('flag', 12)} ${esc(a.location_name)} · ${armyOrderText(a)}</div></div>
          ${helpTip(help)}<button class="small close" id="ap-close">✕</button></div>
        <div class="ap-stats"><div class="ap-str"><b>${short(a.strength)}</b><span>strength</span></div>
          <div class="ap-org"><span class="muted">Organisation</span> ${orgBar(a)}</div>
          ${a.supplied === false ? `<span class="chip bad">${icon('chain', 12)}<span>Cut off from supply</span></span>` : ''}</div>
        <div class="ap-units">${tiles || '<span class="muted">no formations</span>'}</div>
        ${a.report ? `<div class="ap-report" title="${esc(a.report)}">${icon('scroll', 12)} ${esc(a.report)}</div>` : ''}
        <div class="switch ap-orders">${orders}</div>
        ${attacks}`);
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
        html += `<div class="card war-head"><div class="mil-power"><span class="big">${short(d.war_power)}</span><span class="label">mobilised</span></div>
            <div><b>At peace.</b> Peacetime strength ${short(state.military.power)}; reservists count for far more once mobilised.</div></div>`;
    } else {
        html += `<div class="card war-head"><div class="mil-power"><span class="big">${short(d.war_power)}</span><span class="label">mobilised</span></div>
            <div class="mil-power"><span class="big ${d.occupied > 0 ? 'neg' : ''}">${pct(d.occupied, 0)}</span><span class="label">economy occupied</span></div>
            ${d.fronts.every((f) => f.distant) ? '' : helpTip('Each month is fought as four weekly rounds, province by province. The enemy concentrates on one or two main thrusts (red diamonds with a light outline on the map); it breaks through where its local superiority is greatest, and how often depends on its overall superiority. Armies in a fallen province fall back, or are destroyed if surrounded.')}</div>`;
    }
    for (const f of d.fronts) {
        const allies = f.allies && f.allies.length ? f.allies.map(nationName).join(', ') : 'none';
        if (f.distant) {
            html += `<div class="card front"><div class="row"><div class="title">${esc(f.name)} <span class="muted">since ${esc(f.start)}, month ${f.months || 0}</span></div>
                <span class="chip ${f.pressure >= 0 ? 'good' : 'bad'}" title="Above 30 the enemy pays reparations; below −30 it dictates an indemnity">Pressure <b>${num(f.pressure)}</b></span></div>
                <div class="chips"><span class="chip">${icon('flag', 13)}<span>Allies</span><b>${esc(allies)}</b></span>
                <span class="chip">${icon('anchor', 13)}<span>No land front: at sea, in the air, with money</span></span></div>
                ${f.months ? tugBar(f.pol_front, f.enemy_front) + `<div class="note">Losses: ours ${num(f.pol_loss)}, theirs ${num(f.enemy_loss)}</div>` : '<div class="muted">The fighting begins with the next month.</div>'}
                <div class="front-actions">${peaceMenu(f.enemy, ['white', 'indemnity', 'reparations'])}</div></div>`;
            continue;
        }
        const posture = Object.keys(d.postures).map((k) => `<button class="posture ${f.posture === k ? 'on' : ''}" data-posture-set="${f.enemy}" data-posture-value="${k}"
            title="${esc(d.postures[k])}">${icon(POSTURE_ICONS[k] || 'flag', 15)} ${POSTURE_NAMES[k]}</button>`).join('');
        html += `<div class="card front"><div class="row"><div class="title">${esc(f.name)} <span class="muted">since ${esc(f.start)}, week ${f.weeks}</span></div>
            <span class="chip ${f.score >= 0 ? 'good' : 'bad'}" title="War score: what the peace can ask for">Score <b>${num(f.score)}</b></span></div>
            ${f.weeks === 0 && !f.pol_front ? '<div class="muted">The fighting begins with the next month.</div>' : tugBar(f.pol_front, f.enemy_front)}
            <div class="chips">
              <span class="chip">${icon('flag', 13)}<span>Allies</span><b>${esc(allies)}</b></span>
              <span class="chip" title="Share of its army the enemy commits here">${icon('helmet', 13)}<span>${esc(f.enemy_name)} commits</span><b>${pct(f.commitment, 0)}</b></span>
              ${f.weeks ? `<span class="chip" title="Losses: ours / theirs">${icon('sword', 13)}<span>Losses</span><b class="neg">${short(f.pol_loss)}</b>/<b class="pos">${short(f.enemy_loss)}</b></span>` : ''}
              ${f.air_report ? `<span class="chip" title="${esc(f.air_report)}">${icon('plane', 13)}<span>Sky</span>${skyBar(f.sky || 0)}</span>` : ''}
            </div>
            ${f.occupied.length ? `<div class="chips">${f.occupied.map((n) => `<span class="chip bad">${icon('flag', 13)}<span>${esc(n)}</span></span>`).join('')}</div>` : ''}
            ${f.taken.length ? `<div class="chips">${f.taken.map((n) => `<span class="chip good">${icon('flag', 13)}<span>${esc(n)}</span></span>`).join('')}</div>` : ''}
            ${f.enemy_forces && f.enemy_forces.length ? `<div class="intel">${icon('scroll', 13)} <span class="muted">Intelligence (±20%):</span> ${f.enemy_forces.slice().sort((a, b) => b.strength - a.strength).slice(0, 6)
                .map((e) => `<span class="${e.thrust ? 'thrust' : ''}" title="${e.thrust ? 'Main thrust' : ''}">${esc(e.name)} ${short(e.strength)}</span>`).join(' · ')}</div>` : ''}
            <div class="front-actions"><div class="postures" title="Directive for the armies left to the general staff on this front">${posture}</div>
              ${peaceMenu(f.enemy, Object.keys(PEACE_TERMS))}</div>
            ${state.tech.researched.nuclear_weapon && f.nuke_targets?.length ? `<div class="form-grid nuke" style="margin-top:6px">
              <label>☢ Atomic strike (${state.military.nukes || 0} ready)<select data-nuke-target="${f.enemy}">${f.nuke_targets.map((t) =>
                  `<option value="${t.region}">${t.kind === 'capital' ? 'Capital: ' + esc(t.name) : 'Army in ' + esc(t.name) + ' (' + num(t.strength) + ')'}</option>`).join('')}</select></label>
              <div><button class="danger" data-nuke="${f.enemy}" ${state.military.nukes > 0 && (state.military.units.bomber || 0) >= 1 ? '' : 'disabled'}>Drop the bomb</button></div>
              <div class="note">Two bombs, or one on the capital, force a surrender. Every nation will turn against us; a nuclear enemy strikes back.</div>
            </div>` : ''}</div>`;
    }
    const battles = renderBattleReport();
    if (battles) html += section('battles', `Battles ${state.week ? `this month (week ${state.week} of 4)` : 'last month'}`, 'sword', battles, true,
        'Every fight of the month, newest first. On the map battles are crossed swords (green: taken, blue: held, amber: our attack failed, red: lost); click one for the details.');
    const armies = renderArmies();
    if (armies) html += section('armies', 'Armies', 'helmet', armies, true, ARMY_HELP);
    // Declaring war.
    const targets = state.nation_order.filter((id) => id !== me() && !(state.control || {})[id] &&
        !d.fronts.some((f) => f.enemy === id) && (state.free || ['GER', 'SOV', 'LTU', 'CZE', 'ROU', 'LVA', 'HUN'].includes(id)));
    let other = '';
    // Free history: the wars between the powers can be joined.
    if (state.free && (state.ai_wars || []).length) {
        for (const w of state.ai_wars) {
            const side = (ids) => ids.map(nationName).join(', ');
            other += `<div class="card"><b>${esc(w.name)}</b> <span class="muted">since ${esc(w.start)}</span>
                <div>${esc(side(w.side_a))} <span class="muted">against</span> ${esc(side(w.side_b))}</div>
                <div class="budget-buttons"><button class="small danger" data-join="${w.id}" data-side="a">Join ${esc(nationName(w.side_a[0]))}'s side</button>
                <button class="small danger" data-join="${w.id}" data-side="b">Join ${esc(nationName(w.side_b[0]))}'s side</button></div></div>`;
        }
        html += section('aiwars', 'Wars between the powers', 'globe', other, false);
    }
    html += section('declare', 'Declare war', 'sword', `<div class="budget-buttons">${targets.map((id) =>
        `<button class="small danger" data-declare="${id}">${esc(nationName(id))}</button>`).join('')}</div>`, false,
        `Starting a war breaks any pact (everyone trusts us less), costs stability and is not covered by guarantees. Allies decide for themselves whether to join.${state.free ? ' Free history: any nation can be attacked; with no land front the war is fought at sea, in the air and with money.' : ''}`);

    const tab = $('tab-war');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    bindSections(tab);
    tab.querySelectorAll('[data-posture-set]').forEach((b) => b.onclick = () =>
        act('/war/front', { enemy: b.dataset.postureSet, posture: b.dataset.postureValue }));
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
    // Our fleets at sea: the course to the sea they sail for.
    for (const f of nv?.fleets || []) {
        const z = f.target && f.target !== f.zone && (nv.zones || []).find((x) => x.id === f.target);
        if (z) arrows.push({ x1: f.x, y1: f.y, x2: z.x, y2: z.y, dash: [10, 6], width: 3,
            color: f.order === 'strike' ? 'rgba(255,140,0,0.95)' : 'rgba(40,90,170,0.9)' });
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
    // Front lines: our wars, then the other powers'.
    const fronts = state.wars.map((w) => ({ a: [me(), ...(w.allies || [])], b: [w.enemy], ours: true }));
    for (const w of state.derived.world_wars || []) fronts.push({ a: w.side_a, b: w.side_b, ours: false });
    const fkey = JSON.stringify(fronts);
    if (fkey !== syncWarMap.fronts) { syncWarMap.fronts = fkey; mapView.setFronts(fronts); }
    // Provinces that changed hands this month.
    if (!syncWarMap.byName) {
        syncWarMap.byName = {};
        regs.forEach((r, i) => { if (i && r?.name && !(r.name in syncWarMap.byName)) syncWarMap.byName[r.name] = i; });
    }
    const byName = syncWarMap.byName, changed = [];
    const add = (name, kind) => { const r = byName[name]; if (r) changed.push({ region: r, kind }); };
    for (const w of state.wars) {
        (w.month_taken || []).forEach((n) => add(n, 'taken'));
        (w.month_freed || []).forEach((n) => add(n, 'taken'));
        (w.month_lost || []).forEach((n) => add(n, 'lost'));
    }
    for (const w of state.derived.world_wars || []) {
        for (const t of w.taken || []) { const m = / (?:re)?takes (.+)$/.exec(t); if (m) add(m[1], 'other'); }
    }
    const ckey = JSON.stringify(changed);
    if (ckey !== syncWarMap.changed) { syncWarMap.changed = ckey; mapView.setChanged(changed); }
    renderMapLegend();
    // Places hit by an atomic bomb.
    mapView.markers = Object.keys(state.nuked || {}).map((r) => regs[r] && { x: regs[r].x, y: regs[r].y, r: 11, label: '☢', color: '#e0b030' }).filter(Boolean);
    mapView.render();
    renderArmyPanel();
}

function renderResearch() {
    const techs = state.derived.techs;
    const byId = Object.fromEntries(techs.map((t) => [t.id, t]));
    const depth = {};
    const dep = (t) => {
        if (depth[t.id] !== undefined) return depth[t.id];
        depth[t.id] = 0;
        return (depth[t.id] = (t.prereqs || []).reduce((d, p) => (byId[p] ? Math.max(d, dep(byId[p]) + 1) : d), 0));
    };
    techs.forEach(dep);
    const CW = 178, RH = 66, NW = 160, NH = 56, PAD = 12, LANE_GAP = 14;
    const pos = {};
    let y = 0;
    const lanes = [];
    for (const br of BRANCHES) {
        const list = techs.filter((x) => x.branch === br);
        const rows = {};
        for (const t of list) {
            const d = depth[t.id];
            rows[d] = (rows[d] || 0) + 1;
            pos[t.id] = { x: PAD + 36 + d * CW, y: y + PAD + (rows[d] - 1) * RH };
        }
        const h = Math.max(1, ...Object.values(rows)) * RH + PAD * 2 - (RH - NH);
        lanes.push({ br, y, h });
        y += h + LANE_GAP;
    }
    const width = PAD * 2 + 36 + (Math.max(...Object.values(depth)) + 1) * CW;
    const height = y;
    const current = techs.find((t) => t.id === state.tech.current);
    let html = `<div class="research-head card">`;
    if (current) {
        const months = state.tech.last_points > 0 ? Math.ceil((current.cost - current.progress) / state.tech.last_points) : '∞';
        html += `${techIcon(current, 44)}<div class="rh-main"><div class="rh-title">Researching <b>${esc(current.name)}</b></div>
            <div class="progress big"><div style="width:${(current.progress / current.cost) * 100}%"></div></div>
            <div class="note">${num(current.progress)} / ${num(current.cost)} points · about ${months} months</div></div>`;
    } else {
        const open = techs.filter((t) => t.available && !t.researched);
        // Nothing open: say what is waiting, and for what (a date, a treaty).
        const next = techs.filter((t) => !t.researched && !t.available && (t.prereqs || []).every((p) => byId[p]?.researched));
        html += open.length
            ? `${icon('flask', 40)}<div class="rh-main"><div class="rh-title neg">Nothing is being researched: click a glowing technology below.</div></div>`
            : `${icon('flask', 40)}<div class="rh-main"><div class="rh-title">Everything science knows is researched; points are banked for what comes next.</div>
                <div class="note">${next.map((t) => `${esc(t.name)}: ${esc(t.reason)}`).join(' · ') || 'The tree is complete.'}</div></div>`;
    }
    html += `<div class="rh-rate" title="Research points a month come from the science budget, multiplied by education">${icon('flask', 16)} ${num(state.tech.last_points)} a month${state.tech.pool > 0 ? ` · ${num(state.tech.pool)} banked` : ''}</div></div>`;
    html += `<div id="tech-info" class="tech-info card"><span class="muted">Hover over a technology to see what it does.</span></div>`;
    html += `<div class="tech-tree" style="width:${width}px;height:${height}px">`;
    // Lanes and lines under the nodes.
    html += `<svg class="tech-lines" width="${width}" height="${height}">`;
    for (const l of lanes) {
        html += `<rect x="0" y="${l.y}" width="${width}" height="${l.h}" rx="6" class="lane"/>`;
    }
    for (const t of techs) {
        for (const p of t.prereqs || []) {
            if (!pos[p]) continue;
            const a = pos[p], b = pos[t.id];
            const x1 = a.x + NW, y1 = a.y + NH / 2, x2 = b.x, y2 = b.y + NH / 2, mx = (x1 + x2) / 2;
            const cls = byId[p].researched ? (t.researched ? 'done' : 'open') : 'locked';
            html += `<path class="${cls}" d="M${x1} ${y1} C${mx} ${y1} ${mx} ${y2} ${x2} ${y2}"/>`;
        }
    }
    html += '</svg>';
    for (const l of lanes) {
        html += `<div class="lane-label" style="top:${l.y}px;height:${l.h}px" title="${l.br}">${icon(BRANCH_ICONS[l.br], 18)}<span>${l.br}</span></div>`;
    }
    for (const t of techs) {
        const cls = t.researched ? 'researched' : t.id === state.tech.current ? 'current' : t.available ? 'available' : 'locked';
        const prog = t.progress > 0 && !t.researched ? `<div class="progress"><div style="width:${(t.progress / t.cost) * 100}%"></div></div>` : '';
        html += `<div class="tnode ${cls}" data-tech="${t.id}" style="left:${pos[t.id].x}px;top:${pos[t.id].y}px">
            ${techIcon(t, 40)}<div class="tn-text"><div class="tn-name">${esc(t.name)}</div>
            <div class="tn-cost">${t.researched ? '✓' : `${num(t.cost)} pts`}</div>${prog}</div></div>`;
    }
    html += '</div>';
    const tab = $('tab-research');
    const scroll = tab.querySelector('.tech-scroll')?.scrollLeft || 0;
    tab.innerHTML = html.replace('<div class="tech-tree"', '<div class="tech-scroll"><div class="tech-tree"') + '</div>';
    tab.querySelector('.tech-scroll').scrollLeft = scroll;
    tab.querySelectorAll('.tnode').forEach((el) => {
        const t = byId[el.dataset.tech];
        el.onmouseenter = () => {
            const status = t.researched ? '<span class="pos">✓ Researched</span>' : t.id === state.tech.current ? '<span class="accent">Being researched</span>'
                : t.available ? '<span class="accent">Available: click to research</span>' : `<span class="neg">${esc(t.reason || 'Locked')}</span>`;
            const needs = (t.prereqs || []).map((p) => byId[p]?.name).filter(Boolean);
            $('tech-info').innerHTML = `${techIcon(t, 56)}<div><div class="ti-head"><b>${esc(t.name)}</b> · ${num(t.cost)} points · ${status}</div>
                <div class="ti-desc">${esc(t.description)}</div><div class="chips">${techEffectChips(t)}</div>
                ${needs.length ? `<div class="note">Needs: ${needs.map(esc).join(', ')}</div>` : ''}</div>`;
        };
    });
    tab.querySelectorAll('.tnode.available').forEach((el) => el.onclick = () => act('/research', { id: el.dataset.tech }));
}

const TREATY_NAMES = { alliance: 'Alliance', nonaggression: 'Non-aggression pact', guarantee: 'Guarantee' };

// Map colours for the diplomatic view: owner id -> colour.
const DIPLO_COLOURS = [
    ['us', '#3a7bd5', 'Us'], ['war', '#d42020', 'At war'], ['alliance', '#3f9a4a', 'Alliance'], ['guarantee', '#7cc36a', 'Guarantee'],
    ['nonaggression', '#c9b45a', 'Non-aggression pact'], ['friendly', '#a8c48a', 'Friendly'], ['neutral', '#8a8174', 'Neutral'],
    ['hostile', '#c25a3a', 'Hostile'], ['threat', '#7a1010', 'Threat of war'],
];
const DIPLO = Object.fromEntries(DIPLO_COLOURS.map(([k, c]) => [k, c]));
function diplomaticColours() {
    const h = { [me()]: DIPLO.us };
    const enemies = new Set(state.wars.map((w) => w.enemy));
    const threat = Object.fromEntries(state.derived.threats.map((t) => [t.nation, t]));
    for (const id of state.nation_order) {
        if (id === me()) continue;
        const tr = state.treaties.filter((t) => (t.a === me() && t.b === id) || (t.b === me() && t.a === id));
        const t = threat[id];
        let col = DIPLO.neutral;
        if (enemies.has(id)) col = DIPLO.war;
        else if (tr.some((x) => x.type === 'alliance')) col = DIPLO.alliance;
        else if (tr.some((x) => x.type === 'guarantee')) col = DIPLO.guarantee;
        else if (t && t.tension >= 30) col = DIPLO.threat;
        else if (t && t.hostility >= 40) col = DIPLO.hostile;
        else if (tr.some((x) => x.type === 'nonaggression')) col = DIPLO.nonaggression;
        else if (state.nations[id].relations >= 30) col = DIPLO.friendly;
        h[id] = col;
    }
    for (const [victim, by] of Object.entries(state.control || {})) h[victim] = h[by] || DIPLO.neutral;
    return h;
}

// renderMapLegend: what the colours and marks on the map mean, for the mode shown.
function renderMapLegend() {
    const el = $('map-legend');
    if (!el || !mapView) return;
    const sw = (c, t, cls = '') => `<span class="lg-item"><i class="lg-sw ${cls}" style="background:${c}"></i>${t}</span>`;
    const ln = (c, t, cls = '') => `<span class="lg-item"><i class="lg-ln ${cls}" style="--c:${c}"></i>${t}</span>`;
    const dot = (c, t) => `<span class="lg-item"><i class="lg-dot" style="background:${c}"></i>${t}</span>`;
    const mode = mapView.mode;
    let rows = [];
    if (mode === 'diplomatic') {
        const used = new Set(Object.values(diplomaticColours()));
        rows.push(DIPLO_COLOURS.filter(([, c]) => used.has(c)).map(([, c, t]) => sw(c, t)).join(''));
    } else if (mode === 'terrain') {
        rows.push(['Plains', 'Grassland', 'Forest', 'Hills', 'Mountains', 'Marsh', 'Desert', 'Tundra'].map((k) => sw(`rgb(${PAINT_COLORS[k].join(',')})`, k)).join(''));
        rows.push('<span class="lg-note">Hills, mountains, forest, marsh and rivers help the defender.</span>');
    } else if (mode === 'industry') {
        rows.push('<span class="lg-note">A picture per plant in the province; the number is how many. Faded: idle for want of goods or workers.</span>');
    } else {
        const own = mapView.m?.owners?.find((o) => o.id === me());
        rows.push(sw(own?.color || '#888', esc(nationName(me()))) +
            `<span class="lg-item"><i class="lg-sw" style="background:repeating-linear-gradient(135deg, ${own?.color || '#888'} 0 3px, #b9a98a 3px 6px)"></i>Occupied (stripes: the occupier's colour over the owner's)</span>`);
    }
    if (state.wars.length || (state.derived.world_wars || []).length) {
        const war = [];
        if (state.wars.length) war.push(ln('#ff4a2a', 'Our front'));
        if ((state.derived.world_wars || []).length) war.push(ln('#f0a040', 'Other wars', 'dash'));
        if (state.wars.length) {
            war.push(ln('rgba(255,140,0,0.95)', 'Our attack orders', 'arrow'), ln('rgba(190,30,30,0.75)', 'Enemy thrusts', 'arrow'),
                dot('#3c8d40', 'Taken'), dot('#d08a1a', 'Attack failed'), dot('#2f6db5', 'Held'), dot('#c0392b', 'Lost'),
                ln('#4caf50', 'Advanced', 'dash'), ln('#e04a3a', 'Retreated', 'dash'), sw('#8e2a22', 'Enemy force (estimate)', 'box'),
                sw('#a58f62', 'Out of supply', 'box'));
        }
        war.push(ln('#5adc6a', 'Won this month'), ln('#ff5040', 'Lost this month'));
        rows.push(war.join(''));
    }
    const open = localStorage.getItem('mapLegend') !== 'closed';
    el.innerHTML = `<button class="lg-head" id="lg-toggle">${icon('flag', 13)} Legend ${open ? '▾' : '▸'}</button>${open ? rows.map((r) => `<div class="lg-row">${r}</div>`).join('') : ''}`;
    $('lg-toggle').onclick = () => { localStorage.setItem('mapLegend', open ? 'closed' : 'open'); renderMapLegend(); };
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
    d.threats = d.threats || [];
    d.intermarium = d.intermarium || [];
    const treatiesWith = (id) => state.treaties.filter((t) => t.has_pol !== false && ((t.a === me() && t.b === id) || (t.b === me() && t.a === id)));
    let html = `<div class="chips"><span class="chip">${icon('flag', 14)}<span>Alignment</span><b>${esc(d.alignment)}</b></span>
        ${d.intermarium.length && me() === 'POL' ? `<span class="chip" title="Candidates for an Intermarium bloc">${icon('chain', 14)}<span>Intermarium</span><b>${d.intermarium.map(nationName).map(esc).join(', ')}</b></span>` : ''}</div>`;

    if (d.threats.length) {
        let body = `<div class="threats">${d.threats.map((t) => `<div class="threat ${t.tension >= 30 ? 'hot' : ''}">
            <div class="row"><b>${esc(nationName(t.nation))}</b><span class="${t.tension >= 30 ? 'neg' : 'muted'}">${esc(t.assessment)}</span></div>
            <div class="th-label"><span>Our deterrence</span><span>Its force</span></div>${tugBar(t.deterrence, t.force)}
            <div class="th-prep" title="War preparations ${num(t.tension)}%"><span>War preparations</span><span class="track"><i style="width:${t.tension}%;background:${t.tension >= 70 ? '#d0503f' : 'var(--accent)'}"></i></span></div>
            </div>`).join('')}</div>`;
        html += section('threats', 'Threats', 'sword', body, true,
            'Deterrence is our military strength plus our allies\' strength weighted by how reliable they are (France 30%, Britain 20%, neighbours 70–90%). A power with territorial claims prepares for war when it is hostile and much stronger than our deterrence.');
    }

    if (d.world_wars.length) {
        const body = d.world_wars.map((w) => `<div class="card"><div class="row"><b>${esc(w.name)}</b><span class="muted">since ${esc(w.start)}</span></div>
            <div class="th-label"><span>${w.side_a.map(nationName).map(esc).join(', ')}</span><span>${w.side_b.map(nationName).map(esc).join(', ')}</span></div>
            ${tugBar(w.strength_a, w.strength_b).replace(/we are|enemy/g, (m) => (m === 'we are' ? 'left' : 'right'))}
            ${w.taken?.length ? `<div class="note">Last month: ${w.taken.slice(0, 6).map(esc).join('; ')}${w.taken.length > 6 ? ` and ${w.taken.length - 6} more` : ''}.</div>` : ''}
            ${w.front?.length ? `<button class="small" data-war-map="${w.id}">${icon('globe', 13)} Show the front on the map</button>` : '<div class="note">No land front: fought at sea and in the air.</div>'}</div>`).join('');
        html += section('worldwars', 'Wars in the world', 'globe', body, true);
    }

    const cards = [], gone = [];
    for (const id of state.nation_order) {
        if (id === me()) continue;
        const n = state.nations[id];
        const by = state.control && state.control[id];
        if (by) { gone.push(`${esc(nationName(id))} <span class="muted">(${esc(nationName(by))})</span>`); continue; }
        const tr = treatiesWith(id).map((t) => `<span class="tag cond" title="${esc(t.name)} (since ${esc(t.since)})${t.against ? ' — only against ' + esc(nationName(t.against)) : ''}">${TREATY_NAMES[t.type]}${t.against ? '*' : ''}
            <button class="x" data-cancel-treaty="${t.id}" title="Denounce">✕</button></span>`).join('');
        const w = d.willingness[id];
        const btn = (typ, label, ic) => {
            if (treatiesWith(id).some((t) => t.type === typ && !t.against)) return '';
            const x = w[typ];
            if (x.reason && x.score <= -100) return `<button class="small" disabled title="${esc(label)}: ${esc(x.reason)}">${icon(ic, 13)} ${label}</button>`;
            const cls = x.score >= x.need ? 'ok' : '';
            return `<button class="small ${cls}" data-treaty="${typ}" data-partner="${id}" title="${label}: willingness ${num(x.score)}, needs ${num(x.need)}${cls ? ' — likely to accept' : ''}">${icon(ic, 13)} ${label}</button>`;
        };
        const cls = n.relations <= -40 ? 'hostile' : n.relations >= 40 ? 'friendly' : '';
        cards.push(`<div class="nation-card ${cls}" title="${esc(n.agenda)}">
            <div class="row"><b>${esc(nationName(id))}</b><span class="nc-rel ${n.relations >= 0 ? 'pos' : 'neg'}">${n.relations >= 0 ? '+' : ''}${num(n.relations)}</span></div>
            ${relBar(n.relations)}
            <div class="nc-figs"><span title="GDP, mln zł a year · growth ${num(n.gdp_growth * 100, 1)}%">${icon('gdp', 12)} ${short(n.gdp)} <span class="${n.gdp_growth >= 0 ? 'pos' : 'neg'}">${n.gdp_growth >= 0 ? '▲' : '▼'}</span></span>
              <span title="Military strength">${icon('helmet', 12)} ${short(n.military_stock)}</span></div>
            ${tr ? `<div class="nc-treaties">${tr}</div>` : ''}
            <div class="nc-btns"><button class="small" data-mission="${id}" title="Mission: 10 mln zł, relations +5">${icon('people', 13)} Mission</button>
                ${btn('nonaggression', 'Pact', 'scroll')}${btn('alliance', 'Alliance', 'chain')}${(w.guarantee.score > -100) ? btn('guarantee', 'Guarantee', 'stability') : ''}
                ${id === 'LTU' && me() === 'POL' && !state.flags.wilno_compromise ? '<button class="small" data-wilno="1" title="Autonomy for Wilno: Lithuania +50, stability −6">Wilno compromise</button>' : ''}</div></div>`);
    }
    html += section('nations', 'Nations', 'flag', `<div class="nation-grid">${cards.join('')}</div>` +
        (gone.length ? `<div class="note">${icon('flag', 12)} Annexed: ${gone.join(', ')}</div>` : ''), true,
        'Hover a nation for its aims. Green buttons: the partner is likely to accept. * = an alliance limited to one aggressor.');

    const foreign = state.treaties.filter((t) => t.a !== me() && t.b !== me() && !t.secret);
    const flags = Object.entries(state.flags).filter(([, v]) => v).map(([k]) => `<span class="tag">${esc(k.replace(/_/g, ' '))}</span>`).join(' ');
    html += section('others', 'Treaties between other powers', 'scroll', `${foreign.map((t) => `<div>${esc(t.name)} <span class="muted">(${esc(nationName(t.a))} – ${esc(nationName(t.b))}, ${esc(t.since)})</span></div>`).join('') || '<span class="muted">—</span>'}
        <div style="margin-top:8px">${flags}</div>`, false);

    const tab = $('tab-world');
    const scroll = tab.scrollTop;
    tab.innerHTML = loc(html);
    tab.scrollTop = scroll;
    bindSections(tab);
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
    const entries = [...state.log].reverse().slice(0, 300);
    const months = [];
    for (const e of entries) {
        let m = months[months.length - 1];
        if (!m || m.date !== e.date) months.push(m = { date: e.date, items: [] });
        const ready = /^New formation ready: (.*)\.$/.exec(e.text);
        if (ready) {
            let g = m.items.find((x) => x.ready);
            if (!g) m.items.push(g = { ready: {}, category: 'military' });
            g.ready[ready[1]] = (g.ready[ready[1]] || 0) + 1;
            continue;
        }
        m.items.push(e);
    }
    $('log').innerHTML = months.map((m) => `<div class="log-month"><div class="log-date">${esc(m.date)}</div>${m.items.map((e) => {
        const text = e.ready ? `New formations ready: ${Object.entries(e.ready).map(([k, n]) => `${n > 1 ? n + ' × ' : ''}${k.toLowerCase()}`).join(', ')}.` : e.text;
        return `<div class="log-entry ${e.category}">${icon(LOG_ICONS[e.category] || 'scroll', 14)}<span>${esc(text)}</span></div>`;
    }).join('')}</div>`).join('');
}

function renderEvent() {
    const ev = state.pending_events[0];
    const art = (src) => {
        $('modal-art').innerHTML = src ? `<img src="${src}" alt="">` : '';
        $('modal-art').classList.toggle('hidden', !src);
    };
    if (!ev && state.game_over) {
        if (renderEvent.dismissed) { $('modal').classList.add('hidden'); return; }
        $('modal').classList.remove('hidden');
        art(Art.has('events', 'ruins') ? Art.url('events', 'ruins') : null);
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
    art(eventArt(ev.id));
    $('modal-date').textContent = ev.date;
    $('modal-title').textContent = ev.title;
    $('modal-text').textContent = ev.text;
    const names = Object.keys(state.nations).map((id) => nationName(id)).concat(['UK', 'Soviet Russia', 'USSR']);
    $('modal-choices').innerHTML = ev.choices.map((c, i) =>
        `<button class="choice" data-choice="${i}"><span class="choice-label">${esc(c.label)}</span>${c.effect ? `<span class="chips">${effectChips(c.effect, names)}</span>` : ''}</button>`).join('');
    $('modal-choices').querySelectorAll('[data-choice]').forEach((b) =>
        b.onclick = () => act('/event', { id: ev.id, choice: parseInt(b.dataset.choice, 10) }));
}

const BUDGET_COLOURS = { military: '#9b4a3c', industry: '#b98a3e', infrastructure: '#6f8a4a', education: '#4f7fa8', science: '#7f62a8', administration: '#8a8070' };

const BUDGET_ICONS = { military: 'helmet', industry: 'factory', infrastructure: 'rail', education: 'book', science: 'flask', administration: 'stability' };
// One click budgets; the sliders stay for fine-tuning.

const BUDGET_PRESETS = [
    ['Balanced', 'gear', { military: 0.2, industry: 0.2, infrastructure: 0.15, education: 0.15, science: 0.1, administration: 0.2 }],
    ['Build', 'factory', { military: 0.1, industry: 0.3, infrastructure: 0.25, education: 0.15, science: 0.08, administration: 0.12 }],
    ['Rearm', 'helmet', { military: 0.5, industry: 0.15, infrastructure: 0.1, education: 0.05, science: 0.08, administration: 0.12 }],
    ['Science', 'flask', { military: 0.1, industry: 0.15, infrastructure: 0.1, education: 0.3, science: 0.25, administration: 0.1 }],
];

const LOG_ICONS = { warning: 'thermo', event: 'scroll', research: 'flask', goal: 'star', war: 'sword', world: 'globe',
    diplomacy: 'flag', economy: 'coin', military: 'helmet', politics: 'stability', industry: 'factory', navy: 'anchor', air: 'plane' };

// renderLog: the months, newest first, each under its own heading; repeated
// notices (new formations) are counted on one line.

const BRANCH_ICONS = { industry: 'factory', agriculture: 'growth', infrastructure: 'rail', science: 'atom', military: 'helmet' };

// renderResearch: the technologies as a tree. One lane per branch; a
// technology sits one column to the right of its last prerequisite, and
// lines join them. Hover for what it does; click an available one to start.

function techIcon(t, size) {
    return Art.has('tech', t.id) ? `<img loading="lazy" class="tech-ico" src="${Art.url('tech', t.id)}" width="${size}" height="${size}" alt="">`
        : `<span class="tech-ico fallback" style="width:${size}px;height:${size}px">${icon(BRANCH_ICONS[t.branch], size * 0.6)}</span>`;
}

// renderAdvisers: the minister for the screen in view, over its banner,
// and the treasury's word above the budget.
function renderAdvisers() {
    const left = advice('left');
    $('adviser-left').innerHTML = left ? adviserCard(...left) : '';
    const slot = $('adviser-tab');
    const a = activeTab !== 'map' && activeTab !== 'charts' ? advice(activeTab) : null;
    slot.classList.toggle('hidden', !a);
    slot.innerHTML = a ? adviserCard(...a) : '';
}

const POSTURE_ICONS = { attack: 'sword', defend: 'stability', delay: 'growth' };

// tugBar: our strength against theirs as one bar; the split is the balance.

function tugBar(ours, theirs) {
    const tot = Math.max(1, ours + theirs);
    const ratio = theirs / Math.max(ours, 1);
    const verdict = ratio >= 1.05 ? `enemy ${num(ratio, 1)}× stronger` : ratio <= 0.95 ? `we are ${num(1 / Math.max(ratio, 0.01), 1)}× stronger` : 'even';
    return `<div class="tug" title="Ours ${num(ours)} · theirs ${num(theirs)}"><span class="tug-us" style="width:${(ours / tot) * 100}%">${short(ours)}</span>
        <span class="tug-them" style="width:${(theirs / tot) * 100}%">${short(theirs)}</span><span class="tug-v ${ratio > 1.05 ? 'bad' : 'good'}">${verdict}</span></div>`;
}

function peaceMenu(enemy, keys) {
    return `<details class="peace-menu"><summary class="small">${icon('flag', 14)} Offer peace…</summary><div class="peace-opts">${keys.map((k) =>
        `<button class="small" data-peace="${enemy}" data-terms="${k}" title="${esc(PEACE_TERMS[k][1])}"><b>${PEACE_TERMS[k][0]}</b><span>${esc(PEACE_TERMS[k][1])}</span></button>`).join('')}</div></details>`;
}

const ARMY_HELP = 'To attack: be at war with the enemy; on the Map click your army, then an enemy province next to it (red arrows and ⚔ markers); read the forecast, then press Week ▶. Further away: move the army first; from a port land on an enemy coast once a fleet holds the sea; airborne armies drop up to four provinces beyond the front. ' +
    'Armies left to the general staff (AUTO) are ordered automatically, attacking when the directive is Offensive; any order you give takes an army under your command. Formations in no army form the garrison. ' +
    'Holding armies back up neighbouring provinces with half their strength and counter-attack when one falls. Organisation falls when an army fights or marches and recovers in a quiet week; a rested army strikes 10% harder.';

const GOOD_ART = { ore: 'iron' };

function relBar(v) {
    const w = Math.min(100, Math.abs(v)) / 2;
    return `<span class="rel-bar" title="Relations ${num(v)}"><i class="${v >= 0 ? 'pos' : 'neg'}" style="width:${w}%;left:${v >= 0 ? 50 : 50 - w}%"></i></span>`;
}

function hemicycle(parties, shares) {
    const rows = 5, R0 = 38, R1 = 92, seats = [];
    const radii = Array.from({ length: rows }, (_, i) => R0 + ((R1 - R0) * i) / (rows - 1));
    const per = radii.map((r) => Math.round((100 * r) / radii.reduce((a, b) => a + b, 0)));
    per[rows - 1] += 100 - per.reduce((a, b) => a + b, 0);
    radii.forEach((r, i) => {
        for (let k = 0; k < per[i]; k++) {
            const a = Math.PI - (Math.PI * (k + 0.5)) / per[i];
            seats.push({ a, x: 100 + r * Math.cos(a), y: 100 - r * Math.sin(a) });
        }
    });
    seats.sort((p, q) => q.a - p.a);
    const list = parties.filter((x) => (shares[x.id] || 0) > 0);
    const total = list.reduce((s, x) => s + shares[x.id], 0) || 1;
    let acc = 0, j = 0;
    const colour = seats.map((_, i) => {
        while (j < list.length - 1 && i + 0.5 > ((acc + shares[list[j].id]) / total) * seats.length) { acc += shares[list[j].id]; j++; }
        return list[j]?.color || '#555';
    });
    return `<svg class="hemicycle" viewBox="0 0 200 106">${seats.map((s, i) => `<circle cx="${s.x.toFixed(1)}" cy="${s.y.toFixed(1)}" r="4.1" fill="${colour[i]}"/>`).join('')}</svg>`;
}

const DEAL_ICONS = { loan: 'coin', trade: 'anchor', concession: 'factory', arms: 'helmet', licence: 'flask' };

const DEAL_NAMES = { loan: 'Loan', trade: 'Trade treaty', concession: 'Concession', arms: 'Arms', licence: 'Licence' };

// termChips: the terms of a deal as chips, conditions as tags.

function termChips(type, t) {
    const c = [];
    const chip = (ic, label, v, tip = '') => c.push(`<span class="chip" ${tip ? `title="${esc(tip)}"` : ''}>${icon(ic, 13)}<span>${label}</span><b>${v}</b></span>`);
    if (type === 'loan') {
        chip('coin', 'Amount', `${num(t.amount)} mln`);
        chip('growth', 'Interest', `${num(t.interest_rate * 100, 2)}%`);
        chip('scroll', 'Term', `${num(t.duration_months / 12, 0)} yrs`);
        if (t.grace_months) chip('star', 'Grace', `${t.grace_months} mo`, 'Months of interest only before repayments start');
    } else if (type === 'arms') {
        const u = state.derived.unit_types.find((x) => x.id === t.sector);
        chip('helmet', esc(u?.name || t.sector), `${t.quantity} ×`);
        chip('coin', 'Price', `${num(t.amount)} mln`);
        if (t.duration_months) { chip('growth', 'Interest', `${num(t.interest_rate * 100, 2)}%`); chip('scroll', 'Credit', `${num(t.duration_months / 12)} yrs`); }
        else chip('money', 'Paid', 'in cash');
    } else if (type === 'licence') {
        chip('flask', esc(state.derived.techs.find((x) => x.id === t.sector)?.name || t.sector), `${num(t.amount)} mln`);
    } else if (type === 'trade') {
        chip('anchor', 'Tariffs', `−${num(t.tariff_cut * 100)}%`);
        chip('scroll', 'Term', `${num(t.duration_months / 12, 0)} yrs`);
    } else {
        chip('factory', esc(state.derived.sectors[t.sector] || t.sector), `${num(t.amount)} mln`);
        chip('growth', 'To the investor', `${num(t.interest_rate * 100, 1)}%/yr`);
        chip('scroll', 'Term', `${num(t.duration_months / 12, 0)} yrs`);
    }
    for (const k of t.conditions || []) {
        const x = state.derived.conditions[k];
        c.push(`<span class="tag cond" title="${esc(x?.description)}">${esc(x?.name || k)}</span>`);
    }
    return `<div class="chips">${c.join('')}</div>`;
}

const AIR_ICONS = { front: 'sword', defend: 'stability', support: 'helmet', strategic: 'factory', naval: 'anchor', reserve: 'star' };

const AIR_SHORT = { front: 'Over the front', defend: 'Defend cities', support: 'Support the army', strategic: 'Strategic bombing', naval: 'Strike fleets', reserve: 'Reserve' };

const FLEET_ORDER_ICONS = { hold: 'anchor', move: 'globe', raid: 'sword', bombard: 'factory', strike: 'plane' };

// shipTiles: the ships of a fleet or of the port as small pictures with counts.

function shipTiles(ships, size = 40) {
    const types = state.derived.unit_types.filter((t) => (ships?.[t.id] || 0) >= 0.05);
    if (!types.length) return '<span class="muted">none</span>';
    return `<span class="ship-tiles">${types.map((t) => `<span class="ship-tile" title="${esc(t.name)}: ${num(ships[t.id], 1)}">${unitPic(t, size)}<b>${num(ships[t.id], ships[t.id] % 1 ? 1 : 0)}</b></span>`).join('')}</span>`;
}

// armsMarket: the sellers as cards; an order panel opens under the one chosen.
function armsMarket() {
    const d = state.derived;
    let body = '<div class="sellers">';
    for (const [id, cat] of Object.entries(d.arms_catalog)) {
        if (id === me()) continue;
        const n = state.nations[id];
        const units = cat.units.filter((o) => state.date.year >= o.from);
        const lic = cat.licences.filter((o) => state.date.year >= o.from && !state.tech.researched[o.item]);
        if (!units.length && !lic.length) continue;
        const open = armsOrder && armsOrder.seller === id;
        body += `<div class="seller ${open ? 'open' : ''}"><div class="row"><b>${esc(nationName(id))}</b><span class="nc-rel ${n.relations >= 0 ? 'pos' : 'neg'}">${n.relations >= 0 ? '+' : ''}${num(n.relations)}</span></div>
            ${relBar(n.relations)}
            <div class="wares">${units.map((o) => {
                const u = d.unit_types.find((x) => x.id === o.item);
                return `<button class="ware ${open && armsOrder.item === o.item ? 'on' : ''}" data-arms="${id}" data-item="${o.item}" data-price="${o.price}" title="${esc(u.name)}: ${num(o.price)} mln zł each">${unitPic(u, 44)}<span>${esc(u.name)}</span><b>${num(o.price)}</b></button>`;
            }).join('')}
            ${lic.map((o) => {
                const t = d.techs.find((x) => x.id === o.item);
                return `<button class="ware lic" data-licence="${id}" data-item="${o.item}" title="Licence: ${esc(t.name)} — 70% of the technology at once, ${num(o.price)} mln zł">${techIcon(t, 40)}<span>${esc(t.name)}</span><b>${num(o.price)}</b></button>`;
            }).join('')}</div>
            ${open ? armsPanel() : ''}</div>`;
    }
    return body + '</div>';
}

let armsOrder = null;

function armsPanel() {
    const o = armsOrder;
    const u = state.derived.unit_types.find((x) => x.id === o.item);
    const total = o.qty * o.price;
    return `<div class="arms-panel">
        <div class="ap-row">${unitPic(u, 32)}<b>${esc(u.name)}</b>
          <span class="stepper"><button class="small" data-ao="qty" data-v="-1">−</button><b>${o.qty}</b><button class="small" data-ao="qty" data-v="1">+</button></span>
          <span>= <b>${num(total)}</b> mln zł</span></div>
        <div class="switch ap-pay"><button class="${o.years ? '' : 'on'}" data-ao="years" data-v="0">${icon('coin', 13)} Cash now</button>
          <button class="${o.years ? 'on' : ''}" data-ao="years" data-v="10">${icon('scroll', 13)} On credit</button></div>
        ${o.years ? `<div class="ap-row"><label>Years <input type="number" id="ao-years" min="1" max="30" value="${o.years}"></label>
          <label>Interest % <input type="number" id="ao-rate" min="0" max="20" step="0.25" value="${o.rate}"></label>
          <span class="muted">≈ ${num(total * (o.rate / 1200) / (1 - Math.pow(1 + o.rate / 1200, -o.years * 12)), 1)} mln zł a month</span></div>` : ''}
        <div class="ap-row"><button class="primary" id="ao-go">${icon('globe', 14)} Propose</button><button class="small" id="ao-cancel">Cancel</button></div></div>`;
}

function bindArms(tab) {
    tab.querySelectorAll('[data-arms]').forEach((b) => b.onclick = () => {
        armsOrder = { seller: b.dataset.arms, item: b.dataset.item, price: +b.dataset.price, qty: 2, years: 0, rate: 7 };
        renderMilitary();
    });
    tab.querySelectorAll('[data-ao]').forEach((b) => b.onclick = () => {
        if (b.dataset.ao === 'qty') armsOrder.qty = Math.max(1, armsOrder.qty + +b.dataset.v);
        else armsOrder.years = +b.dataset.v;
        renderMilitary();
    });
    const sync = () => {
        if ($('ao-years')) armsOrder.years = Math.max(1, parseInt($('ao-years').value, 10) || 1);
        if ($('ao-rate')) armsOrder.rate = parseFloat($('ao-rate').value) || 0;
    };
    ['ao-years', 'ao-rate'].forEach((id) => $(id) && ($(id).onchange = () => { sync(); renderMilitary(); }));
    $('ao-cancel') && ($('ao-cancel').onclick = () => { armsOrder = null; renderMilitary(); });
    $('ao-go') && ($('ao-go').onclick = async () => {
        sync();
        const o = armsOrder;
        const data = await act('/propose', { partner: o.seller, type: 'arms',
            terms: { sector: o.item, quantity: o.qty, duration_months: o.years * 12, interest_rate: o.years ? o.rate / 100 : 0 } });
        if (data) {
            if (data.result.outcome === 'accepted') armsOrder = null;
            setState(data.state);
            toast(`${data.result.outcome.toUpperCase()}: ${data.result.message}`);
        }
    });
    tab.querySelectorAll('[data-licence]').forEach((b) => b.onclick = async () => {
        const t = state.derived.techs.find((x) => x.id === b.dataset.item);
        if (!confirm(`Buy the licence for ${t.name} from ${nationName(b.dataset.licence)}?`)) return;
        const data = await act('/propose', { partner: b.dataset.licence, type: 'licence', terms: { sector: b.dataset.item } });
        if (data) { setState(data.state); toast(`${data.result.outcome.toUpperCase()}: ${data.result.message}`); }
    });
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
        $('boot').querySelector('.boot-text').textContent = 'Recording the campaign from 1921 — a few seconds, the first time only…';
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
    uncover(); // the first step of a walkthrough opened from a link or the start screen
    const highlight = st.kind === 'highlight';
    const cl = st.click;
    // Highlights and clicks open their tab; month overviews leave the player where they are looking.
    if (st.tab && (highlight || cl || st.kind === 'turn')) showTab(st.tab);
    if (st.map_mode) document.querySelector(`.map-toolbar [data-mode="${st.map_mode}"]`)?.click();
    if (st.view) await mapReady; // after the re-centring a change of nation queues
    if (st.view === 'home') $('map-home').click();
    if (st.view === 'europe') $('map-europe').click();
    if (st.region && st.tab === 'map') { // the map follows the action: fly to a province off the screen
        await mapReady;
        const reg = mapView?.m?.regions.find((x) => x.name === st.region);
        if (reg) {
            const [sx, sy] = mapView.toScreen(reg.x, reg.y);
            const W = mapView.canvas.width / mapView.dpr, H = mapView.canvas.height / mapView.dpr;
            if (sx < W * 0.12 || sx > W * 0.88 || sy < H * 0.12 || sy > H * 0.88) mapView.flyTo(reg.x, reg.y, Math.max(mapView.zoom, 4.5));
        }
    }
    if ((st.sea || st.fleet) && st.tab === 'map') { // a step at sea: the fleet and where it goes
        await mapReady;
        const f = st.fleet && state.derived.navy?.fleets.find((x) => x.id === st.fleet);
        if (f) chooseFleet(f.id);
        const z = (state.derived.navy?.zones || []).find((x) => x.id === st.sea);
        const at = z || f;
        if (at) {
            mapView.flyTo(at.x, at.y, Math.max(mapView.zoom, 4.5));
            const b = (state.sea_battles || []).find((x) => x.zone === st.sea);
            if (b) setTimeout(() => mapFx?.burst(b.x, b.y, 'news', `✈ Carrier strike in the ${b.name}`, b.won ? '#7fc4ff' : '#e06a5a'), 700);
        }
    }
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
        const tgt = document.querySelector(cl.target);
        tgt?.closest('details')?.setAttribute('open', '');
        tgt?.scrollIntoView({ block: 'center', behavior: 'smooth' });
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
    uncover(); // never leave the loading screen up when a walkthrough fails to open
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
        if (b.kind === 'battle' || b.kind === 'raid' || b.kind === 'strike') battles.push({ x: b.x, y: b.y, intensity: b.kind === 'raid' ? 0.4 : 1, sea: true });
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
        const icon = { battle: '⚓', raid: '🌊', landing: '🚢', airdrop: '🪂', strike: '✈' }[b.kind] || '⚓';
        const what = { battle: `Naval battle in the ${b.name}${b.won ? ' — won' : ' — lost'}`, raid: `Raiders in the ${b.name}`,
            landing: `Landing in ${b.name}${b.won ? ' — ashore' : ' — thrown back'}`, airdrop: `Airdrop on ${b.name}${b.won ? ' — taken' : ' — failed'}`,
            strike: `Carrier strike in the ${b.name}` }[b.kind];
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
    // The month in four numbers: what changed at home.
    const a = prev.nations[me()], b = cur.nations[me()];
    const deltas = [];
    const dl = (ic, label, d, fmt, invert = false, tol = 0) => {
        if (Math.abs(d) <= tol) return;
        deltas.push(`<span class="chip ${(d > 0) !== invert ? 'good' : 'bad'}" title="${label}">${icon(ic, 13)}<b>${d > 0 ? '+' : '−'}${fmt(Math.abs(d))}</b></span>`);
    };
    if (a && b && cur.turn !== prev.turn) {
        dl('coin', 'Treasury, mln zł', b.treasury - a.treasury, (v) => num(v), false, 0.5);
        dl('gdp', 'GDP', b.gdp / Math.max(a.gdp, 1) - 1, (v) => `${num(v * 100, 1)}%`, false, 0.0005);
        dl('thermo', 'Inflation, points', (b.inflation - a.inflation) * 100, (v) => num(v, 1), true, 0.05);
        dl('stability', 'Stability', b.stability - a.stability, (v) => num(v), false, 0.5);
    }
    if (!located.length && !deltas.length) { box.classList.add('hidden'); return; }
    // Bursts where things happened, one after another.
    located.forEach((it, i) => mapFx?.burst(it.x, it.y, it.kind || 'news', `${it.icon} ${it.text}`, it.color, i * 700));
    box.innerHTML = `<h4><span>${esc(cur.week ? `${dateText(cur.date)}, week ${cur.week}` : dateText(prev.date))}</span><button class="small close" id="map-news-close">✕</button></h4>` +
        (deltas.length ? `<div class="chips news-deltas">${deltas.join('')}</div>` : '') +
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
                ${esc(info.terrain)}${info.river ? ', river' : ''} · ${lat} ${lon}${state?.fort_lines?.[info.region] ? `<br>${icon('helmet', 12)} Fortified: ${esc(state.fort_lines[info.region])}` : ''}${provinceGlance(info.region)}${hoverAction(info)}`);
            tip.style.left = `${e.offsetX + 14}px`;
            tip.style.top = `${e.offsetY + 14}px`;
            tip.classList.remove('hidden');
        },
    });
    mapReady = mapView.load('data/world.json').then(() => syncMapFx()).catch((e) => toast('Map failed to load: ' + e.message));
    document.querySelectorAll('.map-toolbar [data-mode]').forEach((b) => b.onclick = () => {
        mapView.mode = b.dataset.mode === 'diplomatic' ? 'diplomatic' : b.dataset.mode;
        document.querySelectorAll('.map-toolbar [data-mode]').forEach((x) => x.classList.toggle('active', x === b));
        if (state) { syncMap(); renderMapLegend(); }
        mapView.render();
    });
    const view = (lon, lat, zoom) => () => { mapView.zoom = zoom; mapView.centerOn(lon, lat); };
    $('map-home').onclick = () => view(...(HOME_VIEW[me()] || HOME_VIEW.POL))();
    $('map-europe').onclick = view(15, 50, 4.5);
    $('map-world').onclick = view(10, 20, 1.4);
    $('map-zoom-in').onclick = () => mapView.zoomStep(1);
    $('map-zoom-out').onclick = () => mapView.zoomStep(-1);
    // The wide map: on the Map tab the side panels fold to thin strips
    // (click one to unfold them); the choice is remembered.
    const wide = (on) => {
        document.body.classList.toggle('bigmap', on);
        $('map-big').classList.toggle('active', on);
        localStorage.setItem('wideMap', on ? '1' : '0');
    };
    $('map-big').onclick = () => wide(!document.body.classList.contains('bigmap'));
    for (const id of ['left', 'right']) {
        $(id).addEventListener('click', (e) => {
            if (document.body.classList.contains('bigmap') && document.body.classList.contains('on-map')) { e.stopPropagation(); wide(false); }
        }, true);
    }
    wide(localStorage.getItem('wideMap') === '1');
    document.body.classList.toggle('on-map', activeTab === 'map');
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
        // What stands here, as buildings: plants with their level, forts, the port.
        const built = plantList(prov).map(([t, n]) => {
            const w = plantWorking(t, prov);
            return `<div class="built ${w < 0.5 ? 'idle' : ''}" title="${esc(plantName(t))}: level ${n}, ${pct(w, 0)} working">${buildingImg(t, 46)}<b>${n}</b></div>`;
        });
        if (prov.fortification > 0) built.push(`<div class="built" title="Fortifications: level ${prov.fortification} of 5">${buildingImg('fort', 46)}<b>${prov.fortification}</b></div>`);
        if (prov.port) built.push(`<div class="built" title="Sea port">${buildingImg('port', 46)}</div>`);
        if (built.length) html += `<h3>Built here</h3><div class="built-row">${built.join('')}</div>`;
        const here = (state.projects || []).filter((p) => p.province === selectedRegion);
        if (here.length) {
            html += '<h3>Under construction</h3>' + here.map((p) => {
                const t = state.derived.project_types.find((x) => x.id === p.type);
                return `<div class="card"><div class="row"><span class="bld-name">${buildingImg(p.type, 30)}${esc(t?.name)}</span>
                    <button class="small danger" data-cancel-project="${p.id}">Cancel</button></div>
                    <div class="progress"><div style="width:${(p.progress / p.months) * 100}%"></div></div>
                    <div class="note">${p.progress}/${p.months} months · ${num(p.cost / p.months, 1)} mln zł/month</div></div>`;
            }).join('');
        }
        const total = (state.projects || []).length;
        html += `<h3>Build (${total}/8 projects nationwide)</h3><div class="project-grid">`;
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
            html += `<button class="project-tile" data-project="${t.id}" ${why ? 'disabled' : ''} title="${esc(t.name)}: ${esc(t.description)}">
                ${buildingImg(t.id, 44)}<span class="pt-name">${esc(t.name)}</span><span class="pt-cost">${why || `${num(t.cost)} mln · ${t.months} mo`}</span></button>`;
        }
        html += '</div>';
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
    $('btn-report').innerHTML = icon('scroll', 18);
    $('btn-menu').innerHTML = icon('menu', 18);
    $('btn-menu').onclick = (e) => { e.stopPropagation(); $('game-menu').classList.toggle('hidden'); };
    // The adviser sits over the banner; it fades once the screen scrolls past it.
    document.querySelectorAll('#center .tab').forEach((t) => t.addEventListener('scroll', () => {
        $('adviser-tab').style.opacity = t.scrollTop > 40 ? 0 : 1;
    }));
    document.addEventListener('click', () => $('game-menu').classList.add('hidden'));
    $('btn-end-turn').onclick = () => act('/endturn', { months: 1 });
    $('btn-end-week').onclick = () => act('/endweek', {});
    $('btn-report').onclick = showReport;
    $('btn-walk').onclick = () => startWalkthrough();
    $('btn-main').onclick = () => showStart();
    $('st-continue').onclick = () => {
        hideStart();
        if ((state?.turn || 0) === 0 && $('walk').classList.contains('hidden')) startTutorial(false);
    };
    $('st-new').onclick = () => $('btn-new').click();
    $('st-help').onclick = () => {
        if (me() !== 'POL') { toast('The tour shows Poland\'s screens: start a new game as Poland, or watch a walkthrough of your nation.'); return; }
        hideStart(); startTutorial(true);
    };
    document.querySelectorAll('.start-btn[data-panel]').forEach((b) => b.onclick = () =>
        startPanel(b.classList.contains('on') ? null : b.dataset.panel));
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
                hideStart();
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
        hideStart();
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
    $('btn-load').onclick = () => showStart('load');
    document.querySelectorAll('.tabs button').forEach((b) => b.onclick = () => {
        activeTab = b.dataset.tab;
        document.body.classList.toggle('on-map', activeTab === 'map');
        document.querySelectorAll('.tabs button').forEach((x) => x.classList.toggle('active', x === b));
        document.querySelectorAll('.tab').forEach((t) => t.classList.toggle('hidden', t.id !== 'tab-' + activeTab));
        if (activeTab === 'charts') renderCharts();
        if (activeTab === 'map' && mapView) mapView.resize();
        if (state) renderAdvisers();
        $('adviser-tab').style.opacity = ($('tab-' + activeTab)?.scrollTop || 0) > 40 ? 0 : 1;
    });
    document.addEventListener('keydown', (e) => {
        if (e.key === 'Escape' && selectedArmy) chooseArmy(null);
        const onMap = e.target === document.body && !$('tab-map').classList.contains('hidden') && $('tab-map').offsetParent;
        if (onMap && !e.metaKey && !e.ctrlKey && (e.key === '+' || e.key === '=')) { mapView.zoomStep(1); e.preventDefault(); return; }
        if (onMap && !e.metaKey && !e.ctrlKey && (e.key === '-' || e.key === '_')) { mapView.zoomStep(-1); e.preventDefault(); return; }
        if (!$('walk').classList.contains('hidden') && walk.steps && walk.i >= 0 && e.target === document.body) {
            if (e.key === 'ArrowRight') { stopWalkAuto(); showWalkStep(walk.i + 1); e.preventDefault(); return; }
            if (e.key === 'ArrowLeft') { stopWalkAuto(); showWalkStep(walk.i - 1); e.preventDefault(); return; }
        }
        if (e.key === 'Enter' && e.target === document.body && !state?.pending_events.length) act('/endturn', { months: 1 });
    });
}

// ---------- start screen ----------

// cover hides the game behind the loading screen while another one is
// opened (a walkthrough, a saved game), so the old nation does not flash
// up first; uncover shows it once the new one is drawn, map included.
function cover(text) {
    $('boot').querySelector('.boot-text').textContent = text;
    document.documentElement.classList.add('booting', 'no-start');
}
async function uncover() {
    if (!document.documentElement.classList.contains('booting')) return;
    await mapReady;
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
    document.documentElement.classList.remove('booting');
}

// showStart: the title screen and its menu; panel opens a list beside it
// (walk: the walkthroughs, load: the saved games).
function showStart(panel) {
    $('game-menu').classList.add('hidden');
    const started = (state?.turn || 0) > 0;
    const what = state ? `${nationName(me())}, ${dateText(state.date)}` : '';
    $('st-continue-label').textContent = started ? 'Continue' : 'Play';
    $('st-continue-what').textContent = started ? `${what} — the game in progress`
        : `${what}: the first month${me() === 'POL' ? ', with a short tour' : ''}`;
    document.documentElement.classList.remove('no-start');
    $('start').classList.remove('hidden');
    startPanel(panel || null);
}

function hideStart() { $('start').classList.add('hidden'); }

async function startPanel(which) {
    const p = $('start-panel');
    document.querySelectorAll('.start-btn[data-panel]').forEach((b) => b.classList.toggle('on', b.dataset.panel === which));
    if (!which) { p.classList.add('hidden'); return; }
    p.classList.remove('hidden');
    p.innerHTML = '<p class="note">Loading…</p>';
    try {
        if (which === 'walk') {
            const r = await api('/walkthrough');
            p.innerHTML = `<h3>Walkthroughs</h3><p class="note">A whole campaign replayed click by click: a golden arrow points at every click, with what to do and why. Watching one replaces the game in progress — save it first to keep it.</p>` +
                r.plans.map((pl) => `<div class="start-row"><div><b>${esc(pl.title)}</b><p>${esc(pl.summary)}</p></div>
                    <button class="small ok" data-st-walk="${pl.id}">Watch ▶</button></div>`).join('');
            p.querySelectorAll('[data-st-walk]').forEach((b) => b.onclick = () => { cover('Opening the walkthrough…'); hideStart(); startWalkthrough(1, b.dataset.stWalk); });
        } else if (which === 'load') {
            const r = await api('/saves');
            const list = r.details || r.saves.map((f) => ({ file: f }));
            p.innerHTML = `<h3>Load game</h3>` + (list.length
                ? `<p class="note">Saved campaigns, the newest first. To save, use ☰ → Save in the game.</p>` +
                  list.slice(0, 40).map((s) => `<div class="start-row"><div><b>${esc(s.nation ? nationName(s.nation) : 'Campaign')} · ${esc(s.date || s.file)}</b>
                    <p>Saved ${esc(s.saved || '')}</p></div><button class="small ok" data-st-load="${esc(s.file)}">Load</button></div>`).join('')
                : '<p class="note">No saved campaigns yet. To save, use ☰ → Save in the game.</p>');
            p.querySelectorAll('[data-st-load]').forEach((b) => b.onclick = async () => {
                budgetDraft = null;
                closeWalkthrough();
                cover('Loading the game…');
                const d = await act('/load', { filename: b.dataset.stLoad });
                if (d) { hideStart(); toast(`Loaded: ${nationName(me())}, ${dateText(d.date)}.`); }
                uncover();
            });
        }
    } catch (e) { p.innerHTML = `<p class="note">${esc(e.message)}</p>`; }
}

// cssReady: the full stylesheet is in (it loads without holding back the
// first paint; the game is laid out only after it).
function cssReady() {
    const link = document.querySelector('link[href="campaign.css"]');
    if (window.cssLoaded || !link || link.media !== 'print') return Promise.resolve();
    return new Promise((ok) => {
        window.addEventListener('css-ready', ok, { once: true });
        link.addEventListener('load', ok, { once: true });
        link.addEventListener('error', ok, { once: true });
        setTimeout(ok, 4000); // never wait for ever: the game is usable, if plainer, without it
    });
}

(async function init() {
    await cssReady();
    bindTopbar();
    initMap();
    try {
        state = await (window.bootState || api('')); // asked for from the page's head
        buildProposeForm();
        render();
        const q = new URLSearchParams(location.search);
        const walkAt = parseInt(q.get('walk'), 10);
        if (walkAt > 0) cover('Opening the walkthrough…'); // until its own game is drawn
        else document.documentElement.classList.remove('booting');
        Art.ready.then(() => render()); // pictures once their lists are in
        const tabBtn = document.querySelector(`.tabs [data-tab="${location.hash.slice(1)}"]`);
        if (tabBtn) tabBtn.click();
        if (walkAt > 0) startWalkthrough(walkAt, q.get('plan') || 'careful');
        else if (location.hash === '#report') showReport();
        else if (!location.hash) showStart(); // a plain visit opens on the start screen (shown from the first paint)
        if (walkAt > 0 || location.hash) hideStart();
    } catch (e) {
        document.documentElement.classList.remove('booting');
        toast('Cannot reach the server: ' + e.message);
    }
})();
