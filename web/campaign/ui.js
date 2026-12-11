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
        this.ready = Promise.all(['events', 'tech', 'banners'].map((s) =>
            fetch(`img/${s}/index.json`).then((r) => (r.ok ? r.json() : [])).catch(() => [])
                .then((ids) => { this.sets[s] = new Set(ids); })));
        return this.ready;
    },
    has(set, id) { return !!this.sets[set]?.has(id); },
    url(set, id) { return `img/${set}/${id}.${set === 'tech' ? 'png' : 'jpg'}`; },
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
