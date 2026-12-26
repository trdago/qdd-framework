import { expect, mock, test } from 'claude-code/testing'

// MEJ-155 (qdd-movile, 2026-12-25; la persona pidió una prueba determinista desde QDD Móvil): una sesión de fondo de
// Claude Code (isInteractive false) llamó AskUserQuestion y esperó más de 3,5 h sin que la pregunta llegara al teléfono
// ni a «Para ti», con el modo goal «trabajando». qdd-tareas registraba solo en una sesión interactiva, y una pregunta
// «responder en el PC» (MEJ-094) vencía al minuto porque nadie le daba latido. Además, un mensaje del teléfono lo tomó
// un proceso sin chat y quedó en falla por $.prompt.submit. Reloj y procesos simulados: sin Claude Code real.
// Lo de qdd (el goal en pausa, las opciones del ⏳ espejo, la instrucción que vuelve a esperar) lo fija
// cli/pkg/consola/pregunta_sesion_fondo_mej155_test.go.

type Salida = { exitCode: number; stdout: string; stderr: string }
const ok = (d: unknown): Salida => ({ exitCode: 0, stdout: JSON.stringify(d), stderr: '' })
const pausa = () => new Promise((res) => setTimeout(res, 20))

const ASK = {
  questions: [{ question: '¿Bajo los modelos ahora?', header: 'Modelos', multiSelect: false, options: [{ label: 'Sí, bajarlos', description: '4 GB' }, { label: 'Después', description: '' }] }],
}
const RESERVADAS = ['tool', 'tool_use_id', 'agentId', 'requestMeta', 'consent']
const entradaDe = (e) => Object.fromEntries(Object.entries(e).filter(([k]) => !RESERVADAS.includes(k)))
const SIN_CHAT = '$.prompt.submit is not available in this mode: no session is bound in this process'
const MENSAJE = '📱 La persona te escribe desde «Pixel» (QDD Móvil). Atiéndelo como un mensaje suyo:\n\nsigue'

const nuevo = (extra = {}) => ({
  llamadas: [] as string[][],
  registros: [] as any[],
  enviados: [] as string[],
  latidos: [] as any[],
  conPermiso: false,
  soltar: null as null | (() => void),
  ...extra,
})

function preparar(on, r) {
  r.reloj = mock.clock(on)
  mock.env(on, {})
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-fondo' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('ui.notify', () => ({ value: { isSent: true } }))
  on('ui.log', () => ({ value: undefined }))
  on('classic.PermissionRequest', () => ({}))
  on('prompt.submit', ($, e) => {
    // Claude Code rechaza con ese texto; un hook de prueba que lanza sale como «no implementation», así que llega como
    // drop: el mod lo reconoce por el motivo, venga por donde venga.
    if (r.sinChat) return { drop: SIN_CHAT }
    r.enviados.push(e.text)
    return { text: e.text }
  })
  // El motor: la herramienta queda abierta (el diálogo de la sesión de fondo) hasta r.soltar().
  on('tool.call', async ($, e) => {
    const dialogo = new Promise<void>((res) => (r.soltar = res))
    if (r.conPermiso) r.$.classic.PermissionRequest({ tool_name: e.tool, tool_input: entradaDe(e), ...(e.agentId ? { agent_id: e.agentId } : {}) })
    await dialogo
    return { result: 'hecho' }
  })
  on('process.run', ($, e) => {
    const argv = [...e.argv]
    r.llamadas.push(argv)
    if (argv.includes('binario')) return { value: { exitCode: 1, stdout: '', stderr: '' } }
    if (argv[2] === 'telefono' && argv[3] === 'latir') return { value: ok(r.latidos.shift() ?? { activo: true, entregar: [] }) }
    if (argv[2] === 'telefono' && argv[3] === 'devolver' && r.sinDevolver) return { value: { exitCode: 1, stdout: '', stderr: 'Error: unknown command "devolver" for "qdd consola telefono"' } }
    if (argv[2] !== 'pregunta') return { value: ok({ formato: 1, carpeta: '/work', estado: null, motivo: 'x', acciones: [] }) }
    if (argv[3] === 'registrar') {
      r.registros.push(JSON.parse(e.init?.stdin ?? '{}'))
      return { value: ok({ id: 'p1', accion: 'pregunta:p1' }) }
    }
    if (argv[3] === 'esperar') return { value: ok({ id: 'p1', estado: 'pendiente' }) }
    return { value: ok({ id: 'p1', estado: 'respondida', respondida_en: 'pc' }) }
  })
}

async function deFondo($, on, r) {
  r.$ = $
  preparar(on, r)
  await $.session.start({ surface: null, isInteractive: false, cwd: '/work' })
  await pausa()
}

function preguntar($, r, extra = {}) {
  const llamada = $.tool.call({ tool: 'AskUserQuestion', ...ASK, tool_use_id: 't1', ...extra })
  return async () => {
    while (!r.soltar) await new Promise((res) => setTimeout(res, 1))
    r.soltar()
    await llamada
    await pausa()
  }
}

const de = (r, sub) => r.llamadas.filter((a) => a[2] === 'pregunta' && a[3] === sub)

test('una sesión de fondo registra su AskUserQuestion para responder en el PC y le da latido mientras sigue abierta (MEJ-155)', async ($, on) => {
  const r = nuevo()
  await deFondo($, on, r)
  const cerrar = preguntar($, r)
  await pausa()
  await r.reloj.advance(6_000)
  await pausa()
  expect(r.registros).toEqual([{ sesion: 'sesion-fondo', herramienta: 'AskUserQuestion', entrada: ASK, responder_en: 'pc' }])
  // Sin latido vencía al minuto: a los 3 minutos la pregunta sigue viva (la cola vence a los 60 s sin latido).
  for (let i = 0; i < 9; i++) {
    await r.reloj.advance(20_000)
    await pausa()
  }
  const latidos = de(r, 'esperar')
  expect(latidos.length).toBeGreaterThanOrEqual(8)
  expect(latidos[0]).toEqual(['qdd', 'consola', 'pregunta', 'esperar', 'p1', '--segundos', '0'])
  await cerrar()
  expect(de(r, 'cerrar').map((a) => a[4])).toEqual(['p1'])
  const antes = de(r, 'esperar').length
  await r.reloj.advance(60_000)
  await pausa()
  expect(de(r, 'esperar').length).toBe(antes)
})

test('en una sesión de fondo, aunque Claude Code pida el permiso, la pregunta queda registrada y nada espera al teléfono (MEJ-155)', async ($, on) => {
  const r = nuevo({ conPermiso: true })
  await deFondo($, on, r)
  const cerrar = preguntar($, r)
  await r.reloj.advance(6_000)
  await pausa()
  expect(r.registros.map((x) => x.responder_en)).toEqual(['pc'])
  // Sin terminal, Claude Code puede esperar al hook antes de mostrar el diálogo: el hook no se queda esperando.
  expect(de(r, 'esperar').filter((a) => a[6] !== '0')).toEqual([])
  await cerrar()
})

test('un subagente de una sesión de fondo sigue sin registrar sus preguntas, como hoy (MEJ-155)', async ($, on) => {
  const r = nuevo({ conPermiso: true })
  await deFondo($, on, r)
  const cerrar = preguntar($, r, { agentId: 'a1' })
  await r.reloj.advance(6_000)
  await pausa()
  expect(r.registros).toEqual([])
  await cerrar()
})

test('la sesión de fondo no late para el teléfono: no toma mensajes que no puede entregar (MEJ-155)', async ($, on) => {
  const r = nuevo()
  await deFondo($, on, r)
  await r.reloj.advance(30_000)
  await pausa()
  expect(r.llamadas.filter((a) => a[2] === 'telefono' && a[3] === 'latir')).toEqual([])
})

test('un proceso sin chat devuelve el mensaje del teléfono y deja de tomarlos; nunca queda en falla por $.prompt.submit (MEJ-155)', async ($, on) => {
  const r = nuevo({ sinChat: true, latidos: [{ activo: true, entregar: [{ solicitud: 's1', nombre: 'Pixel', mensaje: MENSAJE }] }] })
  r.$ = $
  preparar(on, r)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await pausa()
  const tel = (sub) => r.llamadas.filter((a) => a[2] === 'telefono' && a[3] === sub)
  expect(tel('fallo')).toEqual([])
  expect(tel('devolver')[0]?.slice(0, 7)).toEqual(['qdd', 'consola', 'telefono', 'devolver', 's1', '--sesion', 'sesion-fondo'])
  expect(tel('devolver')[0]?.[8]).toMatch(/de fondo/)
  expect(tel('latir').at(-1)).toEqual(['qdd', 'consola', 'telefono', 'latir', '--sesion', 'sesion-fondo', '--fin'])
  const latidos = tel('latir').length
  await r.reloj.advance(30_000)
  await pausa()
  expect(tel('latir').length).toBe(latidos)
})

test('con un qdd sin «devolver», el proceso sin chat la deja con falla como antes y deja de tomarlas (MEJ-155)', async ($, on) => {
  const r = nuevo({ sinChat: true, sinDevolver: true, latidos: [{ activo: true, entregar: [{ solicitud: 's1', nombre: 'Pixel', mensaje: MENSAJE }] }] })
  r.$ = $
  preparar(on, r)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await pausa()
  const fallo = r.llamadas.find((a) => a[2] === 'telefono' && a[3] === 'fallo')
  expect(fallo?.slice(0, 5)).toEqual(['qdd', 'consola', 'telefono', 'fallo', 's1'])
})

test('una consola con chat sigue entregando el mensaje del teléfono (MEJ-155)', async ($, on) => {
  const r = nuevo({ latidos: [{ activo: true, entregar: [{ solicitud: 's1', nombre: 'Pixel', mensaje: MENSAJE }] }] })
  r.$ = $
  preparar(on, r)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await pausa()
  expect(r.enviados).toEqual([MENSAJE])
  expect(r.llamadas.filter((a) => a[2] === 'telefono' && (a[3] === 'devolver' || a[3] === 'fallo'))).toEqual([])
})
