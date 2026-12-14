// mapdetail-worker.js: paints pieces of the world map in high resolution,
// off the main thread, for the map seen up close (mapdetail.js asks for
// them). It is the same painting as buildPainted in map.js (the colours,
// the noise-warped terrain edges, the relief, the sea) evaluated at any
// number of pixels a tile, with smooth coastlines and finer detail that
// only shows once there are pixels for it: forest canopy, fields, dunes,
// ridges, waves.

// Value noise on a 256×256 lattice: the same table and seed as map.js, so
// the detail matches the map it is drawn over.
const NOISE = (() => {
    const g = new Float32Array(256 * 256);
    let s = 1234567;
    for (let i = 0; i < g.length; i++) { s = (s * 1103515245 + 12345) >>> 0; g[i] = (s >>> 8) / 16777216; }
    return g;
})();
function noise2(x, y) {
    const xi = Math.floor(x), yi = Math.floor(y);
    let fx = x - xi, fy = y - yi;
    fx = fx * fx * (3 - 2 * fx); fy = fy * fy * (3 - 2 * fy);
    const x0 = xi & 255, y0 = yi & 255, x1 = (x0 + 1) & 255, y1 = (y0 + 1) & 255;
    const a = NOISE[y0 * 256 + x0], b = NOISE[y0 * 256 + x1], c = NOISE[y1 * 256 + x0], d = NOISE[y1 * 256 + x1];
    return a + (b - a) * fx + (c - a) * fy + (a - b - c + d) * fx * fy;
}
function fbm(x, y) { return 0.5 * noise2(x, y) + 0.3 * noise2(x * 2.03 + 17, y * 2.03 + 9) + 0.2 * noise2(x * 4.1 + 31, y * 4.1 + 5); }
function hash2(x, y) {
    let h = (Math.imul(x, 374761393) + Math.imul(y, 668265263)) | 0;
    h = Math.imul(h ^ (h >>> 13), 1274126177);
    return ((h ^ (h >>> 16)) >>> 0) / 4294967296;
}
const clamp01 = (t) => (t < 0 ? 0 : t > 1 ? 1 : t);
const smooth = (a, b, t) => { const x = clamp01((t - a) / (b - a)); return x * x * (3 - 2 * x); };

let G = null; // the coarse grid, sent once

// bil: bilinear sample of a W×H array at tile-centred coordinates.
function bil(a, u, v) {
    const W = G.W, H = G.H;
    const x = Math.max(0, Math.min(W - 1.001, u)), y = Math.max(0, Math.min(H - 1.001, v));
    const xi = x | 0, yi = y | 0, fx = x - xi, fy = y - yi, k = yi * W + xi;
    return a[k] * (1 - fx) * (1 - fy) + a[k + 1] * fx * (1 - fy) + a[k + W] * (1 - fx) * fy + a[k + W + 1] * fx * fy;
}

// bic: bicubic (Catmull-Rom) sample, for the heights: bilinear ones crease
// along the tiles, and sharp relief shading shows every crease.
function bic(a, u, v) {
    const W = G.W, H = G.H;
    const x = Math.max(1, Math.min(W - 3, u)), y = Math.max(1, Math.min(H - 3, v));
    const xi = Math.floor(x), yi = Math.floor(y), fx = x - xi, fy = y - yi;
    const wts = (t) => [((-t + 2) * t - 1) * t / 2, ((3 * t - 5) * t * t + 2) / 2, ((-3 * t + 4) * t + 1) * t / 2, (t - 1) * t * t / 2];
    const wx = wts(fx), wy = wts(fy);
    let s = 0;
    for (let j = 0; j < 4; j++) {
        const row = (yi - 1 + j) * W + xi - 1;
        s += wy[j] * (wx[0] * a[row] + wx[1] * a[row + 1] + wx[2] * a[row + 2] + wx[3] * a[row + 3]);
    }
    return s;
}

// A ridge from noise, its crest rounded (a sharp crest shades as a seam).
const ridgeOf = (n) => { const d = 2 * n - 1; return 1 - Math.sqrt(d * d + 0.006); };

// Detail that needs pixels: its weight is 0 until one cycle spans ~2 pixels.
const detailWeight = (cyclesPerTile, ppt) => clamp01((ppt / cyclesPerTile - 2) / 2);

function paint(job) {
    const { mode, tx, ty, n, ppt, slice } = job;
    const { W, H, F, cr, cg, cb, hgt, depth, T, landT, isForest, isMarsh, isField, isDesert, grass, C } = G;
    const S = n * ppt, S2 = S + 2;
    const atlas = mode === 'atlas';
    // The fine rasters around the piece (land, distance to land, smoothed
    // distance for the atlas water lines), sampled bilinearly.
    const { x0: fx0, y0: fy0, w: fw, h: fh, land, near, coast } = slice;
    const L = new Float32Array(fw * fh); // land, softened 3×3: its 0.5 contour is the coast
    for (let y = 0; y < fh; y++) for (let x = 0; x < fw; x++) {
        let s = 0;
        for (let j = -1; j <= 1; j++) for (let i = -1; i <= 1; i++) {
            const xx = Math.max(0, Math.min(fw - 1, x + i)), yy = Math.max(0, Math.min(fh - 1, y + j));
            s += land[yy * fw + xx];
        }
        L[y * fw + x] = s / 9;
    }
    const fine = (a, mx, my) => {
        const x = Math.max(0, Math.min(fw - 1.001, mx * F - 0.5 - fx0)), y = Math.max(0, Math.min(fh - 1.001, my * F - 0.5 - fy0));
        const xi = x | 0, yi = y | 0, ax = x - xi, ay = y - yi, k = yi * fw + xi;
        return a[k] * (1 - ax) * (1 - ay) + a[k + 1] * ax * (1 - ay) + a[k + fw] * (1 - ax) * ay + a[k + fw + 1] * ax * ay;
    };
    // Pass 1: warped coordinates and heights on a grid one pixel wider all round (for the relief).
    const WU = new Float32Array(S2 * S2), WV = new Float32Array(S2 * S2), HT = new Float32Array(S2 * S2);
    const ridgeW = detailWeight(6, ppt), rockW = detailWeight(16, ppt);
    for (let j = 0; j < S2; j++) {
        for (let i = 0; i < S2; i++) {
            const mx = tx + (i - 0.5) / ppt, my = ty + (j - 0.5) / ppt;
            const u = mx - 0.5, v = my - 0.5;
            const du = (noise2(u * 0.35, v * 0.35) - 0.5) * 1.6 + (noise2(u * 1.3 + 50, v * 1.3) - 0.5) * 0.5;
            const dv = (noise2(u * 0.35 + 91, v * 0.35 + 37) - 0.5) * 1.6 + (noise2(u * 1.3, v * 1.3 + 70) - 0.5) * 0.5;
            const k = j * S2 + i;
            WU[k] = u + du; WV[k] = v + dv;
            const e = Math.max(0, bic(hgt, u + du, v + dv));
            if (e <= 0.02) { HT[k] = 0.008 * noise2(u * 3, v * 3); continue; }
            // Mountain ranges: ridged noise in octaves, each finer one strongest
            // where the coarser has a crest (ridges branch off ridges), its
            // finest octaves only once there are pixels for them; turned by a
            // warp so the ranges run in lines, not mazes.
            const qu = u + 0.6 * noise2(u * 0.9 + 3, v * 0.9 + 17), qv = v + 0.6 * noise2(u * 0.9 + 29, v * 0.9 + 5);
            let R = 0, wgt = 1, amp = 0.5, f = 1.3, tot = 0;
            for (let o = 0; o < 5; o++) {
                const need = o < 2 ? 1 : o === 2 ? ridgeW : rockW;
                if (need <= 0) break;
                let r = ridgeOf(noise2(qu * f + o * 37, qv * f * 1.15 + o * 11));
                r *= r;
                R += r * wgt * amp * need; tot += amp * need;
                wgt = Math.min(1, r * 1.6);
                amp *= 0.5; f *= 2.1;
            }
            R /= tot;
            // Ridges only where there are hills: sharp, they would ripple the lowlands.
            let h = Math.pow(e, 1.6) * (0.55 + 0.6 * R * smooth(0.06, 0.3, e)) + 0.008 * noise2(u * 3, v * 3);
            HT[k] = h;
        }
    }
    const out = new Uint8ClampedArray(S * S * 4);
    const canopyW = detailWeight(9, ppt), fieldW = detailWeight(9, ppt), duneW = detailWeight(2.4, ppt), waveW = detailWeight(10, ppt);
    const covW = 0.5 * (F / ppt) / 3 * 1.6 + 0.02; // half-width of the coast's soft edge, in land units
    for (let j = 0; j < S; j++) {
        for (let i = 0; i < S; i++) {
            const k2 = (j + 1) * S2 + (i + 1);
            const mx = tx + (i + 0.5) / ppt, my = ty + (j + 0.5) / ppt;
            const u = WU[k2], v = WV[k2];
            const xf = mx * F, yf = my * F; // fine-raster pixels
            const landA = smooth(0.5 - covW, 0.5 + covW, fine(L, mx, my));
            let lr = 0, lg = 0, lb = 0, sr = 0, sg = 0, sb = 0;
            if (landA > 0) {
                const tk = Math.max(0, Math.min(H - 1, Math.round(v))) * W + Math.max(0, Math.min(W - 1, Math.round(u)));
                const tt = landT[tk] >= 0 ? landT[tk] : grass;
                const hl = HT[k2 - 1], hr = HT[k2 + 1], hu = HT[k2 - S2], hd = HT[k2 + S2];
                // Light from the north-west, its extremes eased (not cut off flat).
                const gr = 0.55 * ((hl - hr) + (hu - hd)) * ppt / 2; // height a tile, along the light
                const shade = 1 + (gr > 0 ? 0.35 * Math.tanh(gr / 0.35) : 0.4 * Math.tanh(gr / 0.4));
                let r = bil(cr, u, v), g = bil(cg, u, v), b = bil(cb, u, v);
                if (atlas) {
                    const as = 1 + (shade - 1) * 0.45;
                    const grain = 0.975 + 0.05 * fbm(mx * 2.2, my * 2.2) + canopyW * 0.02 * (noise2(xf * 2.5, yf * 2.5) - 0.5);
                    const f = as * grain, Tm = 0.22;
                    lr = (C.PAPER[0] + (r - C.PAPER[0]) * Tm) * f;
                    lg = (C.PAPER[1] + (g - C.PAPER[1]) * Tm) * f;
                    lb = (C.PAPER[2] + (b - C.PAPER[2]) * Tm) * f;
                } else {
                    let lum = 0.9 + 0.2 * fbm(mx * 0.6, my * 0.6);
                    if (isForest[tt]) {
                        lum *= 0.86 + 0.2 * noise2(xf * 0.55, yf * 0.55);
                        // Tree crowns: bright tops, dark gaps.
                        if (canopyW > 0) lum *= 1 + canopyW * 0.22 * (noise2(xf * 2.3 + 13, yf * 2.3 + 7) - 0.5) + canopyW * 0.1 * (noise2(xf * 5 + 3, yf * 5 + 1) - 0.5);
                    }
                    if (isMarsh[tt]) lum *= 0.9 + 0.15 * noise2(xf * 0.3 + 5, yf * 0.3);
                    if (isField[tt] && fieldW > 0) {
                        // A patchwork of fields, slightly turned and wobbling.
                        const pu = mx * 0.88 + my * 0.47 + 0.3 * noise2(mx * 0.8, my * 0.8);
                        const pv = -mx * 0.47 + my * 0.88 + 0.3 * noise2(mx * 0.8 + 40, my * 0.8);
                        // Soft-edged strips of lighter and darker land where it is farmed.
                        const farmed = fieldW * smooth(0.35, 0.6, noise2(mx * 0.5 + 21, my * 0.5 + 8));
                        lum *= 1 + farmed * 0.11 * (noise2(pu / 0.16, pv / 0.07) - 0.5);
                    }
                    if (isDesert[tt] && duneW > 0) lum *= 1 + duneW * 0.07 * Math.sin(6.283 * (mx * 2.2 + my * 0.8 + 1.5 * noise2(mx * 0.7, my * 0.7)));
                    r *= lum * shade; g *= lum * shade; b *= lum * shade;
                    const snow = clamp01((HT[k2] - 0.55) * 4 + (noise2(xf * 0.7 + 4, yf * 0.7) - 0.5) * 0.5);
                    if (snow > 0) { r += (245 * shade - r) * snow; g += (247 * shade - g) * snow; b += (250 * shade - b) * snow; }
                    lr = r; lg = g; lb = b;
                }
            }
            if (landA < 1) {
                const tk = Math.max(0, Math.min(H - 1, Math.round(v))) * W + Math.max(0, Math.min(W - 1, Math.round(u)));
                const dp = Math.min(1, bil(depth, u, v) / 3 / 9);
                const t = dp * dp * (3 - 2 * dp);
                if (atlas) {
                    const n2 = 0.985 + 0.03 * fbm(xf * 0.03, yf * 0.03);
                    let ar = (C.ATLAS_SHALLOW[0] + (C.ATLAS_DEEP[0] - C.ATLAS_SHALLOW[0]) * t) * n2;
                    let ag = (C.ATLAS_SHALLOW[1] + (C.ATLAS_DEEP[1] - C.ATLAS_SHALLOW[1]) * t) * n2;
                    let ab = (C.ATLAS_SHALLOW[2] + (C.ATLAS_DEEP[2] - C.ATLAS_SHALLOW[2]) * t) * n2;
                    const cd = fine(coast, mx, my) / 8 / 3;
                    let line = 0;
                    for (const [c, w] of [[2.4, 0.7], [4.4, 0.5], [6.9, 0.32]]) line = Math.max(line, w * Math.max(0, 1 - Math.abs(cd - c) / 0.45));
                    sr = ar + (C.ATLAS_LINE[0] - ar) * line; sg = ag + (C.ATLAS_LINE[1] - ag) * line; sb = ab + (C.ATLAS_LINE[2] - ab) * line;
                } else {
                    const c0 = T[tk] === 1 ? C.LAKE : C.SEA_SHALLOW;
                    let r = c0[0] + (C.SEA_DEEP[0] - c0[0]) * t, g = c0[1] + (C.SEA_DEEP[1] - c0[1]) * t, b = c0[2] + (C.SEA_DEEP[2] - c0[2]) * t;
                    let nn = 0.94 + 0.12 * fbm(xf * 0.05, yf * 0.05);
                    if (waveW > 0) nn *= 1 + waveW * 0.05 * (noise2(xf * 1.1 + 0.6 * yf * 0.4, yf * 2.6) - 0.5);
                    r *= nn; g *= nn; b *= nn;
                    const sd = fine(near, mx, my) / 3;
                    if (sd < 7) { const f = (1 - sd / 7) * 0.3; r += (150 - r) * f; g += (215 - g) * f; b += (215 - b) * f; }
                    sr = r; sg = g; sb = b;
                }
            }
            const o = (j * S + i) * 4;
            out[o] = lr * landA + sr * (1 - landA);
            out[o + 1] = lg * landA + sg * (1 - landA);
            out[o + 2] = lb * landA + sb * (1 - landA);
            out[o + 3] = 255;
        }
    }
    return out;
}

self.onmessage = (e) => {
    const m = e.data;
    if (m.init) {
        G = m.init;
        const flag = (names) => Uint8Array.from(G.terrains, (t) => (names.includes(t) ? 1 : 0));
        G.isForest = flag(['Forest', 'Jungle']);
        G.isMarsh = flag(['Marsh']);
        G.isField = flag(['Grassland', 'Plains']);
        G.isDesert = flag(['Desert']);
        return;
    }
    const px = paint(m);
    self.postMessage({ id: m.id, px, size: m.n * m.ppt }, [px.buffer]);
};
