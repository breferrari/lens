// Loaded before the prototype, so that it runs the same every time and stays unchanged itself.
// The clock starts at LENS_STAGE_NOW and stops before a minute has passed: every time on screen stays the
// same, and the prototype can still tell two taps apart. The terminal is as large as LENS_STAGE_SIZE says,
// and takes the size in LENS_STAGE_NEXT on SIGUSR2.
const start = Number(process.env.LENS_STAGE_NOW), began = performance.now()
Date.now = () => start + Math.min(59_000, Math.trunc(performance.now() - began))

const size = s => { [process.stdout.columns, process.stdout.rows] = s.split('x').map(Number) }
size(process.env.LENS_STAGE_SIZE)
process.stdin.setRawMode = () => process.stdin
process.on('SIGUSR2', () => { size(process.env.LENS_STAGE_NEXT); process.stdout.emit('resize') })
