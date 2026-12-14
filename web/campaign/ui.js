// Campaign UI — pictures in place of text: a small icon set, effect chips
// for event choices and technologies, and the painted art (event
// illustrations, technology icons, screen banners) made by cmd/sprites.
'use strict';

// ---------- icons (24×24, drawn with the current text colour) ----------

const ICON_PATHS = {
    coin: '<ellipse cx="12" cy="6" rx="7" ry="2.6"/><path d="M5 6v4c0 1.4 3.1 2.6 7 2.6s7-1.2 7-2.6V6"/><path d="M5 10v4c0 1.4 3.1 2.6 7 2.6s7-1.2 7-2.6v-4"/><path d="M5 14v4c0 1.4 3.1 2.6 7 2.6s7-1.2 7-2.6v-4"/>',
    gdp: '<path d="M4 20V10M9.3 20v-6M14.6 20V8M20 20V4"/><path d="M3 20.5h18"/>',
    growth: '<path d="M3 17l6-6 4 4 8-8"/><path d="M15 7h6v6"/>',
    thermo: '<path d="M10 4a2 2 0 0 1 4 0v10.3a4 4 0 1 1-4 0z"/><path d="M12 9v8"/>',
    stability: '<path d="M3 9l9-5 9 5z"/><path d="M5 9v9M9.7 9v9M14.3 9v9M19 9v9"/><path d="M3 20.5h18"/>',
    debt: '<path d="M7 3h8l4 4v14H7z"/><path d="M15 3v4h4"/><path d="M10 11h6M10 14.5h6M10 18h4"/>',
    flask: '<path d="M9.5 3h5M10.5 3v6L5 19a1.4 1.4 0 0 0 1.2 2h11.6a1.4 1.4 0 0 0 1.2-2L13.5 9V3"/><path d="M7.5 15h9"/>',
    helmet: '<path d="M3 16a9 9 0 0 1 18 0z"/><path d="M2 16h20M12 7v9"/>',
    flag: '<path d="M5 21V4"/><path d="M5 4h11l-2 4 2 4H5"/>',
    anchor: '<circle cx="12" cy="5" r="2"/><path d="M12 7v14M8 11h8M4 14a8 8 0 0 0 16 0"/>',
    factory: '<path d="M3 21V11l5 3v-3l5 3v-3l5 3V4h3v17z"/>',
    chain: '<rect x="2.5" y="8" width="11" height="8" rx="4"/><rect x="10.5" y="8" width="11" height="8" rx="4"/>',
    people: '<circle cx="9" cy="7.5" r="3.2"/><path d="M3 20a6 6 0 0 1 12 0"/><circle cx="17" cy="9" r="2.5"/><path d="M15.5 14.4A5 5 0 0 1 21.5 19"/>',
    rail: '<path d="M8 3L5 21M16 3l3 18"/><path d="M6.8 7h10.4M6.2 12h11.6M5.5 17h13"/>',
    book: '<path d="M4 5a2 2 0 0 1 2-2h13v15H6a2 2 0 0 0-2 2z"/><path d="M4 20a2 2 0 0 0 2 1h13v-3"/>',
    star: '<path d="M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1-4.4-4.3 6.1-.9z"/>',
    work: '<rect x="3" y="7" width="18" height="13" rx="2"/><path d="M9 7V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2M3 13h18"/>',
    sword: '<path d="M14.5 17.5L3 6V3h3l11.5 11.5"/><path d="M13 19l6-6M16 16l4 4M19 21l2-2"/>',
    bulb: '<path d="M9 18h6M10 21h4"/><path d="M12 3a6 6 0 0 0-3.5 10.9V16h7v-2.1A6 6 0 0 0 12 3z"/>',
    money: '<rect x="2.5" y="6" width="19" height="12" rx="2"/><circle cx="12" cy="12" r="2.8"/><path d="M6 9.5v5M18 9.5v5"/>',
    globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.6 2.6 2.6 15.4 0 18M12 3c-2.6 2.6-2.6 15.4 0 18"/>',
    gear: '<circle cx="12" cy="12" r="3"/><path d="M12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5.3 5.3l2.1 2.1M16.6 16.6l2.1 2.1M5.3 18.7l2.1-2.1M16.6 7.4l2.1-2.1"/>',
    atom: '<circle cx="12" cy="12" r="1.6"/><ellipse cx="12" cy="12" rx="9" ry="3.6"/><ellipse cx="12" cy="12" rx="9" ry="3.6" transform="rotate(60 12 12)"/><ellipse cx="12" cy="12" rx="9" ry="3.6" transform="rotate(120 12 12)"/>',
    menu: '<path d="M4 6h16M4 12h16M4 18h16"/>',
    scroll: '<path d="M8 3h11a2 2 0 0 1 0 4h-2v12a2 2 0 0 1-2 2H5a2 2 0 0 1 0-4h2V5a2 2 0 0 1 1-2z"/><path d="M10 9h4M10 12.5h4"/>',
    plane: '<path d="M21 15.5l-8-4.5V5a1.5 1.5 0 0 0-3 0v6l-8 4.5v2l8-2.5v4l-2 1.5V22l3.5-1 3.5 1v-1.5l-2-1.5v-4l8 2.5z"/>',
    tank: '<path d="M3 15h18"/><rect x="2.5" y="15" width="19" height="5" rx="2.5"/><path d="M6 15v-3h9v3M10 12V9.5h4M14 10.5h7"/>',
};

function icon(name, size = 18, cls = '') {
    return `<svg class="ico ${cls}" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${ICON_PATHS[name] || ICON_PATHS.star}</svg>`;
}

// ---------- painted art ----------

// Art.has(set, id): whether the picture exists (each set's index.json lists
// them; missing ones fall back to the drawn look).
const Art = {
    sets: {},
    ready: null,
    load() {
        this.ready = Promise.all(['events', 'tech', 'banners', 'buildings', 'portraits', 'units', 'goods', 'doctrines'].map((s) =>
            fetch(`img/${s}/index.json`).then((r) => (r.ok ? r.json() : [])).catch(() => [])
                .then((ids) => { this.sets[s] = new Set(ids); })));
        return this.ready;
    },
    has(set, id) { return !!this.sets[set]?.has(id); },
    url(set, id) { return `img/${set}/${id}.${['tech', 'buildings', 'units', 'goods'].includes(set) ? 'png' : 'jpg'}`; },
};
Art.load();

// The illustration of each event; ids with a prefix (peace:SOV) by prefix.
const EVENT_ART = {
    riga: 'treaty', silesia: 'mines', gdynia: 'port', grabski: 'new_money', customs_war: 'customs', customs_peace: 'customs',
    locarno: 'treaty', may_coup: 'coup', no_coup: 'parliament', stabilisation_loan: 'bankers', crash: 'crash',
    swedish_match: 'matches', rapallo: 'secret_pact', axis: 'axis_parade', soviet_pact: 'treaty', hitler: 'torchlight',
    cop: 'steelworks', rambouillet: 'bankers', munich: 'crisis_map', danzig_demands: 'crisis_map', anschluss: 'occupation',
    prague: 'occupation', molotov_ribbentrop: 'secret_pact', operation_east: 'invasion', france_attacked: 'invasion',
    potsdam: 'treaty', reckoning: 'ruins', trinity: 'atom_bomb', trinity_second: 'atom_bomb', united_nations: 'treaty',
    iron_curtain: 'iron_curtain', marshall_plan: 'aid_ships', nato: 'treaty', soviet_bomb: 'atom_bomb', stalin_dies: 'funeral',
    common_market: 'europe', sputnik: 'space', year_of_africa: 'africa', cuban_crisis: 'blockade', oil_crisis: 'oil',
    strikes_1980: 'shipyard_strike', soviet_collapse: 'wall_falls', european_union: 'europe', pandemic: 'pandemic',
    fission: 'laboratory', readiness_1939: 'mobilisation',
    ger_ruhr: 'occupation', ger_rentenmark: 'new_money', ger_locarno: 'treaty', ger_hitler: 'torchlight', ger_rearm: 'mobilisation',
    ger_rhineland: 'occupation', ger_axis: 'axis_parade', ger_anschluss: 'occupation', ger_sudeten: 'crisis_map',
    ger_prague: 'occupation', ger_pact: 'secret_pact', ger_weiss: 'invasion', ger_gelb: 'invasion', ger_barbarossa: 'invasion',
    ger_steel: 'axis_parade',
    sov_nep: 'market_returns', sov_lenin: 'funeral', sov_five_year: 'steelworks', sov_purge: 'terror', sov_purge_ai: 'terror',
    sov_pact: 'secret_pact',
    jpn_washington: 'naval_treaty', jpn_earthquake: 'earthquake', jpn_suffrage: 'parliament', jpn_bank_panic: 'crash',
    jpn_zhang: 'crisis_map', jpn_london: 'naval_treaty', jpn_mukden: 'invasion', jpn_may15: 'coup', jpn_league: 'parliament',
    jpn_feb26: 'coup', jpn_marco_polo: 'invasion', jpn_axis: 'axis_parade', jpn_indochina: 'occupation', jpn_embargo: 'oil',
    jpn_hull_note: 'crisis_map', 'fareast:axis': 'axis_parade', 'fareast:bomb': 'atom_bomb', 'fareast:embargo': 'oil',
};
const EVENT_ART_PREFIX = { coalition: 'parliament', peace: 'armistice', ultimatum: 'crisis_map', join: 'invasion', partition: 'secret_pact' };

function eventArt(id) {
    const a = EVENT_ART[id] || EVENT_ART_PREFIX[id.split(':')[0]] || 'telegram';
    return Art.has('events', a) ? Art.url('events', a) : null;
}

// ---------- effects as chips ----------

// effectChips turns an effect line such as "Treasury −150, France +5,
// stability −3" into icons with green (good) or red (bad) changes.
function effectChips(text, nationNames) {
    if (!text) return '';
    const parts = text.split(/[,;]\s*(?![^(]*\))/).map((s) => s.trim()).filter(Boolean);
    return parts.map((part) => {
        const m = part.match(/^(.*?)\s*([+−–-])\s*([\d.]+)\s*(%|pts?|mln)?(.*)$/);
        if (!m || !m[1]) return `<span class="chip plain">${esc(part)}</span>`;
        const label = m[1].trim();
        const sign = m[2] === '+' ? 1 : -1;
        const kind = effectKind(label, nationNames);
        const good = kind.inverted ? sign < 0 : sign > 0;
        const amount = `${sign > 0 ? '+' : '−'}${m[3]}${m[4] === '%' ? '%' : ''}`;
        const rest = m[5].trim();
        return `<span class="chip ${good ? 'good' : 'bad'}" title="${esc(part)}">${icon(kind.icon, 14)}<span>${esc(label)}</span><b>${amount}</b>${rest ? `<i>${esc(rest)}</i>` : ''}</span>`;
    }).join('');
}

function effectKind(label, nationNames) {
    const l = label.toLowerCase();
    if (/inflation/.test(l)) return { icon: 'thermo', inverted: true };
    if (/stabil/.test(l)) return { icon: 'stability' };
    if (/treasury|tax|cost/.test(l)) return { icon: 'coin' };
    if (/capital|industr/.test(l)) return { icon: 'factory' };
    if (/trade|tariff/.test(l)) return { icon: 'anchor' };
    if (/military|army|soldier/.test(l)) return { icon: 'helmet' };
    if (/infrastructure|rail/.test(l)) return { icon: 'rail' };
    if (/lender|rating|credit/.test(l)) return { icon: 'star' };
    if (/research|science/.test(l)) return { icon: 'flask' };
    if (nationNames?.some((n) => l.includes(n.toLowerCase())) || /^(uk|ussr|soviet|french|british|german)/.test(l)) return { icon: 'flag' };
    return { icon: 'star' };
}

// What a technology does, in words and pips (▮ small, ▮▮ medium, ▮▮▮ large).
const TECH_EFFECTS = [
    ['productivity', 'The whole economy produces more', 'gdp', 0.05],
    ['industry', 'Factories produce more', 'factory', 0.1],
    ['infrastructure', 'Infrastructure money builds more', 'rail', 0.2],
    ['education', 'Schools work better', 'book', 0.1],
    ['integration', 'The country knits together faster (more taxes collected)', 'chain', 0.5],
    ['tax_efficiency', 'Taxes are collected better', 'coin', 0.1],
    ['research', 'Research goes faster', 'flask', 0.1],
    ['military', 'The army fights better', 'helmet', 0.1],
    ['stability', 'More stability', 'stability', 5],
];

function techEffectChips(t) {
    const out = [];
    for (const [k, words, ic, big] of TECH_EFFECTS) {
        const v = t.effects?.[k] || 0;
        if (v <= 0) continue;
        const pips = Math.max(1, Math.min(3, Math.ceil((v / big) * 3)));
        out.push(`<span class="chip good">${icon(ic, 14)}<span>${words}</span><b>${'▮'.repeat(pips)}</b></span>`);
    }
    if (t.unlocks) out.push(`<span class="chip unlock">${icon('bulb', 14)}<span>${esc(t.unlocks)}</span></span>`);
    return out.join('');
}

// Big numbers in a few characters: 227,085 → 227k.
function short(v) {
    const a = Math.abs(v);
    if (a >= 1e6) return `${num(v / 1e6, 1)}M`;
    if (a >= 1e4) return `${num(v / 1e3)}k`;
    if (a >= 1e3) return `${num(v / 1e3, 1)}k`;
    return num(v);
}

// ---------- advisers ----------

const ADVISER_NAMES = { finance: 'Treasury', diplomat: 'Foreign affairs', general: 'General staff', scientist: 'Academy of sciences',
    industrialist: 'Industry', politician: 'Prime minister', banker: 'The bankers', admiral: 'Admiralty' };

// adviserCard: a portrait and one line of advice; cls good, warn or bad.
function adviserCard(role, text, cls = '') {
    const pic = Art.has('portraits', role) ? `<img loading="lazy" src="${Art.url('portraits', role)}" alt="">` : `<span class="adv-fallback">${icon('people', 26)}</span>`;
    return `<div class="adviser ${cls}">${pic}<div><div class="adv-role">${ADVISER_NAMES[role] || role}</div><div class="adv-text">${text}</div></div></div>`;
}

// advice(tab): who speaks on a screen and what they say, from the state.
function advice(tab) {
    const p = state.nations[me()];
    const d = state.derived;
    const r = state.last_budget || {};
    const enemies = (state.wars || []).map((w) => nationName(w.enemy));
    switch (tab) {
    case 'left': {
        const spend = Math.max(1, r.spending || 1);
        if (r.printed > 0.05) return ['finance', `We printed ${num(r.printed, 1)} mln zł last month. Raise taxes or spend less, or prices will climb.`, 'bad'];
        if (p.inflation > 0.2) return ['finance', `Inflation is ${pct(p.inflation, 0)}. Balance the budget before anything else.`, 'bad'];
        if ((r.balance || 0) < -0.05 && p.treasury / -r.balance < 12) return ['finance', `The deficit empties the treasury in about ${num(p.treasury / -r.balance)} months.`, 'warn'];
        if (!p.currency_reformed && d.can_reform) return ['finance', 'The conditions are met: we can introduce the new currency now.', 'good'];
        if (p.treasury > spend * 6 && (r.balance || 0) >= 0) return ['finance', 'The treasury is full. That money could work in province projects.', 'good'];
        return ['finance', 'The books are in order.', ''];
    }
    case 'agreements': {
        const offers = state.proposals || [];
        if (offers.length) return ['banker', `${offers.length === 1 ? 'An offer waits' : `${offers.length} offers wait`} for your answer below.`, 'warn'];
        const missed = state.agreements.find((a) => a.status === 'active' && a.missed_in_a_row > 0);
        if (missed) return ['banker', `We missed a payment on ${esc(missed.name)}. Three in a row is a default.`, 'bad'];
        const best = (d.lenders || []).filter((l) => l.free > 50).sort((a, b) => a.indicative_rate - b.indicative_rate)[0];
        if (p.treasury < 100 && best) return ['banker', `The treasury is thin. ${esc(best.name)} would lend up to ${num(best.free)} mln at about ${num(best.indicative_rate * 100, 1)}%.`, 'warn'];
        return ['diplomat', 'Our creditors are paid on time. A trade treaty can lift exports.', ''];
    }
    case 'politics':
        if (p.stability < 35) return ['politician', `Stability is ${num(p.stability)}: strikes, a fallen government or a coup are close.`, 'bad'];
        {
            const disloyal = (state.provinces || []).filter((v) => !v.ceded && v.loyalty < 40).length;
            if (disloyal) return ['politician', `${disloyal} province${disloyal > 1 ? 's are' : ' is'} disloyal; their taxes are lost. Policies on minorities and land help.`, 'warn'];
        }
        return ['politician', 'The government is steady.', 'good'];
    case 'military':
    case 'war': {
        if (enemies.length) return ['general', `We are at war with ${enemies.map(esc).join(' and ')}. Give each army its order, then fight the week.`, 'bad'];
        const rivals = Object.entries(state.nations).filter(([id, n]) => id !== me() && n.relations < 0 && n.military_stock > 0)
            .sort((a, b) => b[1].military_stock - a[1].military_stock);
        if (rivals.length) {
            const [id, n] = rivals[0];
            const ratio = n.military_stock / Math.max(1, p.military_stock);
            if (ratio > 1.2) return ['general', `${esc(nationName(id))}, unfriendly to us, has an army ${num(ratio, 1)} times ours.`, ratio > 2 ? 'bad' : 'warn'];
        }
        return ['general', 'No unfriendly neighbour outmatches our army.', 'good'];
    }
    case 'industry': {
        let idle = 0;
        for (const v of state.provinces || []) for (const [t] of plantList(v)) if (plantWorking(t, v) < 0.5) idle++;
        if (idle) return ['industrialist', `${idle} plant${idle > 1 ? 's stand' : ' stands'} idle for lack of coal, ore, steel or power.`, 'warn'];
        const proj = (state.projects || []).length;
        if (proj) return ['industrialist', `${proj} project${proj > 1 ? 's are' : ' is'} under construction.`, ''];
        return ['industrialist', `Factories run at ${pct(p.utilization, 0)} of capacity. Build in the provinces from the map.`, ''];
    }
    case 'research': {
        const t = d.techs.find((x) => x.id === state.tech.current);
        if (t) {
            const m = state.tech.last_points > 0 ? Math.ceil((t.cost - t.progress) / state.tech.last_points) : null;
            return ['scientist', `${esc(t.name)} will be ready${m ? ` in about ${m} month${m > 1 ? 's' : ''}` : ' once science is funded'}.`, 'good'];
        }
        if (d.techs.some((x) => x.available && !x.researched)) return ['scientist', 'The laboratories are idle: choose what we study next.', 'bad'];
        return ['scientist', 'We have learned all science knows; our points wait for the next discovery.', ''];
    }
    case 'world': {
        if (enemies.length) return ['diplomat', `At war with ${enemies.map(esc).join(' and ')}. Allies would share the burden.`, 'warn'];
        const worst = Object.entries(state.nations).filter(([id]) => id !== me()).sort((a, b) => a[1].relations - b[1].relations)[0];
        if (worst && worst[1].relations < -40) return ['diplomat', `${esc(nationName(worst[0]))} is hostile (relations ${num(worst[1].relations)}). A pact or an ally would make us safer.`, 'warn'];
        return ['diplomat', 'No power threatens us openly.', 'good'];
    }
    }
    return null;
}

// ---------- buildings ----------

function buildingImg(type, size, extra = '') {
    return Art.has('buildings', type) ? `<img loading="lazy" class="bld" src="${Art.url('buildings', type)}" width="${size}" height="${size}" alt="" ${extra}>`
        : `<span class="bld fallback" style="width:${size}px;height:${size}px" ${extra}>${icon('factory', size * 0.55)}</span>`;
}

// ---------- sections, tips, unit pictures ----------

// section: a collapsible block that remembers whether it is open.
const sectOpen = {};
function section(id, title, ic, body, open = true, tip = '') {
    const o = sectOpen[id] ?? open;
    return `<details class="sect" data-sect="${id}" ${o ? 'open' : ''}><summary>${icon(ic, 17)}<span>${title}</span>${tip ? helpTip(tip) : ''}</summary><div class="sect-body">${body}</div></details>`;
}
function bindSections(root) {
    root.querySelectorAll('details.sect').forEach((d) => d.addEventListener('toggle', () => { sectOpen[d.dataset.sect] = d.open; }));
}
// helpTip: a "?" with the explanation on hover.
function helpTip(text) {
    return `<span class="help-tip" title="${esc(text)}">?</span>`;
}

const UNIT_KIND_ICON = { infantry: 'helmet', cavalry: 'helmet', armour: 'tank', motorised: 'tank', artillery: 'sword', air: 'plane', airborne: 'plane' };
// KIND_ART: the generic picture of a kind of troops no nation has its own of.
const KIND_ART = { airborne: 'any_paratroopers' };
// kindArt: the picture of a nation's kind of troops, if there is one.
function kindArt(nation, kind) {
    if (!kind) return null;
    if (Art.has('units', `${nation}_${kind}`)) return `${nation}_${kind}`;
    return KIND_ART[kind] && Art.has('units', KIND_ART[kind]) ? KIND_ART[kind] : null;
}
// unitPic: the painted sprite of a formation for the nation played, or an icon.
function unitPic(u, size) {
    const kind = (typeof armyKinds !== 'undefined' && armyKinds[u.id]) || '';
    // A generic picture of this very unit (ships, bombers) beats the nation's picture of its kind.
    if (Art.has('units', `any_${u.id}`)) return `<img loading="lazy" class="unit-pic" src="${Art.url('units', `any_${u.id}`)}" style="max-width:${size}px;max-height:${size * 0.8}px" alt="">`;
    const key = kindArt(me(), kind);
    if (key) return `<img loading="lazy" class="unit-pic" src="${Art.url('units', key)}" style="max-width:${size}px;max-height:${size * 0.8}px" alt="">`;
    return `<span class="unit-pic fallback" style="width:${size}px;height:${size * 0.8}px">${icon(u.branch === 'navy' ? 'anchor' : UNIT_KIND_ICON[kind] || 'helmet', size * 0.45)}</span>`;
}

// strengthBars: our army against the other powers'.
function strengthBars(ids) {
    const max = Math.max(1, ...ids.map((id) => state.nations[id]?.military_stock || 0));
    return `<div class="str-bars">${ids.map((id) => {
        const n = state.nations[id];
        const mine = id === me();
        const cls = mine ? 'me' : n.relations < -20 ? 'foe' : n.relations > 30 ? 'friend' : '';
        return `<div class="str-row ${cls}" title="${esc(nationName(id))}: ${num(n.military_stock)} · relations ${num(n.relations)}"><span class="l">${esc(nationName(id))}</span>
            <span class="track"><i style="width:${(n.military_stock / max) * 100}%"></i></span><span class="v">${short(n.military_stock)}</span></div>`;
    }).join('')}</div>`;
}
