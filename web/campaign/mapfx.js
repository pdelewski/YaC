// Animated effects over the campaign map: battles, construction sites,
// working factories, marching armies, the capital, bombed places, and the
// month's news popping up where it happened. Drawn on a transparent canvas
// above the map; positions follow the map's pan and zoom every frame.

class MapFx {
    constructor(view, canvas) {
        this.view = view;
        this.canvas = canvas;
        this.ctx = canvas.getContext('2d');
        this.scene = { battles: [], sites: [], factories: [], nuked: [], capital: null, raids: [], dogfights: [] };
        this.bursts = []; // transient: {x, y, kind, label, color, t0, life}
        this.particles = [];
        this.last = 0;
        new ResizeObserver(() => this.resize()).observe(canvas.parentElement);
        this.resize();
        requestAnimationFrame((t) => this.frame(t));
    }

    resize() {
        const p = this.canvas.parentElement;
        const dpr = window.devicePixelRatio || 1;
        this.canvas.width = p.clientWidth * dpr;
        this.canvas.height = p.clientHeight * dpr;
        this.canvas.style.width = p.clientWidth + 'px';
        this.canvas.style.height = p.clientHeight + 'px';
        this.dpr = dpr;
    }

    setScene(scene) { this.scene = { ...this.scene, ...scene }; }

    // burst shows a transient effect with a label at tile (x, y).
    burst(x, y, kind, label, color, delay = 0) {
        const now = performance.now();
        this.bursts.push({ x, y, kind, label, color: color || '#ffd54a', t0: now + delay, life: kind === 'nuke' ? 6000 : 4200 });
    }

    frame(t) {
        requestAnimationFrame((tt) => this.frame(tt));
        if (t - this.last < 33) return; // ~30 frames a second
        const dt = Math.min(0.1, (t - this.last) / 1000);
        this.last = t;
        const v = this.view;
        const ctx = this.ctx;
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);
        if (!v.ready || !this.canvas.offsetParent) return;
        ctx.setTransform(this.dpr, 0, 0, this.dpr, 0, 0);
        const z = v.zoom;
        const s = this.scene;
        const W = this.canvas.width / this.dpr, H = this.canvas.height / this.dpr;
        const onScreen = (sx, sy, m = 40) => sx > -m && sy > -m && sx < W + m && sy < H + m;
        const sec = t / 1000;

        if (s.capital) this.drawCapital(ctx, s.capital, sec, onScreen, z);
        if (z >= 6) for (const f of s.factories) this.drawFactory(ctx, f, sec, dt, onScreen, z);
        for (const site of s.sites) this.drawSite(ctx, site, sec, onScreen, z);
        for (const n of s.nuked) this.drawNuked(ctx, n, sec, onScreen);
        this.drawMarches(ctx, sec);
        for (const b of s.battles) this.drawBattle(ctx, b, sec, dt, onScreen, z);
        for (const d of s.dogfights || []) this.drawDogfight(ctx, d, sec, onScreen, z);
        for (const r of s.raids || []) this.drawRaid(ctx, r, sec, onScreen);
        this.drawParticles(ctx, dt);
        // Smoke and fire never cover an army counter.
        for (const h of [...(v.armyHits || []), ...(v.fleetHits || [])]) ctx.clearRect(h.x - 3, h.y - 13, h.w + 13, h.h + 16);
        this.drawBursts(ctx, t, onScreen);
    }

    // ---- standing effects ----------------------------------------------

    drawCapital(ctx, c, sec, onScreen, z) {
        const [sx, sy] = this.view.toScreen(c.x, c.y);
        if (!onScreen(sx, sy)) return;
        const r = 9 + 3 * Math.sin(sec * 2);
        ctx.strokeStyle = `rgba(255,213,74,${0.35 + 0.2 * Math.sin(sec * 2)})`;
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.arc(sx, sy, r, 0, Math.PI * 2);
        ctx.stroke();
        if (z >= 10) star(ctx, sx, sy - 14, 5, '#ffd54a');
    }

    drawFactory(ctx, f, sec, dt, onScreen, z) {
        const [cx, cy] = this.view.toScreen(f.x, f.y);
        const sx = cx + 16, sy = cy + 10;
        if (!onScreen(sx, sy)) return;
        const k = Math.min(1.4, z / 14);
        const n = Math.min(3, f.n);
        // A small works: a hall with n chimneys.
        ctx.fillStyle = f.working ? '#4a4038' : '#3a3530';
        ctx.strokeStyle = '#1a140e';
        ctx.lineWidth = 1;
        const w = (10 + 5 * n) * k, h = 7 * k;
        ctx.beginPath();
        ctx.rect(sx - w / 2, sy - h, w, h);
        ctx.fill();
        ctx.stroke();
        for (let i = 0; i < n; i++) {
            const x = sx - w / 2 + (4 + i * 5) * k;
            ctx.fillStyle = '#5a4a3a';
            ctx.fillRect(x, sy - h - 7 * k, 2.6 * k, 7 * k);
            // Smoke from working plants.
            if (f.working && Math.random() < 0.18) {
                this.particles.push({ x: x + 1.3 * k, y: sy - h - 7 * k, vx: 4 + Math.random() * 3, vy: -9 - Math.random() * 5,
                    r: 1.5 * k, grow: 3.5 * k, life: 2.2, age: 0, color: '120,115,110', screen: true, anchor: f });
            }
        }
        if (z >= 18 && f.label) {
            ctx.font = '10px Georgia';
            ctx.fillStyle = 'rgba(255,240,210,0.85)';
            ctx.textAlign = 'center';
            ctx.fillText(f.label, sx, sy + 10);
            ctx.textAlign = 'left';
        }
    }

    drawSite(ctx, site, sec, onScreen, z) {
        const [cx, cy] = this.view.toScreen(site.x, site.y);
        const sx = cx - 18 - site.i * 22, sy = cy + 4;
        if (!onScreen(sx, sy)) return;
        // A crane swinging slowly, with a progress ring.
        ctx.strokeStyle = 'rgba(0,0,0,0.6)';
        ctx.lineWidth = 4;
        ctx.beginPath();
        ctx.arc(sx, sy, 10, 0, Math.PI * 2);
        ctx.stroke();
        ctx.strokeStyle = '#ffd54a';
        ctx.lineWidth = 3;
        ctx.beginPath();
        ctx.arc(sx, sy, 10, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * site.progress);
        ctx.stroke();
        const a = Math.sin(sec * 1.2 + site.i) * 0.35;
        ctx.strokeStyle = '#e0b030';
        ctx.lineWidth = 1.6;
        ctx.beginPath();
        ctx.moveTo(sx - 2, sy + 6);
        ctx.lineTo(sx - 2, sy - 7);
        ctx.lineTo(sx - 2 + 9 * Math.cos(a), sy - 7 + 9 * Math.sin(a) * 0.3);
        ctx.stroke();
        const hx = sx - 2 + 8 * Math.cos(a), hy = sy - 7 + 8 * Math.sin(a) * 0.3;
        ctx.beginPath();
        ctx.moveTo(hx, hy);
        ctx.lineTo(hx, hy + 5 + Math.sin(sec * 2 + site.i) * 1.5);
        ctx.stroke();
        if (z >= 14) {
            ctx.font = '10px Georgia';
            ctx.fillStyle = 'rgba(255,240,210,0.9)';
            ctx.textAlign = 'center';
            ctx.fillText(`${site.label} ${Math.round(site.progress * 100)}%`, sx, sy + 22);
            ctx.textAlign = 'left';
        }
    }

    drawNuked(ctx, n, sec, onScreen) {
        const [sx, sy] = this.view.toScreen(n.x, n.y);
        if (!onScreen(sx, sy, 80)) return;
        const g = ctx.createRadialGradient(sx, sy, 2, sx, sy, 34);
        const a = 0.25 + 0.1 * Math.sin(sec * 1.5);
        g.addColorStop(0, `rgba(255,210,80,${a})`);
        g.addColorStop(1, 'rgba(255,120,40,0)');
        ctx.fillStyle = g;
        ctx.beginPath();
        ctx.arc(sx, sy, 34, 0, Math.PI * 2);
        ctx.fill();
    }

    // Chevrons moving along the army arrows.
    drawMarches(ctx, sec) {
        for (const a of this.view.arrows || []) {
            const [x1, y1] = this.view.toScreen(a.x1, a.y1);
            const [x2, y2] = this.view.toScreen(a.x2, a.y2);
            const len = Math.hypot(x2 - x1, y2 - y1);
            if (len < 12) continue;
            const ang = Math.atan2(y2 - y1, x2 - x1);
            ctx.fillStyle = a.color || 'rgba(255,255,255,0.9)';
            for (let d = (sec * 40) % 22; d < len - 10; d += 22) {
                const x = x1 + Math.cos(ang) * d, y = y1 + Math.sin(ang) * d;
                ctx.save();
                ctx.translate(x, y);
                ctx.rotate(ang);
                ctx.beginPath();
                ctx.moveTo(4, 0);
                ctx.lineTo(-3, -4);
                ctx.lineTo(-1, 0);
                ctx.lineTo(-3, 4);
                ctx.closePath();
                ctx.fill();
                ctx.restore();
            }
        }
    }

    // A bombing raid: bombers fly from their base to the target, where
    // bombs flash; Polish bombers are white-and-red, the enemy's dark.
    drawRaid(ctx, r, sec, onScreen) {
        const [x1, y1] = this.view.toScreen(r.x1, r.y1);
        const [x2, y2] = this.view.toScreen(r.x2, r.y2);
        if (!onScreen(x2, y2, 80) && !onScreen(x1, y1, 80)) return;
        const ang = Math.atan2(y2 - y1, x2 - x1);
        const color = r.polish ? '#f4f4f4' : '#2a1a1a';
        ctx.save();
        ctx.setLineDash([2, 6]);
        ctx.strokeStyle = r.polish ? 'rgba(255,255,255,0.25)' : 'rgba(40,10,10,0.3)';
        ctx.lineWidth = 1;
        ctx.beginPath(); ctx.moveTo(x1, y1); ctx.lineTo(x2, y2); ctx.stroke();
        ctx.restore();
        const period = 5;
        for (let k = 0; k < 3; k++) {
            const f = ((sec + k * 0.35 + (r.phase || 0)) % period) / period;
            if (f > 0.85) continue;
            const t = f / 0.85;
            const px = x1 + (x2 - x1) * t + Math.cos(ang + Math.PI / 2) * (k - 1) * 9;
            const py = y1 + (y2 - y1) * t + Math.sin(ang + Math.PI / 2) * (k - 1) * 9;
            planeTop(ctx, px, py, ang, 0.8, color, r.polish ? '#c8102e' : '#000');
        }
        // Bombs falling on the target.
        const f = ((sec + (r.phase || 0)) % period) / period;
        if (f > 0.72 && onScreen(x2, y2)) {
            const a = (f - 0.72) / 0.28;
            for (let k = 0; k < 4; k++) {
                const ox = Math.sin(k * 2.3 + r.phase) * 10, oy = Math.cos(k * 1.7 + r.phase) * 7;
                const rr = 3 + a * 10;
                const g = ctx.createRadialGradient(x2 + ox, y2 + oy, 0, x2 + ox, y2 + oy, rr);
                g.addColorStop(0, `rgba(255,240,180,${0.9 * (1 - a)})`);
                g.addColorStop(0.5, `rgba(255,120,30,${0.7 * (1 - a)})`);
                g.addColorStop(1, 'rgba(80,30,10,0)');
                ctx.fillStyle = g;
                ctx.beginPath(); ctx.arc(x2 + ox, y2 + oy, rr, 0, Math.PI * 2); ctx.fill();
            }
        }
    }

    // A dogfight over a front: fighters circling, tracer bursts.
    drawDogfight(ctx, d, sec, onScreen, z) {
        const [sx, sy] = this.view.toScreen(d.x, d.y);
        if (!onScreen(sx, sy, 60)) return;
        const cx = sx + 14, cy = sy - 34;
        const R = 16 * Math.min(1.3, Math.max(0.7, z / 14));
        for (let k = 0; k < 2; k++) {
            const a = sec * 1.6 + k * Math.PI;
            const px = cx + Math.cos(a) * R, py = cy + Math.sin(a) * R * 0.55;
            planeTop(ctx, px, py, a + Math.PI / 2, 0.55, k === 0 ? '#f4f4f4' : '#3a2a2a', k === 0 ? '#c8102e' : '#000');
            if (Math.sin(sec * 9 + k * 2) > 0.6) {
                const b = a + Math.PI / 2;
                ctx.strokeStyle = 'rgba(255,230,120,0.85)';
                ctx.lineWidth = 1;
                ctx.beginPath();
                ctx.moveTo(px + Math.cos(b) * 5, py + Math.sin(b) * 5);
                ctx.lineTo(px + Math.cos(b) * 13, py + Math.sin(b) * 13);
                ctx.stroke();
            }
        }
    }

    drawBattle(ctx, b, sec, dt, onScreen, z) {
        const [sx, sy] = this.view.toScreen(b.x, b.y);
        if (!onScreen(sx, sy, 60)) return;
        const k = Math.min(1.5, Math.max(0.7, z / 14));
        // Fire glow.
        const g = ctx.createRadialGradient(sx, sy, 1, sx, sy, 22 * k);
        g.addColorStop(0, `rgba(255,140,40,${0.35 + 0.15 * Math.sin(sec * 7 + b.x)})`);
        g.addColorStop(1, 'rgba(255,60,20,0)');
        ctx.fillStyle = g;
        ctx.beginPath();
        ctx.arc(sx, sy, 22 * k, 0, Math.PI * 2);
        ctx.fill();
        // Smoke and shell bursts.
        if (Math.random() < 0.35 * b.intensity) {
            this.particles.push({ x: sx + (Math.random() - 0.5) * 24 * k, y: sy + (Math.random() - 0.5) * 14 * k, vx: 3, vy: -6 - Math.random() * 4,
                r: 3 * k, grow: 7 * k, life: 2.5, age: 0, color: '70,65,60', screen: true, anchor: b });
        }
        if (Math.random() < 0.12 * b.intensity) {
            this.particles.push({ x: sx + (Math.random() - 0.5) * 28 * k, y: sy + (Math.random() - 0.5) * 18 * k, vx: 0, vy: 0,
                r: 2 * k, grow: 22 * k, life: 0.35, age: 0, color: '255,200,90', flash: true, screen: true, anchor: b });
        }
        // Crossed swords.
        ctx.font = `${Math.round(15 * k)}px serif`;
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillStyle = '#fff';
        ctx.strokeStyle = 'rgba(0,0,0,0.8)';
        ctx.lineWidth = 3;
        ctx.strokeText('⚔', sx, sy - 2);
        ctx.fillText('⚔', sx, sy - 2);
        ctx.textAlign = 'left';
        ctx.textBaseline = 'alphabetic';
    }

    // Particles live in screen space relative to the anchor they came from,
    // so they move with the map.
    drawParticles(ctx, dt) {
        const keep = [];
        for (const p of this.particles) {
            p.age += dt;
            if (p.age > p.life) continue;
            if (!p.ax && p.anchor) {
                const [ax, ay] = this.view.toScreen(p.anchor.x, p.anchor.y);
                p.ox = p.x - ax;
                p.oy = p.y - ay;
                p.ax = true;
            }
            p.ox += p.vx * dt;
            p.oy += p.vy * dt;
            const [ax, ay] = this.view.toScreen(p.anchor.x, p.anchor.y);
            const f = p.age / p.life;
            const r = p.r + p.grow * f;
            ctx.fillStyle = `rgba(${p.color},${(p.flash ? 0.9 : 0.45) * (1 - f)})`;
            ctx.beginPath();
            ctx.arc(ax + p.ox, ay + p.oy, r, 0, Math.PI * 2);
            ctx.fill();
            keep.push(p);
        }
        this.particles = keep.length > 600 ? keep.slice(-600) : keep;
    }

    // ---- the month's news ------------------------------------------------

    drawBursts(ctx, now, onScreen) {
        const keep = [];
        for (const b of this.bursts) {
            const age = now - b.t0;
            if (age > b.life) continue;
            keep.push(b);
            if (age < 0) continue;
            const [sx, sy] = this.view.toScreen(b.x, b.y);
            if (!onScreen(sx, sy, 120)) continue;
            const f = age / b.life;
            const fade = f < 0.75 ? 1 : 1 - (f - 0.75) / 0.25;
            if (b.kind === 'nuke') {
                const r = 10 + 90 * Math.min(1, age / 1800);
                const g = ctx.createRadialGradient(sx, sy, 0, sx, sy, r);
                g.addColorStop(0, `rgba(255,255,220,${0.95 * fade})`);
                g.addColorStop(0.4, `rgba(255,190,60,${0.7 * fade})`);
                g.addColorStop(1, 'rgba(255,80,20,0)');
                ctx.fillStyle = g;
                ctx.beginPath();
                ctx.arc(sx, sy, r, 0, Math.PI * 2);
                ctx.fill();
                ctx.strokeStyle = `rgba(255,230,180,${0.6 * fade})`;
                ctx.lineWidth = 2;
                ctx.beginPath();
                ctx.arc(sx, sy, r * 1.4, 0, Math.PI * 2);
                ctx.stroke();
            } else {
                // Rings spreading from the place.
                for (let i = 0; i < 2; i++) {
                    const ff = ((age / 1400) + i * 0.5) % 1;
                    ctx.strokeStyle = hexA(b.color, (1 - ff) * 0.8 * fade);
                    ctx.lineWidth = 2.5;
                    ctx.beginPath();
                    ctx.arc(sx, sy, 6 + 30 * ff, 0, Math.PI * 2);
                    ctx.stroke();
                }
            }
            if (b.label) {
                const y = sy - 22 - 18 * Math.min(1, age / 900);
                ctx.font = 'bold 13px Georgia';
                const w = ctx.measureText(b.label).width + 14;
                ctx.globalAlpha = fade;
                ctx.fillStyle = 'rgba(27,23,18,0.88)';
                ctx.strokeStyle = b.color;
                ctx.lineWidth = 1.5;
                roundRect(ctx, sx - w / 2, y - 12, w, 20, 5);
                ctx.fill();
                ctx.stroke();
                ctx.fillStyle = '#f5ead0';
                ctx.textAlign = 'center';
                ctx.fillText(b.label, sx, y + 3);
                ctx.textAlign = 'left';
                ctx.globalAlpha = 1;
            }
        }
        this.bursts = keep;
    }
}

function star(ctx, x, y, r, color) {
    ctx.fillStyle = color;
    ctx.strokeStyle = '#3a2a08';
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (let i = 0; i < 10; i++) {
        const a = -Math.PI / 2 + (i * Math.PI) / 5;
        const rr = i % 2 ? r * 0.45 : r;
        ctx.lineTo(x + rr * Math.cos(a), y + rr * Math.sin(a));
    }
    ctx.closePath();
    ctx.fill();
    ctx.stroke();
}

function roundRect(ctx, x, y, w, h, r) {
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.arcTo(x + w, y, x + w, y + h, r);
    ctx.arcTo(x + w, y + h, x, y + h, r);
    ctx.arcTo(x, y + h, x, y, r);
    ctx.arcTo(x, y, x + w, y, r);
    ctx.closePath();
}

function hexA(hex, a) {
    const h = hex.replace('#', '');
    const n = parseInt(h.length === 3 ? h.split('').map((c) => c + c).join('') : h, 16);
    return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${Math.max(0, a)})`;
}

// planeTop: an aeroplane seen from above, nose along ang.
function planeTop(ctx, x, y, ang, s, color, mark) {
    ctx.save();
    ctx.translate(x, y);
    ctx.rotate(ang + Math.PI / 2);
    ctx.scale(s, s);
    ctx.fillStyle = color;
    ctx.strokeStyle = 'rgba(0,0,0,0.5)';
    ctx.lineWidth = 0.8;
    ctx.beginPath(); ctx.ellipse(0, 0, 2.4, 9, 0, 0, Math.PI * 2); ctx.fill(); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(-11, -1); ctx.lineTo(11, -1); ctx.lineTo(11, 2); ctx.lineTo(-11, 2); ctx.closePath(); ctx.fill(); ctx.stroke();
    ctx.beginPath(); ctx.moveTo(-4.5, 7); ctx.lineTo(4.5, 7); ctx.lineTo(4.5, 9); ctx.lineTo(-4.5, 9); ctx.closePath(); ctx.fill();
    if (mark) { ctx.fillStyle = mark; ctx.fillRect(-9, -0.5, 3, 2); ctx.fillRect(6, -0.5, 3, 2); }
    ctx.restore();
}
