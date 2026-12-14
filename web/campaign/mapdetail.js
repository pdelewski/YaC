// mapdetail.js: the world map in high resolution where it is seen up close.
//
// The painted map (map.js) is 4 pixels a tile: zoomed in, it is stretched
// many times. MapDetail covers the screen with pieces of the map painted
// at the pixels the zoom needs (8 to 64 a tile, never stretched more than
// twice), by workers (mapdetail-worker.js) so panning never waits: the
// soft map shows first and each sharp piece fades in over it when ready.
// Pieces are kept (the most recently used) for going back over them.

const DETAIL_LEVELS = [8, 16, 32, 64]; // pixels a tile
const DETAIL_PIECE = 512;              // pixels a side of every piece
const DETAIL_KEEP = 56;                // pieces kept in memory (~1 MB each)
const DETAIL_FADE = 220;               // ms for a new piece to fade in
const DETAIL_FROM = 8;                 // device pixels a tile where it starts (the base map is 4)

class MapDetail {
    constructor(view, paint) {
        this.view = view;
        this.cache = new Map();   // key -> {bmp, born}; in order of use
        this.pending = new Set(); // keys being painted
        this.wanted = [];         // [{key, job, d}] for the next idle worker
        const { width: W, height: H } = view.m;
        const init = {
            W, H, F: view.d.factor, terrains: view.m.terrains, grass: view.m.terrains.indexOf('Grassland'),
            cr: paint.cr, cg: paint.cg, cb: paint.cb, hgt: paint.hgt, depth: paint.depth,
            T: view.m.terrain, landT: view.landT,
            C: { PAPER, ATLAS_SHALLOW, ATLAS_DEEP, ATLAS_LINE, SEA_SHALLOW, SEA_DEEP, LAKE },
        };
        this.near = paint.nearWater; // fine rasters, cut to each piece's surroundings
        this.coast = paint.coastD;
        const n = Math.max(1, Math.min(3, (navigator.hardwareConcurrency || 2) - 1));
        this.workers = [];
        for (let i = 0; i < n; i++) {
            const w = new Worker('mapdetail-worker.js');
            w.busy = null;
            w.postMessage({ init });
            w.onmessage = (e) => this.done(w, e.data);
            w.onerror = () => { w.broken = true; w.busy = null; };
            this.workers.push(w);
        }
        this.nextId = 1;
    }

    // level: pixels a tile for the zoom (0: the painted map is sharp enough).
    level(z, dpr) {
        const zd = z * dpr;
        if (zd <= DETAIL_FROM) return 0;
        return DETAIL_LEVELS.find((l) => l >= zd / 2) || DETAIL_LEVELS[DETAIL_LEVELS.length - 1];
    }

    // draw puts the sharp pieces over the visible part of the map (tiles
    // x0..x1, y0..y1) and asks for the missing ones, nearest first.
    draw(ctx, x0, y0, x1, y1, mode) {
        const v = this.view, z = v.zoom, dpr = v.dpr;
        const ppt = this.level(z, dpr);
        this.wanted = [];
        if (!ppt) return;
        const n = DETAIL_PIECE / ppt; // tiles a side
        const { width: W, height: H } = v.m;
        const cx0 = Math.max(0, Math.floor(x0 / n)), cy0 = Math.max(0, Math.floor(y0 / n));
        const cx1 = Math.min(Math.ceil(W / n) - 1, Math.floor(x1 / n)), cy1 = Math.min(Math.ceil(H / n) - 1, Math.floor(y1 / n));
        const mx = (x0 + x1) / 2, my = (y0 + y1) / 2;
        const now = performance.now();
        // Faded in over a range of zoom, so its finer relief does not pop up at one step.
        const zA = Math.min(1, (z * dpr - DETAIL_FROM) / 6);
        let fading = false;
        for (let cy = cy0; cy <= cy1; cy++) {
            for (let cx = cx0; cx <= cx1; cx++) {
                const key = `${mode}|${ppt}|${cx}|${cy}`;
                const hit = this.cache.get(key);
                if (hit) {
                    this.cache.delete(key); this.cache.set(key, hit); // most recently used
                    const age = Math.min(1, (now - hit.born) / DETAIL_FADE), a = age * zA;
                    if (age < 1) fading = true;
                    if (age < 1) this.drawFallback(ctx, mode, ppt, cx, cy, n, zA);
                    this.put(ctx, hit.bmp, 0, 0, DETAIL_PIECE, cx * n, cy * n, n, a);
                    continue;
                }
                this.drawFallback(ctx, mode, ppt, cx, cy, n, zA);
                if (!this.pending.has(key)) {
                    const d = Math.hypot(cx * n + n / 2 - mx, cy * n + n / 2 - my);
                    this.wanted.push({ key, d, job: { mode, tx: cx * n, ty: cy * n, n, ppt } });
                }
            }
        }
        this.wanted.sort((a, b) => a.d - b.d);
        this.dispatch();
        if (fading) v.render();
    }

    // drawFallback: while a piece is painted, a sharper-than-the-base piece
    // already kept at another level, if one covers it.
    drawFallback(ctx, mode, ppt, cx, cy, n, alpha) {
        for (const l of DETAIL_LEVELS) {
            if (l === ppt || l < ppt / 4) continue;
            const n2 = DETAIL_PIECE / l;
            if (n2 < n) continue; // finer pieces are smaller: would need several
            const px = Math.floor(cx * n / n2), py = Math.floor(cy * n / n2);
            const hit = this.cache.get(`${mode}|${l}|${px}|${py}`);
            if (!hit) continue;
            const sx = (cx * n - px * n2) * l, sy = (cy * n - py * n2) * l;
            this.put(ctx, hit.bmp, sx, sy, n * l, cx * n, cy * n, n, alpha);
            return;
        }
    }

    // put draws a square of a piece onto tiles (tx, ty) .. +n, its edges on
    // whole device pixels so neighbouring pieces meet without hairlines.
    put(ctx, bmp, sx, sy, sw, tx, ty, n, alpha) {
        const v = this.view, dpr = v.dpr;
        const [ax, ay] = v.toScreen(tx, ty), [bx, by] = v.toScreen(tx + n, ty + n);
        const rx = Math.round(ax * dpr) / dpr, ry = Math.round(ay * dpr) / dpr;
        const rw = Math.round(bx * dpr) / dpr - rx, rh = Math.round(by * dpr) / dpr - ry;
        ctx.globalAlpha = alpha;
        ctx.drawImage(bmp, sx, sy, sw, sw, rx, ry, rw, rh);
        ctx.globalAlpha = 1;
    }

    dispatch() {
        for (const w of this.workers) {
            if (w.busy || w.broken || !this.wanted.length) continue;
            const { key, job } = this.wanted.shift();
            const id = this.nextId++;
            w.busy = { id, key };
            this.pending.add(key);
            w.postMessage({ ...job, id, slice: this.slice(job) });
        }
    }

    // slice: the fine rasters around a piece (one tile of margin).
    slice(job) {
        const { width: DW, height: DH, region: R, factor: F } = this.view.d;
        const x0 = Math.max(0, (job.tx - 1) * F), y0 = Math.max(0, (job.ty - 1) * F);
        const x1 = Math.min(DW, (job.tx + job.n + 1) * F), y1 = Math.min(DH, (job.ty + job.n + 1) * F);
        const w = x1 - x0, h = y1 - y0;
        const land = new Uint8Array(w * h), near = new Uint8Array(w * h), coast = new Uint16Array(w * h);
        for (let y = 0; y < h; y++) {
            const row = (y0 + y) * DW + x0;
            for (let x = 0; x < w; x++) {
                const k = row + x;
                land[y * w + x] = R[k] ? 1 : 0;
                near[y * w + x] = this.near[k];
                coast[y * w + x] = this.coast[k];
            }
        }
        return { x0, y0, w, h, land, near, coast };
    }

    async done(w, msg) {
        const job = w.busy;
        w.busy = null;
        if (job && job.id === msg.id) {
            this.pending.delete(job.key);
            const bmp = await createImageBitmap(new ImageData(msg.px, msg.size, msg.size));
            this.cache.set(job.key, { bmp, born: performance.now() });
            while (this.cache.size > DETAIL_KEEP) {
                const [old, v] = this.cache.entries().next().value;
                v.bmp.close?.();
                this.cache.delete(old);
            }
            this.view.render();
        }
        this.dispatch();
    }
}
