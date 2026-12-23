#!/usr/bin/env node
// Lens: a touch-first pane for Rex. A prototype: one file, no dependencies, no automated tests yet.
//   lens.mjs                                  run the pane
//   lens.mjs show FILE [--title T]            draw a file or picture in it
//   lens.mjs ask "Question" OPTION...         options are text or pictures; a click types the answer
//                                             into the pane that asked, and sends it only on "Send it"
// Touch first: every action has a button; keys are a shortcut.
import { execFile, spawn } from 'node:child_process'
import fs from 'node:fs'
import net from 'node:net'
import os from 'node:os'
import path from 'node:path'

const HOME = os.homedir()
const HERE = import.meta.dirname
const SOCK = process.env.LENS_SOCK || path.join(HERE, '.lens.sock')
const NOTES = process.env.LENS_NOTES || null // optional: a folder of markdown notes to look names up in
const INDEX = process.env.LENS_QMD_INDEX || null // optional: a qmd index of those notes, for full text search
const CODE = process.env.LENS_CODE || path.join(HOME, 'dev') // where your repositories live
const PICS = process.env.LENS_PICTURES || path.join(HERE, 'pictures') // optional: a folder of pictures to keep on Home
const IMG = /\.(png|jpe?g|gif|webp|svg|heic|tiff?)$/i
const run = (cmd, args, o = {}) => new Promise(r => {
  const p = execFile(cmd, args, { maxBuffer: 32e6, timeout: 15000, ...o }, (e, out) => r(e ? null : out))
  if (o.input != null) { p.stdin.on('error', () => {}); p.stdin.end(o.input) }
})

// ---------- client ----------
const [verb, ...rest] = process.argv.slice(2)
if (verb) {
  const ti = rest.indexOf('--title')
  const title = ti >= 0 ? rest.splice(ti, 2)[1] : null
  const abs = f => fs.existsSync(f) ? path.resolve(f) : null
  let msg
  if (verb === 'show' && abs(rest[0] ?? '')) msg = { show: abs(rest[0]), title }
  else if (verb === 'ask' && rest.length > 2) msg = { ask: rest[0], options: rest.slice(1).map(o => ({ text: o, file: IMG.test(o) ? abs(o) : null })) }
  else if (verb === 'reload') msg = { reload: true }
  else { console.error('usage: lens show FILE [--title T] | lens ask "Question" OPTION OPTION...'); process.exit(2) }
  msg.from = { block: process.env.REX_BLOCK, session: await sessionId() }
  const c = net.connect(SOCK, () => c.end(JSON.stringify(msg) + '\n'))
  c.on('error', () => { console.error('the Lens pane is not running'); process.exit(1) })
  c.on('close', () => process.exit(0))
} else await pane()

async function sessionId() { try { return JSON.parse(await run('rex', ['whoami', '--json'])).session_id } catch { return null } }

// ---------- pane ----------
async function pane() {
  const SESSION = process.env.LENS_WATCH || await sessionId(), ME = process.env.REX_BLOCK
  const out = s => process.stdout.write(s)
  const C = { dim: '\x1b[2m', b: '\x1b[1m', r: '\x1b[0m', cy: '\x1b[36m', ye: '\x1b[33m', gr: '\x1b[32m', re: '\x1b[31m', inv: '\x1b[7m' }
  // Text from outside (issues, files, clipboard) must never carry escape codes into this terminal.
  const clean = s => String(s ?? '').replace(/\r\n/g, '\n').replace(/\t/g, '    ').replace(/[\x00-\x09\x0b-\x1f\x7f-\x9f\u202a-\u202e\u2066-\u2069]/g, '')
  const plain = s => s.replace(/\x1b\[[0-9;]*m/g, '')
  const cw = c => /\p{Extended_Pictographic}/u.test(c) && c > '\u2fff' || /[\u1100-\u115f\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\uff00-\uff60]/.test(c) ? 2 : /\p{M}/u.test(c) ? 0 : 1
  const width = s => { let n = 0; for (const c of plain(s)) n += cw(c); return n }
  const cut = (s, w) => { let n = 0, o = ''; for (const t of s.match(/\x1b\[[0-9;]*m|[\s\S]/gu) ?? []) { if (t[0] === '\x1b') { o += t; continue } n += cw(t); if (n > w) return o + C.r; o += t } return o + C.r }
  let W, H, cell = { w: 9, h: 18 }
  const measure = async () => {
    W = process.stdout.columns || 80; H = process.stdout.rows || 24
    try { const z = JSON.parse(await run('rex', ['block', 'call', '-s', await sessionId(), '-b', ME, 'size', '{}'])); if (z.cell_width_px) cell = { w: z.cell_width_px, h: z.cell_height_px } } catch {}
  }

  const hist = []; let home = true, homeTop = 0, homeMore = [false, false], shiftAt = 0, chips = [], repos = [], gallery = [], at = -1, scroll = 0, pinned = false, SS = [], PR = new Map(), WT = new Map(), busy = '', note = '', signal = 'nothing yet', hits = []
  const view = () => home ? null : hist[at]
  const go = v => { if (!v) return; if (home) v = { ...v, entry: true }; hist.splice(at + 1); hist.push(v); if (hist.length > 60) hist.shift(); at = hist.length - 1; scroll = v.start ?? 0; note = ''; home = false; draw() }

  // ----- drawing -----
  const wrap = (s, w) => {
    const o = []; let l = '', n = 0
    for (let word of s.split(/(?<=\s)/)) {
      let ww = width(word)
      if (n + width(word.trimEnd()) > w && n) { o.push(l); l = ''; n = 0 }
      while (ww > w) { let k = 0, part = ''; for (const c of word) { if (k + cw(c) > w) break; part += c; k += cw(c) } o.push(part); word = word.slice(part.length); ww = width(word) }
      l += word; n += ww
    }
    o.push(l); return o
  }
  const ink = l => l.replace(/`([^`]+)`/g, `${C.ye}$1${C.r}`).replace(/\*\*([^*]+)\*\*/g, `${C.b}$1${C.r}`)
    .replace(/\[\[[^\]]+\]\]/g, m => C.cy + m + C.r).replace(/(^|[\s(])(#\d+)\b/g, `$1${C.cy}$2${C.r}`)
  const md = (t, w) => {
    const o = []; let code = false
    for (const raw of clean(t).replace(/^---\n[\s\S]*?\n---\n/, '').replace(/<!--[\s\S]*?-->/g, '').split('\n')) {
      if (/^\s*```/.test(raw)) { code = !code; continue }
      if (code) { o.push(C.gr + '  ' + raw + C.r); continue }
      const h = raw.match(/^#+\s+(.*)/); if (h) { o.push('', ...wrap(h[1], w).map(x => C.b + C.cy + x + C.r)); continue }
      const ind = raw.match(/^\s*(?:[-*]|\d+\.|>)?\s*/)[0].length
      let on = '' // a style left open at the end of a line carries on to the next
      wrap(ink(raw), w - ind).forEach((x, i) => { o.push((i ? ' '.repeat(ind) : '') + on + x); for (const m of x.matchAll(/\x1b\[[0-9;]*m/g)) on = m[0] === C.r ? '' : m[0] })
    }
    return o
  }
  const bat = async (file, text) => ((await run('bat', ['--color=always', '--style=numbers', '--wrap=never', '--paging=never', '--file-name', path.basename(file), '-'], { input: clean(text) })) ?? clean(text)).split('\n')
  const png = async (f, max = 1600) => { // any picture to a PNG no wider than 1600 px, so it stays light over a remote connection
    const dst = path.join(os.tmpdir(), `lens-${process.pid}-${max}-${Buffer.from(f).toString('base64url').slice(-40)}-${Math.trunc(fs.statSync(f).mtimeMs)}.png`)
    if (!fs.existsSync(dst)) /\.svg$/i.test(f) ? await run('rsvg-convert', ['-w', String(max), '-o', dst, f]) : await run('magick', [f + '[0]', '-resize', `${max}x${max}>`, dst])
    if (!fs.existsSync(dst)) return null
    temp.add(dst); const d = fs.readFileSync(dst); return { data: d.toString('base64'), w: d.readUInt32BE(16), h: d.readUInt32BE(20) }
  }
  const temp = new Set()
  // The screen is composed here first and only rows that differ from the last frame are sent, so nothing blinks.
  let grid2 = [], shown = [], pics2 = [], drawn = '', asked = false
  const blank = () => { grid2 = Array.from({ length: H }, () => Array(W).fill(' ')); pics2 = [] }
  const paint = str => {
    let y = 0, x = 0, st = ''
    for (const t of str.match(/\x1b\[[0-9;?]*[A-Za-z]|[\s\S]/gu) ?? []) {
      if (t[0] === '\x1b' && t.length > 1) {
        const k = t.at(-1), a = t.slice(2, -1)
        if (k === 'm') st = a === '' || a === '0' ? '' : st + t
        else if (k === 'H') { const [r, c] = a.split(';'); y = (+r || 1) - 1; x = (+c || 1) - 1 }
        else if (k === 'K' && grid2[y]) grid2[y].fill(' ')
        continue
      }
      const n = cw(t), row = grid2[y]; if (!row) continue
      if (!n) { if (x > 0 && row[x - 1]) row[x - 1] += t; continue }
      if (x >= 0 && x + n <= W) { row[x] = st ? st + t + '\0' : t; if (n === 2) row[x + 1] = '' } x += n
    }
    if (!asked) { asked = true; setImmediate(flush) }
  }
  const flush = () => {
    asked = false; let s = '', style = ''
    const now = grid2.map(r => { let o = ''; style = ''; for (const c of r) { const has = c.at(-1) === '\0', st = has ? c.match(/^(?:\x1b\[[0-9;]*m)+/)[0] : '', ch = has ? c.slice(st.length, -1) : c; if (st !== style) { o += C.r + st; style = st } o += ch } return o + C.r })
    now.forEach((r, i) => { if (r !== shown[i]) s += `\x1b[${i + 1};1H${r}` }); shown = now
    const key = JSON.stringify(pics2.map(([p, ...a]) => [p.data.length, p.data.slice(-60), ...a]))
    if (s || key !== drawn) { out('\x1b[?2026h'); if (key !== drawn && drawn !== '[]') out('\x1b_Ga=d,d=A,q=2\x1b\\'); out(s); if (key !== drawn) for (const q of pics2) picture(...q); out('\x1b[?2026l'); drawn = key }
  }
  const picture = (p, row, col, maxC, maxR) => {
    let c = maxC, r = Math.ceil(c * cell.w * p.h / p.w / cell.h)
    if (r > maxR) { r = maxR; c = Math.max(1, Math.floor(r * cell.h * p.w / p.h / cell.w)) }
    let s = `\x1b[${row};${col}H`
    for (let i = 0; i < p.data.length; i += 4096) s += `\x1b_G${i ? '' : `a=T,f=100,q=2,C=1,c=${c},r=${r},`}m=${i + 4096 < p.data.length ? 1 : 0};${p.data.slice(i, i + 4096)}\x1b\\`
    out(s); return { c, r }
  }
  const bg = (r, g, b) => `\x1b[48;2;${r};${g};${b}m`, fg = (r, g, b) => `\x1b[38;2;${r};${g};${b}m`
  const TILE = bg(42, 43, 60), HOT = bg(49, 86, 140), OFF = bg(30, 31, 44), KEY = bg(58, 60, 84)
  const fade = t => fg(...[[137, 220, 235], [203, 166, 247]].reduce((a, b) => a.map((v, i) => Math.round(v + (b[i] - v) * t))))
  const clip = (t, w) => { t = clean(t).replace(/\n/g, ' '); return width(t) <= w ? t : plain(cut(t, w - 1)) + '…' }
  // A filled block, the unit everything tappable is made of.
  const tile = (x, y, w, h, tint, lines, act, center) => {
    let s = ''; const half = lines.length === 2 && (h === 3 || h === 4), off = half ? 1 : Math.max(0, Math.floor((h - lines.length) / 2))
    if (half) { // two lines cannot sit in the middle of three rows, so it gets half a row above and below
      const edge = (i, c) => `\x1b[${y + i};${x}H${C.r}${tint.replace('[48;', '[38;')}${c.repeat(w)}${C.r}`
      s += edge(0, '▄') + edge(3, '▀'); h = 4
    }
    for (let i = half ? 1 : 0; i < (half ? 3 : h); i++) {
      const [t, style = ''] = [].concat(lines[i - off] ?? ''); const c = clip(t, center ? w : w - 2), pad = center ? Math.floor((w - width(c)) / 2) : 1
      s += `\x1b[${y + i};${x}H${C.r}${tint}${' '.repeat(pad)}${style}${c}${C.r}${tint}${' '.repeat(Math.max(0, w - pad - width(c)))}${C.r}${x + w <= W ? ' ' : ''}`
    }
    if (act) hits.push({ x, x2: x + w - 1, y, y2: y + h - 1, act, t: plain(String([].concat(lines[0] ?? '')[0])).split(/[ :]/).slice(0, 2).join(' ') }); return s
  }
  const slim = () => W < 70, barH = () => H < 18 ? 1 : slim() ? 4 : 3
  const spread = (n, len = []) => { const order = [...Array(n).keys()].sort((a, b) => (len[b] ?? 0) - (len[a] ?? 0) || a - b); const room = W - 2 - (n - 1), w = Math.floor(room / n), more = room % n; let x = 2; return Array.from({ length: n }, (_, i) => { const r = { x, w: w + (order.indexOf(i) < more ? 1 : 0) }; x += r.w + 1; return r }) } // n buttons from margin to margin, spare columns to the longest labels
  const body = () => ({ top: 4, rows: H - 4 - barH() - 1 })
  const fit = v => { const { rows } = body(); return v?.space ? Math.max(1, v.space - 2) : v?.items ? Math.max(1, Math.floor((rows + 1) / 4)) : v?.cards ? Math.max(1, Math.floor(rows / (grid().h + 1))) : Math.max(1, rows - 2) }
  const grid = () => { const n = W >= 120 ? 4 : W >= 84 ? 3 : 2, w = Math.floor((W - 1 - n) / n); return { n, w, ih: Math.max(3, Math.round(w * cell.w * 0.5125 / cell.h)), get h() { return this.ih + 1 } } }
  const cards = (list, top, rows, from = 0) => {
    const g = grid(), pics = []; let s = ''
    list.slice(from * g.n, (from + Math.max(1, Math.floor((rows + 1) / (g.h + 1)))) * g.n).forEach((c, i) => {
      const x = 2 + (i % g.n) * (g.w + 1), y = top + Math.floor(i / g.n) * (g.h + 1); if (y + g.h - 1 > top + rows) return
      s += tile(x, y, g.w, g.h, TILE, [], c.act) + tile(x, y + g.ih, g.w, 1, KEY, [[c.title, C.b]])
      if (c.pic) pics.push([c.pic, y, x, g.w, g.ih])
    }); return { s, pics }
  }
  const chipRows = () => H >= 36 && W < 120 ? 2 : 1
  const drawChips = y => {
    let s = '', x = 2, r = 0; const h = 3
    if (!chips.length) return s + `\x1b[${y + 1};3H${C.dim}${cut('Nothing recognisable in the other panes yet.', W - 4)}`
    for (const c of chips) {
      const w = Math.min(W - 3, Math.max(12, width(c.text) + 4)); if (x + w > W) { x = 2; if (++r >= chipRows()) break }
      s += tile(x, y + r * (h + 1), w, h, TILE, [[c.text, C.cy + C.b]], () => open(() => resolve(c.text, c.src), c.text), true); x += w + 1
    } return s
  }
  // Home is one list of rows taller than the screen; only what fits whole is drawn.
  const ago = t => { const m = Math.floor((Date.now() - t) / 60000); return m < 1 ? 'just now' : m < 60 ? `${m} min` : m < 1440 ? `${Math.floor(m / 60)} h ${m % 60} min` : `${Math.floor(m / 1440)} d` }
  const waiting = () => SS.filter(x => x.need), TONE = { good: fg(166, 227, 161), warn: fg(249, 226, 175), bad: fg(243, 139, 168), calm: fg(137, 220, 235), off: C.dim }, back2 = t => ago(t) === 'just now' ? 'just now' : ago(t) + ' ago'
  const homeRows = () => {
    const cols = W >= 84 ? 2 : 1, col = spread(cols), rows = []
    const label = t => rows.push({ h: 1, put: y => `\x1b[${y};2H${C.dim}${cut(t, W - 3)}` })
    const tiles = (name, list, h = 3) => { if (!list.length) return; label(name)
      for (let i = 0; i < list.length; i += cols) rows.push({ h: h + 1, put: y => list.slice(i, i + cols).map((t, k) => tile(col[k].x, y, col[k].w, h, t.hot ? HOT : TILE, [[`${t.dot ? '● ' : ''}${t.a}`, C.b + (t.tone ? TONE[t.tone] : '')], [t.b ?? '', t.hot ? '' : C.dim], ...(h > 2 && t.c ? [[t.c, '']] : [])], t.act)).join('') }) }
    const need = waiting()
    if (need.length) tiles('WAITING ON YOU', need.map(x => ({ dot: 1, hot: 1, a: `${x.name}: ${x.need}`, b: x.need === 'wants permission' && x.ask ? x.ask.above.split('\n').filter(l => l && l !== x.ask.q).reverse().join(' · ') : x.ask?.q ?? x.last, c: x.since && back2(x.since), act: () => open(() => sessionView(x), x.name) })))
    else { label('WAITING ON YOU'); rows.push({ h: 2, put: y => `\x1b[${y};3H${cut(`${C.gr}✓${C.r} Nothing. ${C.dim}Questions and prompts show up here.`, W - 4)}` }) }
    const prs = [...PR.values()].flatMap(r => r.list.map(q => ({ ...q, r }))).sort((a, b) => a.rank - b.rank), stamp = [...PR.values()].map(r => r.at).filter(Boolean).sort()[0], lost = [...PR.values()].some(r => r.lost)
    tiles(`PULL REQUESTS · ${lost ? 'GitHub did not answer, ' : ''}as of ${stamp ? new Date(stamp).toTimeString().slice(0, 5) : '…'}`, prs.slice(0, 8).map(q => ({ dot: 1, tone: q.tone, a: `#${q.number} ${q.say}`, b: q.title, c: `${q.r.name}${q.rank === 0 && owner(q.r.root)?.status === 'busy' ? ' · its session is still working' : ''}`, act: () => open(() => prView(q), `#${q.number}`) })))
    tiles('SESSIONS', SS.filter(x => !x.need).map(x => ({ dot: 1, tone: x.status === 'busy' ? 'calm' : 'off', a: `${x.name}: ${x.status === 'busy' ? 'working' : 'finished'}`, b: x.last, c: x.since && (x.status === 'busy' ? `last prompt ${back2(x.since)}` : back2(x.since)), act: () => open(() => sessionView(x), x.name) })))
    label('MENTIONED IN YOUR OTHER PANES'); rows.push({ h: chipRows() * 4, put: drawChips })
    tiles('WORKTREES', [...WT.values()].map(r => ({ a: r.name, b: `${r.list.length} worktree${r.list.length === 1 ? '' : 's'} · ${r.list.filter(t => t.changed).length} with uncommitted changes`, act: () => open(() => treeView(r)) })), 2)
    const recent = hist.map((v, i) => ({ v, i })).reverse().filter((r, k, a) => a.findIndex(q => q.v.title === r.v.title) === k).slice(0, 6)
    tiles('MORE', [...(gallery.length ? [{ a: `${gallery.length} pictures`, b: 'open the gallery', act: () => open(() => file(PICS, null, 'Pictures')) }] : []),
      ...recent.map(({ v, i }) => ({ a: v.title, b: 'opened earlier', act: () => { at = i; scroll = v.start ?? 0; home = false; draw() } }))], 2)
    return rows
  }
  const drawHome = () => {
    const ready = [...PR.values()].flatMap(r => r.list).filter(q => q.rank === 0).length, n = waiting().length, sum = `${n ? `${n} waiting on you` : 'nothing waiting'} · ${ready} ready to merge`, end = H - barH() - 1
    let s = '', top
    if (W >= 84 && H >= 40) {
      const L = ['█   █▀▀ █▄ █ █▀▀', '█   █▀▀ █ ▀█ ▀▀█', '▀▀▀ ▀▀▀ ▀  ▀ ▀▀▀']
      L.forEach((l, i) => { s += `\x1b[${2 + i};3H` + [...l].map((c, k) => fade(k / l.length) + c).join('') + C.r })
      s += `\x1b[2;23H${C.b}Now${C.r}\x1b[3;23H${C.dim}${cut(sum, W - 24)}`; top = 6
    } else { s += `\x1b[1;2H${fade(0)}${C.b}LENS${C.r}  ${cut(sum, W - 9)}`; top = 3 }
    const rows = homeRows(), all = rows.reduce((a, r) => a + r.h, 0), room = end - top
    homeTop = Math.max(0, Math.min(homeTop, all - room)); homeMore = [homeTop > 0, homeTop < all - room]
    let y = top - homeTop; rows.forEach((r, i) => { const needs = r.h + (r.h === 1 ? rows[i + 1]?.h ?? 0 : 0); if (y >= top && y + needs - 1 <= end) s += r.put(y); y += r.h }) // a heading never shows without what it heads
    paint(s)
  }
  const draw = () => {
    const v = view(); hits = []; blank()
    if (!v) { drawHome(); return foot() }
    const { top, rows } = body(); let s = `\x1b[1;1H${cut(` ${C.b}${clean(v.title)}`, W)}\x1b[2;1H${cut(` ${C.dim}${clean(v.sub ?? '')}`, W)}\x1b[3;1H${C.dim}${'─'.repeat(W)}${C.r}`, pics = []
    const most = n => { scroll = Math.max(0, Math.min(scroll, n)); v.more = [scroll > 0, scroll < n] }
    if (v.intro != null) {
      const n = v.options.length, side = v.inline || rows < n * 2 + 6, room = side ? 4 : Math.min(n * 4, rows - 5), h = side ? 3 : Math.max(1, Math.floor(room / n) - 1), y0 = top + rows - (n ? (side ? 3 : n * (h + 1) - 1) : 0)
      const L = md(v.intro, Math.min(W - 3, 110)), space = y0 - top - (n ? 1 : 0); v.space = space; if (v.fromEnd) { scroll = L.length; v.fromEnd = false }
      most(Math.max(0, L.length - space))
      for (let i = 0; i < space && scroll + i < L.length; i++) { s += `\x1b[${top + i};3H${cut(L[scroll + i], W - 3)}`; hits.push({ y: top + i, line: plain(L[scroll + i]) }) }
      const cols = spread(side ? n : 1, v.options.map(o => o.text.length))
      v.options.forEach((o, i) => { const on = v.chosen === i; s += tile(cols[side ? i : 0].x, y0 + (side ? 0 : i * (h + 1)), cols[side ? i : 0].w, h, on ? HOT : TILE, [[`${on ? '●' : '○'} ${o.text}`, C.b], ...(o.sub && h > 1 ? [[o.sub, on ? '' : C.dim]] : [])], () => { if (o.go) return o.go(); v.chosen = i; note = ''; draw() }, side) })
    } else if (v.lines || v.md) {
      const L = v.md ? md(v.md, Math.min(W - 3, 110)) : v.lines; most(Math.max(0, L.length - rows))
      for (let i = 0; i < rows && scroll + i < L.length; i++) {
        s += `\x1b[${top + i};2H${v.mark === scroll + i ? C.ye + '▌' + C.r : ' '}${cut(L[scroll + i], W - 3)}`
        hits.push({ y: top + i, line: plain(L[scroll + i]) })
      }
    } else if (v.items) {
      most(Math.max(0, v.items.length - fit(v)))
      v.items.slice(scroll, scroll + fit(v)).forEach((it, i) => s += tile(2, top + i * 4, W - 2, 3, TILE, it.sub ? [[it.title, C.b], [it.sub, C.dim]] : [[it.title, C.b]], it.act))
    } else if (v.cards) { most(Math.max(0, Math.ceil(v.cards.length / grid().n) - fit(v))); const c = cards(v.cards, top, rows, scroll); s += c.s; pics = c.pics }
    else if (v.pic) pics.push([v.pic, top, 2, W - 2, rows])
    else if (v.options) {
      const n = v.options.length, any = v.options.some(o => o.pic), side = any && W >= n * 24
      const w = Math.floor((W - 1 - (side ? n : 1)) / (side ? n : 1)), h = side ? rows : Math.max(3, Math.min(any ? 99 : 5, Math.floor((rows + 1) / n) - 1))
      v.options.forEach((o, i) => {
        const x = side ? 2 + i * (w + 1) : 2, y = top + (side ? 0 : i * (h + 1)), on = v.chosen === i; if (y + h > top + rows + 1) return
        const t = [`${on ? '●' : '○'} ${name(o)}`, C.b]
        s += o.pic ? tile(x, y, w, h, on ? HOT : TILE, [], () => { v.chosen = i; draw() }) + tile(x, y, w, 1, on ? HOT : KEY, [t]) : tile(x, y, w, h, on ? HOT : TILE, [t], () => { v.chosen = i; draw() })
        if (o.pic) pics.push([o.pic, y + 1, x + 1, w - 2, h - 2])
      })
    }
    paint(s); pics2 = pics; foot()
  }
  const name = o => o.pic ? path.basename(o.text).replace(/\.\w+$/, '') : o.text
  const back = () => { if (home) return; if (at > 0 && !view().entry) { at--; scroll = view().start ?? 0; draw() } else goHome() }
  const goHome = () => { home = true; scroll = 0; homeTop = 0; note = ''; draw(); if (Date.now() - lookedAt > 5000) look().then(refresh) }
  const page = d => { const v = view(); if (!v) { homeTop += d * Math.max(4, H - 14); return draw() } scroll += d * fit(v); draw() }
  // The bar: every action that used to be a key, as a button a thumb can hit.
  const foot = () => {
    const v = view(), h = barH(), y = H - h + 1; hits = hits.filter(k => !k.bar)
    const B = v?.options && v.chosen != null && !v.sent ? [['‹', 'Back', back], ...(v.options[v.chosen].key ? [] : [['✎', 'Type it', () => answer(false)]]), ['➤', v.options[v.chosen].key ? 'Choose it' : 'Send it', () => answer(true), HOT]]
      : [['‹', 'Back', home ? null : back], ['⌂' + (slim() && !home && waiting().length ? ` ${waiting().length}` : ''), !slim() && !home && waiting().length ? `Home ${waiting().length}` : 'Home', home ? null : goHome, !home && waiting().length ? HOT : null], ['▲', 'Up', (home ? homeMore : v?.more)?.[0] ? () => page(-1) : null], ['▼', 'Down', (home ? homeMore : v?.more)?.[1] ? () => page(1) : null],
        ['⤢', 'Full', () => run('rex', ['zoom', '-b', ME])], [pinned ? '○' : '●', 'Follow', () => { pinned = !pinned; note = pinned ? 'Follow is off: copying elsewhere leaves this view alone' : 'Follow is on: text you copy in another pane opens here'; foot() }, pinned ? null : HOT]]
    const at = spread(B.length, B.map(b => b[1].length)); let s = `\x1b[${y - 1};1H\x1b[2K` + cut(` ${busy ? C.ye + busy : note ? C.ye + note : C.dim + (signal === 'nothing yet' ? '' : `last heard: ${signal}`)}`, W)
    for (let i = 0; i < h; i++) s += `\x1b[${y + i};1H\x1b[2K`
    B.forEach(([ic, t, act, tint], i) => { const k = hits.length; s += tile(at[i].x, y, at[i].w, h, act ? tint || KEY : OFF, h === 4 ? [[ic, act ? C.b : C.dim], [t, act ? '' : C.dim]] : [[`${ic} ${t}`, act ? C.b : C.dim]], act, true); if (hits.length > k) hits.at(-1).bar = true })
    paint(s)
  }

  // ----- answering a question -----
  const nap = ms => new Promise(r => setTimeout(r, ms))
  const tell = async (cmd, to, x) => process.env.LENS_DRY ? (fs.appendFileSync(process.env.LENS_DRY, `${cmd} ${x}\n`), '') : run('rex', [cmd, '-s', to, '-b', to, x])
  // Typed keys land on whatever is on screen there, so look first, every time.
  const typeInto = async (to, text, send) => {
    await sessions(); const x = SS.find(q => q.block === to)
    if (x?.status === 'waiting') return 'that pane has a question open, answer it first'
    const d = await draft(to); if (d) return 'that pane has an unsent draft, so nothing was typed'
    if (await tell('send', to, text) == null) return 'could not reach that pane'
    if (send) { await nap(300); if (await tell('send-key', to, 'enter') == null) return 'typed it, but could not press Enter' }
  }
  const draft = async b => { // what is typed in Claude's prompt; its own grey suggestions do not count
    const vt = (await run('rex', ['capture', '-s', b, '-b', b, '--format', 'vt']) ?? '').split('\n').slice(-40).findLast(l => plain(l).replace(/\x1b\S*?[A-Za-z]/g, '').startsWith('❯')); if (!vt) return ''
    let dim = false, o = ''; for (const t of vt.match(/\x1b\[[0-9;:]*m|\x1b\[[0-9;?]*[A-Za-z]|[\s\S]/gu)) { if (/^\x1b\[.*m$/.test(t)) { const c = t.slice(2, -1).split(';'); if (c.includes('0') || c.includes('22') || c[0] === '') dim = false; if (c[0] === '2' || c.includes('0') && c[c.indexOf('0') + 1] === '2') dim = true } else if (t[0] !== '\x1b' && !dim) o += t }
    return o.replace(/^❯/, '').replace(/[\s\u00a0]/g, '')
  }
  const answer = async send => {
    const v = view(), o = v.options[v.chosen], to = v.from?.block; if (v.going) return; v.going = true
    try {
      if (!to) note = 'could not reach the pane that asked'
      else if (o.key) {
        await sessions(); const x = SS.find(q => q.block === to)
        if (x?.status !== 'waiting' || x.ask?.id !== v.askId) { note = 'that question has changed, nothing was sent'; v.chosen = null; if (x) return replace(await sessionView(x)); return }
        if (await tell('send', to, o.key) == null) { note = 'could not reach that pane'; return }
        await nap(900); await sessions(); const n = SS.find(q => q.block === to)
        if (n?.status === 'waiting' && n.ask?.id !== v.askId) { note = 'chosen, and it has another question'; return replace(await sessionView(n)) }
        v.sent = true; note = n?.status === 'waiting' ? 'sent, but the question is still open there' : `chosen: ${o.text}`; return void (home || view() !== v || (home = true, homeTop = 0))
      } else {
        const bad = await typeInto(to, o.say ?? `${v.chosen + 1}. ${clean(name(o)).replace(/\n/g, ' ')}`, send)
        note = bad ?? (send ? 'sent' : 'typed into the prompt, not sent'); if (!bad) v.sent = true
      }
    } finally { v.going = false; draw() }
  }
  const replace = v => { hist[at] = { ...v, entry: hist[at].entry }; scroll = 0 }

  // ----- Claude sessions: Claude Code keeps one small status file per session -----
  const SDIR = path.join(HOME, '.claude/sessions'), PDIR = path.join(HOME, '.claude/projects'), blocks = new Map(), said = new Map(), roots = new Map()
  const blockOf = async pid => { if (!blocks.has(pid)) blocks.set(pid, (await run('ps', ['eww', '-o', 'command=', '-p', String(pid)]))?.match(/ REX_BLOCK=(block:[0-9a-f-]+)/)?.[1] ?? null); return blocks.get(pid) }
  const rootOf = async d => { if (!roots.has(d)) { const g = (await run('git', ['rev-parse', '--path-format=absolute', '--git-common-dir'], { cwd: d }))?.trim(); roots.set(d, g ? path.dirname(g) : null) } return roots.get(d) }
  const lastSaid = j => { // the newest thing it wrote to the reader, from the end of its transcript
    let f = path.join(PDIR, j.cwd.replace(/[^A-Za-z0-9]/g, '-'), j.sessionId + '.jsonl')
    if (!fs.existsSync(f)) { f = said.get(j.sessionId)?.f ?? fs.readdirSync(PDIR).map(d => path.join(PDIR, d, j.sessionId + '.jsonl')).find(p => fs.existsSync(p)); if (!f) return '' }
    const st = fs.statSync(f), old = said.get(j.sessionId); if (old?.size === st.size) return old.text
    const n = Math.min(st.size, 768 * 1024), b = Buffer.alloc(n), fd = fs.openSync(f, 'r'); fs.readSync(fd, b, 0, n, st.size - n); fs.closeSync(fd)
    let text = old?.text ?? ''
    for (const l of b.toString().split('\n').reverse()) { if (!l.includes('"type":"assistant"') || !l.includes('"text"')) continue
      try { const e = JSON.parse(l), t = !e.isSidechain && e.type === 'assistant' && e.message.content.filter(c => c.type === 'text').map(c => c.text).join('\n').trim(); if (t) { text = t; break } } catch {} }
    said.set(j.sessionId, { f, size: st.size, text }); return text
  }
  const dialog = text => { // a question or permission prompt as it stands on screen: 1. 2. 3. and what is above it
    const L = clean(text).split('\n').map(l => l.trimEnd()).slice(-70), O = /^\s*(?:❯\s*)?(\d)\.\s+(.*)/, rule = l => /^\s*[─━]{12,}/.test(l)
    let last = L.findLastIndex(l => O.test(l)), first = last; if (last < 0) return
    while (first >= 0 && !(O.exec(L[first])?.[1] === '1')) first--; if (first < 0) return
    const opts = []; for (let i = first; i < L.length && !rule(L[i]); i++) { const m = O.exec(L[i]); if (m) opts.push({ key: m[1], text: m[2].trim(), sub: '' }); else if (/ to (navigate|select|cancel|amend|toggle)/.test(L[i])) break; else if (L[i].trim() && opts.length) opts.at(-1).sub += (opts.at(-1).sub ? ' ' : '') + L[i].trim() }
    let from = first - 1; while (from >= 0 && !rule(L[from])) from--
    const above = L.slice(from + 1, first).filter(l => !/^\s*╌+\s*$/.test(l)).map(l => l.trim()), q = above.findLast(Boolean) ?? ''
    return { q, above: above.join('\n').trim(), opts, multi: opts.some(o => /^\[.\]/.test(o.text)), id: JSON.stringify([above, opts.map(o => o.text)]) }
  }
  let reading = null
  const sessions = () => reading ??= (async () => {
    try {
      const L = []
      for (const f of fs.readdirSync(SDIR).filter(f => /^\d+\.json$/.test(f))) {
        let j; try { j = JSON.parse(fs.readFileSync(path.join(SDIR, f), 'utf8')); process.kill(j.pid, 0) } catch { continue }
        if (j.kind !== 'interactive') continue
        const block = await blockOf(j.pid), full = lastSaid(j), end = full.trim().split(/\n\s*\n/).at(-1) ?? '', x = { id: j.sessionId, name: clean(j.name ?? path.basename(j.cwd)), status: j.status, cwd: j.cwd, root: await rootOf(j.cwd), block, full }
        x.since = j.status === 'busy' ? j.promptedAt : j.statusUpdatedAt
        x.last = clean((full.split('\n').find(l => l.trim()) ?? '')).replace(/^#+\s|[*`]/g, '').trim()
        if (j.status === 'waiting') { x.ask = block && dialog(await run('rex', ['capture', '-s', block, '-b', block]) ?? ''); x.need = j.waitingFor === 'permission prompt' ? 'wants permission' : 'has a question' }
        else if (j.status === 'idle' && /\?[\s*_)"”]*$/.test(end)) { x.need = 'asked you something'; x.last = clean(end).replace(/[*`\n]/g, ' ').trim() }
        L.push(x)
      }
      SS = L.sort((a, b) => a.name.localeCompare(b.name))
    } catch {} finally { reading = null }
  })()
  const owner = root => SS.filter(x => x.root === root && x.block).sort((a, b) => (b.name === path.basename(root)) - (a.name === path.basename(root)))[0]
  const jump = x => ({ text: 'Go to pane', go: () => run('rex', ['focus', '-s', x.block, x.block]) })
  const sessionView = async x => {
    const from = { block: x.block }, sub = `${x.cwd.replace(HOME, '~')} · ${x.need ?? (x.status === 'busy' ? 'working' : 'finished')}`, live = async () => { const n = SS.find(q => q.id === x.id); return n && n.status + n.ask?.id + n.full !== x.status + x.ask?.id + x.full ? sessionView(n) : null }
    if (!x.block) return { title: x.name, sub: sub + ' · not in a Rex pane', md: x.full, live }
    if (x.status === 'waiting') {
      if (!x.ask || x.ask.multi) return { title: x.name, sub, from, live, intro: (x.ask ? `${x.ask.above}\n\n${x.ask.opts.map(o => '- ' + o.text).join('\n')}\n\nThis one takes several answers, so it has to be given in its own pane.` : 'It is waiting, but I cannot read the question from here.'), options: [jump(x)], inline: true }
      return { title: x.name, sub, from, live, askId: x.ask.id, intro: x.ask.above, options: x.ask.opts.map(o => /^(type something|chat about)/i.test(o.text) ? { ...jump(x), text: o.text, sub: 'goes to that pane' } : o) }
    }
    return { title: x.name, sub, from, live, intro: x.full || 'It has not said anything yet.', inline: true, fromEnd: x.need, options: x.need ? [{ text: 'Yes', say: 'yes' }, { text: 'No', say: 'no' }, jump(x)] : [{ text: 'Status?', say: 'Where are we? Short answer.' }, jump(x)] }
  }

  // ----- pull requests and worktrees -----
  const latest = list => { const m = new Map(); for (const c of list ?? []) { const k = `${c.workflowName ?? ''}/${c.name ?? c.context}`, o = m.get(k); if (!o || (c.startedAt ?? '') >= (o.startedAt ?? '')) m.set(k, c) } return [...m.values()] } // a re-run replaces the run before it
  const rank = q => {
    const all = latest(q.statusCheckRollup), bad = all.filter(c => /FAIL|ERROR|TIMED|ACTION_REQ/.test(c.conclusion || c.state)).length, wait = all.filter(c => !(c.conclusion || /SUCCESS|FAIL|ERROR/.test(c.state ?? ''))).length, m = q.mergeStateStatus
    const t = (rank, tone, say) => ({ rank, tone, say })
    if (q.isDraft) return t(6, 'off', 'draft' + (m === 'DIRTY' ? ', has conflicts' : ''))
    if (m === 'DIRTY') return t(4, 'bad', 'has conflicts'); if (m === 'CLEAN') return t(0, 'good', 'can be merged')
    if (bad) return t(3, 'bad', `${bad} check${bad > 1 ? 's' : ''} failing${wait ? `, ${wait} running` : ''}`); if (wait) return t(1, 'warn', `${wait} check${wait > 1 ? 's' : ''} running`)
    return m === 'UNKNOWN' ? t(2, 'off', 'GitHub is still checking it') : m === 'BEHIND' ? t(2, 'warn', 'behind its base branch') : t(5, 'warn', 'blocked by the repository rules')
  }
  const projects = async () => [...new Set([...SS.map(x => x.root), ...await Promise.all(repos.map(r => rootOf(r.dir)))].filter(Boolean))]
  const pulls = async () => { for (const root of await projects()) {
    if (!(await run('git', ['remote', '-v'], { cwd: root }))?.includes('github')) continue // nowhere to have pull requests
    const o = await run('gh', ['pr', 'list', '--limit', '30', '--json', 'number,title,url,isDraft,mergeStateStatus,headRefName,statusCheckRollup'], { cwd: root }), old = PR.get(root)
    PR.set(root, o == null ? { name: path.basename(root), root, list: [], ...old, lost: true } : { name: path.basename(root), root, at: Date.now(), list: JSON.parse(o).map(q => ({ number: q.number, title: clean(q.title), url: q.url, head: q.headRefName, ...rank(q) })) })
  } for (const k of PR.keys()) if (!(await projects()).includes(k)) PR.delete(k) }
  const trees = async () => { const P = await projects(); for (const root of P) {
    const o = await run('git', ['worktree', 'list', '--porcelain'], { cwd: root }); if (!o) continue
    const list = await Promise.all(o.trim().split('\n\n').map(async b => { const dir = b.match(/^worktree (.*)/)[1], st = await run('git', ['--no-optional-locks', 'status', '--porcelain'], { cwd: dir }); return { dir, branch: b.match(/^branch refs\/heads\/(.*)/m)?.[1] ?? `at ${b.match(/^HEAD (.{8})/m)?.[1]}`, gone: st == null, changed: (st ?? '').split('\n').filter(Boolean).length } }))
    WT.set(root, { name: path.basename(root), root, list })
  } for (const k of WT.keys()) if (!P.includes(k)) WT.delete(k) }
  const treeView = r => ({ title: `${r.name} worktrees`, sub: 'updates by itself · tap one for its changes', key: JSON.stringify([WT.get(r.root), PR.get(r.root)?.list]), live: async () => WT.has(r.root) && JSON.stringify([WT.get(r.root), PR.get(r.root)?.list]) !== view().key ? treeView(r) : null,
    items: [{ title: 'Browse the files', sub: r.root.replace(HOME, '~'), act: () => open(() => file(r.root)) }, ...[...(WT.get(r.root)?.list ?? [])].sort((a, b) => b.changed - a.changed).map(t => { const q = PR.get(r.root)?.list.find(q => q.head === t.branch); return { title: t.branch, sub: [t.gone ? 'folder is missing' : t.changed ? `${t.changed} changed` : 'clean', q && `#${q.number} ${q.say}`, path.basename(t.dir)].filter(Boolean).join(' · '), act: () => open(() => changes(t), t.branch) } })] })
  const changes = async t => {
    const st = await run('git', ['--no-optional-locks', 'status', '--short', '--branch'], { cwd: t.dir }), df = await run('git', ['--no-optional-locks', 'diff', 'HEAD'], { cwd: t.dir })
    return st && { title: t.branch, sub: t.dir.replace(HOME, '~'), lines: [...clean(st).trimEnd().split('\n'), '', ...(df ? await bat('x.diff', df.slice(0, 200000)) : ['Nothing uncommitted in tracked files.'])] }
  }
  const prView = async q => {
    const v = await issue(String(q.number), { cwd: q.r.root }); if (!v) return
    const x = owner(q.r.root); if (!x) return { ...v, sub: `${v.sub} · no session open for it` }
    const can = q.rank === 0
    return { title: v.title, sub: `${q.say} · answers go to ${x.name}${x.status === 'busy' ? ', which is still working' : ''}`, repo: v.repo, intro: v.md, inline: true, from: { block: x.block }, options: [...(can ? [{ text: 'Merge it', say: `Merge #${q.number}.` }] : []), { text: "What's left?", say: `What is left before #${q.number} can merge? Short answer.` }, jump(x)] }
  }

  // ----- keeping it all current, without a model and without redrawing what did not change -----
  const layout = () => JSON.stringify(hits.filter(h => h.act && !h.bar).map(h => [h.x, h.y, h.t])), shifted = () => { const a = layout(); draw(); if (layout() !== a) shiftAt = Date.now() }
  let print = ''
  const refresh = async () => {
    const p = JSON.stringify([SS.map(x => [x.name, x.status, x.need, x.last, x.ask?.id, x.since && ago(x.since)]), [...PR.values()], [...WT.values()], chips.map(c => c.text), repos, gallery.length]), changed = p !== print; print = p
    if (home) { if (changed && !down) shifted(); return }
    const v = view(), n = v?.live && v.chosen == null && !v.going && !down ? await v.live() : null
    if (n && view() === v && v.chosen == null) { const k = scroll; replace(n); scroll = k; shifted() } else if (changed && v.chosen == null) foot()
  }
  const every = (ms, fn, when = () => true) => { let on = false; const go = async () => { if (on || !when()) return; on = true; try { await fn(); await refresh() } catch {} finally { on = false } }; setInterval(go, ms); return go }

  // ----- what the other panes mention, so nothing has to be selected by finger -----
  let looking = false, dirsAt = 0, dirs = [], lookedAt = 0; const seen = new Map()
  const look = async () => {
    if (looking) return; looking = true; lookedAt = Date.now()
    try {
      const v = JSON.parse(await run('rex', ['api', 'call', '-s', SESSION, 'session.view', '{}'])), win = v.windows.find(w => w.layers.some(l => l.blocks.some(b => b.block_id === ME)))
      const ids = [win, ...v.windows.filter(w => w !== win)].filter(Boolean).flatMap(w => w.layers.flatMap(l => l.blocks.map(b => b.block_id))).filter(b => b !== ME)
      const found = new Map(), stale = Date.now() - dirsAt > 60000; if (stale) { dirs = await cwds(null); dirsAt = Date.now() } noteFile('')
      for (const src of ids) {
        const text = clean(await run('rex', ['capture', '-s', SESSION, '-b', src])).split('\n').slice(-120).join('\n'), old = seen.get(src); const got = old?.text === text ? old.got : []; if (!got.length && old?.text !== text) {
        for (const m of text.matchAll(/(?:([\w.-]+) )?(#\d{2,6})\b/g)) got.push([m.index, m[1] && fs.existsSync(path.join(CODE, m[1], '.git')) ? `${m[1]} ${m[2]}` : m[2]])
        for (const m of text.matchAll(/[~\w.][\w.~/-]*\.[a-z]{1,5}(?::\d+)?/g)) { const f = m[0].replace(/:\d+$/, '').replace(/^~/, HOME); if (/\w\.\w/.test(f) && ['', ...dirs, NOTES].filter(d => d != null).some(d => (d || path.isAbsolute(f)) && fs.existsSync(path.join(d, f)))) got.push([m.index, m[0]]) }
        for (const m of text.matchAll(/\b(?=[a-f]*\d)(?=\d*[a-f])[0-9a-f]{7,10}\b/g)) for (const d of dirs) if (await run('git', ['cat-file', '-e', m[0] + '^{commit}'], { cwd: d }) != null) { got.push([m.index, m[0]]); break }
        const low = text.toLowerCase(); for (const [k, f] of notes) if (k.length >= 8 && k.includes(' ')) { const i = low.lastIndexOf(k); if (i >= 0) got.push([i, path.basename(f, '.md')]) }
        seen.set(src, { text, got }) }
        for (const [, t] of got.sort((a, b) => b[0] - a[0])) { const bare = t.replace(/^\S+ (?=#)/, ''); if (!found.has(t) && !(t === bare && [...found.keys()].some(k => k.endsWith(' ' + t)))) { if (t !== bare) found.delete(bare); found.set(t, src) } }
      }
      chips = [...found].slice(0, 14).map(([text, src]) => ({ text, src }))
      if (stale) { const tops = await Promise.all(dirs.map(rootOf)); repos = [...new Set(tops.filter(Boolean))].map(dir => ({ dir, name: path.basename(dir) })) }
    } catch {} finally { looking = false }
  }

  // ----- finding what a selection means -----
  const cwds = async src => { // the pane it came from first, then every other pane in the session
    const v = JSON.parse(await run('rex', ['api', 'call', '-s', SESSION, 'session.view', '{}']) ?? '{"windows":[]}')
    const ids = [...new Set([src, ...v.windows.flatMap(w => w.layers.flatMap(l => l.blocks.map(b => b.block_id)))])].filter(b => b && b !== ME)
    const ps = await Promise.all(ids.map(b => run('rex', ['block', 'call', '-s', SESSION, '-b', b, 'process', '{}'])))
    return [...new Set(ps.map(p => { try { const j = JSON.parse(p); return j.foreground?.cwd ?? j.ancestors?.[0]?.cwd } catch {} }).filter(Boolean))]
  }
  const F = 'number,title,state,body,url,labels,comments,author'
  const issue = async (n, where) => {
    for (const kind of ['pr', 'issue']) {
      const o = await run('gh', [kind, 'view', n, '--json', kind === 'pr' ? F + ',statusCheckRollup,additions,deletions,isDraft' : F, ...(where.repo ? ['-R', where.repo] : [])], where.cwd ? { cwd: where.cwd } : {})
      if (!o) continue
      const j = JSON.parse(o), repo = j.url.split('/').slice(3, 5).join('/'), ck = latest(j.statusCheckRollup)
      const bad = ck.filter(c => /FAIL|ERROR|TIMED/.test(c.conclusion || c.state)).length, wait = ck.filter(c => !(c.conclusion || /SUCCESS|FAIL|ERROR/.test(c.state))).length
      const facts = [`**${j.isDraft ? 'DRAFT' : j.state}**`, `by ${j.author?.login}`, kind === 'pr' && `+${j.additions} -${j.deletions}`, ck.length && (bad ? `**${bad} check${bad > 1 ? 's' : ''} failing**` : wait ? `${wait} checks running` : 'checks green'), ...j.labels.map(l => l.name)].filter(Boolean).join(' · ')
      return { title: `#${n} ${j.title}`, sub: `${repo} ${kind === 'pr' ? 'pull request' : 'issue'}`, repo, md: `${facts}\n\n${j.body}` + j.comments.map(c => `\n\n# ${c.author?.login ?? '?'} · ${c.createdAt.slice(0, 10)}\n${c.body}`).join('') }
    }
  }
  const file = async (f, line, title) => {
    const st = fs.statSync(f), sub = f.replace(HOME, '~')
    if (st.isDirectory()) {
      const all = fs.readdirSync(f).filter(n => n[0] !== '.'), pics = all.filter(n => IMG.test(n))
      if (pics.length && pics.length * 2 >= all.length) return { title: title ?? path.basename(f) + '/', sub, cards: await Promise.all(pics.slice(0, 40).map(async n => ({ title: n.replace(/^\d+ /, '').replace(/\.\w+$/, ''), pic: await png(path.join(f, n), 480), act: () => open(() => file(path.join(f, n), null, n.replace(/^\d+ /, '').replace(/\.\w+$/, ''))) }))) }
      return { title: title ?? path.basename(f) + '/', sub, items: all.slice(0, 200).map(n => ({ title: n, act: () => open(() => file(path.join(f, n))) })) }
    }
    if (IMG.test(f)) { const pic = await png(f); return pic && { title: title ?? path.basename(f), sub, pic } }
    if (st.size > 2e6) return { title: path.basename(f), sub, md: `Too big to draw here (${(st.size / 1e6).toFixed(1)} MB).` }
    const t = fs.readFileSync(f, 'utf8'); if (t.includes('\0')) return { title: path.basename(f), sub, md: 'A binary file.' }
    if (/\.md$/i.test(f) && !line) return { title: title ?? path.basename(f, '.md'), sub, md: t }
    return { title: title ?? path.basename(f) + (line ? `:${line}` : ''), sub, lines: await bat(f, t), mark: line ? line - 1 : undefined, start: line ? Math.max(0, line - 8) : 0 }
  }
  let notes; const noteFile = name => {
    if (!notes) { notes = new Map(); for (const f of NOTES ? fs.readdirSync(NOTES, { recursive: true }) : []) if (f.endsWith('.md') && !/(^|\/)(\.|node_modules)/.test(f)) { const k = path.basename(f, '.md').toLowerCase(); if (k !== 'readme' && !notes.has(k)) notes.set(k, path.join(NOTES, f)) } }
    return notes.get(name.toLowerCase())
  }
  const resolve = async (raw, src, hintRepo) => {
    const t = clean(raw).replace(/\s*\n\s*/g, ' ').trim().replace(/^[`"'(\[⏺•-]+\s*|[`"')\],.;:]+$/g, '').trim()
    if (t.length < 2 || t.length > 400) return
    let m
    if ((m = t.match(/github\.com\/([\w.-]+\/[\w.-]+)\/(?:issues|pull)\/(\d+)/))) return issue(m[2], { repo: m[1] })
    const dirs = await cwds(src)
    if ((m = t.match(/(?:([\w.-]+(?:\/[\w.-]+)?)\s*)?#(\d{1,6})\b/)) && t.length < 120) {
      const named = m[1] && [path.join(CODE, m[1])].filter(d => fs.existsSync(path.join(d, '.git')))
      if (m[1]?.includes('/')) { const v = await issue(m[2], { repo: m[1] }); if (v) return v }
      if (named?.length) { const v = await issue(m[2], { cwd: named[0] }); if (v) return v }
      if (hintRepo) { const v = await issue(m[2], { repo: hintRepo }); if (v) return v }
      const found = (await Promise.all(dirs.map(d => issue(m[2], { cwd: d })))).filter(Boolean).filter((v, i, a) => a.findIndex(x => x.repo === v.repo) === i)
      if (found.length === 1) return found[0]
      if (found.length) return { title: `#${m[2]}`, sub: 'exists in several repos open here', items: found.map(v => ({ title: v.title, sub: v.sub, act: () => go(v) })) }
    }
    if ((m = t.match(/^(~?[^:]*?[^:\s])(?::(\d+))?(?::\d+)?$/))) {
      const p = m[1].replace(/^~(?=\/)/, HOME)
      if (/[/.]/.test(p)) for (const d of ['', ...dirs, NOTES, CODE].filter(d => d != null)) { const f = d ? path.join(d, p) : p; if ((d || path.isAbsolute(p)) && fs.existsSync(f)) return file(f, m[2] && +m[2]) }
    }
    if (/^[0-9a-f]{7,40}$/.test(t)) for (const d of dirs) { const o = await run('git', ['show', '--stat', '--patch', '--format=%s%n%n%an, %ar%n%n%b', t, '--'], { cwd: d }); if (o) return { title: t.slice(0, 9), sub: `commit in ${path.basename(d)}`, lines: await bat('x.diff', o.slice(0, 200000)) } }
    const name = t.replace(/^\[+|\]+$/g, '').split(/[|#]/)[0].trim(), nf = noteFile(name); if (nf) return file(nf)
    const q = t.replace(/[^\p{L}\p{N}\s_.]/gu, ' ').trim(); if (q.length < 3 || q.split(/\s+/).length > 14) return
    if (!NOTES || !INDEX) return
    let r = []; try { r = JSON.parse(await run('qmd', ['--index', INDEX, 'search', q, '--json', '-n', '8'])) } catch {}
    r = r.map(x => ({ x, f: noteFile(x.title) })).filter(y => y.f)
    if (r.length) return { title: `"${q.slice(0, 60)}"`, sub: 'in your notes', items: r.map(({ x, f }) => ({ title: x.title, sub: clean(x.snippet).replace(/^@@.*?@@[^\n]*\n/, '').replace(/\s+/g, " ").replace(/^.*?description:\s*["']?/, "").slice(0, 200), act: () => open(() => file(f)) })) }
  }
  let turn = 0
  const open = async (fn, what) => {
    const mine = ++turn; busy = 'looking…'; foot()
    let v; try { v = await fn() } catch (e) { note = clean(e.message) }
    if (mine !== turn) return            // a newer selection won
    busy = ''; if (v) go(v); else { note = `nothing found for ${what ?? 'that'}`; foot() }
  }

  // ----- signals from Rex -----
  let last = '', lastAt = 0
  const heard = (name, p, block) => {
    const text = name === 'url_clicked' ? p.url : p.text; if (!text || block === ME) return
    if (text === last && Date.now() - lastAt < 1500) return
    last = text; lastAt = Date.now()
    // Never echo what was copied: it could be a password. Only its size.
    signal = `${{ url_clicked: 'link', clipboard_written: 'copy', selection_copied: 'selection' }[name]}, ${text.length} characters`
    if (pinned) return foot()
    open(() => resolve(text, block), `that ${signal}`)
  }
  const listen = () => {
    const p = spawn('rex', ['events', '-s', SESSION, '--json'], { stdio: ['ignore', 'pipe', 'ignore'] }); let buf = ''
    p.stdout.on('data', d => { buf += d; let i; while ((i = buf.indexOf('\n')) >= 0) { const l = buf.slice(0, i); buf = buf.slice(i + 1); try { const e = JSON.parse(l).payload.event; if (e.type === 'block_event' && /^(clipboard_written|selection_copied|url_clicked)$/.test(e.payload.name)) heard(e.payload.name, e.payload.payload, e.payload.block_id) } catch {} } })
    p.on('exit', () => { if (!closing) setTimeout(listen, 2000) }); child = p
  }
  let child, closing = false, down
  const quit = code => { closing = true; child?.kill(); fs.rmSync(SOCK, { force: true }); for (const f of temp) fs.rmSync(f, { force: true }); out('\x1b_Ga=d,d=A,q=2\x1b\\\x1b[?1002l\x1b[?1006l\x1b[?25h\x1b[?1049l'); process.exit(code === 75 ? 75 : 0) }

  // ----- what Claude pushes -----
  if (await new Promise(r => { const c = net.connect(SOCK, () => { c.end(); r(true) }); c.on('error', () => r(false)) })) { console.error('a Lens pane is already running'); process.exit(1) }
  fs.rmSync(SOCK, { force: true })
  net.createServer(c => { let b = ''; c.on('error', () => {}); c.on('data', d => b += d); c.on('end', () => { let m; try { m = JSON.parse(b) } catch { return }
    if (m.reload) return quit(75) // the wrapper starts the new version in the same pane
    if (m.show) open(() => file(m.show, null, m.title))
    if (m.ask) open(async () => ({ title: m.ask, sub: 'Tap one, then send it', from: m.from, options: await Promise.all(m.options.map(async o => ({ ...o, pic: o.file && await png(o.file) }))) }))
  }) }).listen(SOCK, () => fs.chmodSync(SOCK, 0o600))

  // ----- keys and mouse -----
  const under = (x, y) => hits.findLast(h => h.act && y >= h.y && y <= h.y2 && x >= h.x && x <= h.x2)
  const click = (x, y, h, moved) => { if (h) { if (moved && !h.bar) { note = 'the list moved just then, tap again'; return foot() } return h.act() }
    
    let best
    for (const k of hits) if (k.line != null && Math.abs(k.y - y) <= 1) for (const m of k.line.matchAll(/\[\[[^\]]+\]\]|https?:\/\/[^\s)]+|(?:[\w.-]+\/[\w.-]+)?#\d+|[\w.~/-]+\.\w+(?::\d+)?/g)) {
      const a = m.index + 3, b = a + m[0].length - 1, d = Math.max(a - x, x - b, 0) + Math.abs(k.y - y) * 2
      if (d <= 4 && (!best || d < best.d)) best = { d, t: m[0] }
    }
    if (best) open(() => resolve(best.t, null, view().repo), best.t)
  }
  let due = false; const later = () => { if (!due) { due = true; setImmediate(() => { due = false; draw() }) } }
  const by = n => { if (home) { homeTop += n; return later() } const v = view(); scroll += v.items || v.cards ? Math.sign(n) : n; later() }
  process.stdin.setRawMode(true); process.stdin.setEncoding('utf8')
  process.stdin.on('data', d => {
    for (const [k, , b, x, y, up] of d.matchAll(/(\x1b\[<(\d+);(\d+);(\d+)([Mm])|\x1b\[[A-D56]~?|[\s\S])/g).map(m => [m[0], m[1], m[2], +m[3], +m[4], m[5]])) {
      if (b != null) { if (b === '64') by(-3); else if (b === '65') by(3); else if (b === '0' && up === 'M') down = { x, y, y0: y, hit: under(x, y), moved: Date.now() - shiftAt < 350 }
        else if (b === '32' && down) { if (Math.abs(y - down.y0) > 1) down.drag = true; if (down.drag && y !== down.y) { by(down.y - y); down.y = y } }
        else if (up === 'm' && down) { const d = down; down = null; if (!d.drag) click(d.x, d.y0, d.hit, d.moved) } continue }
      if (k === 'q' || k === '\x03') quit()
      else if (k === 'p') { pinned = !pinned; note = ''; foot() }
      else if (k === 'h') goHome()
      else if (k === '\x1b[D' || k === '\x7f') back()
      else if (k === '\x1b[C' && (home ? hist.length : at < hist.length - 1)) { if (!home) at++; home = false; scroll = view().start ?? 0; draw() }
      else if (k === '\x1b[A' || k === 'k') by(-1); else if (k === '\x1b[B' || k === 'j') by(1)
      else if (k === '\x1b[5~') page(-1); else if (k === '\x1b[6~' || k === ' ') page(1)
      else if (k === '\r' && view()?.chosen != null && !view().sent) answer(true)
      else if (/[1-9]/.test(k)) { const v = view(); v?.options ? v.options[k - 1] && (v.chosen = k - 1, draw()) : v?.items?.[k - 1]?.act() }
    }
  })
  process.stdout.on('resize', async () => { await measure(); shown = []; drawn = '?'; out('\x1b[2J'); draw() })
  for (const s of ['SIGINT', 'SIGTERM', 'SIGHUP']) process.on(s, quit)
  await measure(); out('\x1b[?1049h\x1b[?25l\x1b[?1002h\x1b[?1006h'); listen(); draw()
  const S = every(5000, sessions), L = every(20000, look, () => home), T = every(30000, trees, () => home || view()?.key), G = every(60000, pulls, () => home || view()?.key)
  let soon; try { fs.watch(SDIR, () => { clearTimeout(soon); soon = setTimeout(S, 150) }) } catch {}
  await S(); await L(); T(); G()
  file(PICS).then(v => { gallery = v.cards ?? []; refresh() }).catch(() => {})
}
