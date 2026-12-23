import { expect, mock, test } from 'claude-code/testing'

// Formato de las preguntas de «Para ti» (pedido de la persona, 2026-12-06: «deberían ser auto explicativas con un
// formato definido … el objetivo, cuál es la pregunta y qué esperas de mí»). Un ⏳ que trae «Para qué» y «Qué espero de
// ti» se dibuja como la tarjeta antes de integrar: tres secciones y la pregunta entera, sin cortarla al ancho. Uno
// anterior, sin ellas, sigue en una línea.

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-tareas',
  viewport: { columns: 160, rows: 40 },
  props: { title: 'Tareas', isFocused: true, bodyColumns: 60, placement: 'dock', scroll: { offset: 0, bodyRows: 40 } },
} as const

const opcion = (valor, etiqueta) => ({ valor, etiqueta, descripcion: '' })
const ANTERIOR = { pregunta: 'pregunta:espera-a', atender: 'atender:otro:1', donde: 'Otro · PR', texto: '¿Sigo?' }

function preparar(on, r) {
  mock.clock(on)
  mock.env(on, {})
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-1' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('process.run', ($, e) => {
    if (e.argv.includes('binario')) return { value: { exitCode: 1, stdout: '', stderr: '' } }
    if (e.argv.includes('responder')) r.respuestas.push([...e.argv].slice(-2))
    if (e.argv.includes('panel')) return { value: { exitCode: 0, stdout: JSON.stringify({ formato: 1, carpeta: '/work', estado: null, motivo: 'x', acciones: r.acciones, esperas_persona: r.esperas }), stderr: '' } }
    return { value: { exitCode: 0, stdout: '{}', stderr: '' } }
  })
}

const esperar = () => new Promise((res) => setTimeout(res, 20))

async function montado($, on, acciones, esperas) {
  preparar(on, { acciones, esperas, respuestas: [] })
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await esperar()
  return $.ui.mount({ ...PANEL, surface: 'terminal' })
}

async function claves(ui) {
  return (await ui.findAll({ type: 'Button' })).map((b) => b.props.key ?? b.key)
}


const LARGA = '¿Cuántos mensajes en tiempo real marca el contador del proveedor para el día completo en que qdd contó cinco mil doscientos cuarenta y nueve?'
const CON_SECCIONES = { pregunta: 'pregunta:espera-s', atender: 'atender:mej:3', donde: 'Contador de mensajes · Publicación', texto: LARGA, pide: 'decidir',
  para_que: 'Comprobar que qdd cuenta los mensajes igual que el proveedor, que es quien cobra por ellos.',
  espero: 'Que me escribas el número que ves en el contador de ese día.',
  opciones: [opcion('todavia_no', 'Todavía no'), opcion('ya_no_va', 'Ya no va')] }

test('una pregunta con secciones dice qué espero de ti, para qué y la pregunta entera', async ($, on) => {
  const ui = await montado($, on, [], [CON_SECCIONES, ANTERIOR])
  for (const texto of [/^\s*Qué espero de ti$/, /el número que ves en el contador/, /^\s*Para qué$/, /quien cobra por ellos/, /^\s*La pregunta$/]) {
    expect(await ui.find({ type: 'Text', text: texto })).toBeDefined()
  }
  const etiquetas = (await ui.findAll({ type: 'Button' })).map((b) => String(b.props.label))
  expect(etiquetas.some((l) => l.includes('cinco mil doscientos cuarenta y nueve?'))).toBe(true)
  expect(etiquetas).toContain('Todavía no')
  expect(etiquetas).toContain('¿Sigo?')
})

test('una pregunta sin secciones sigue en una línea, sin títulos', async ($, on) => {
  const ui = await montado($, on, [], [ANTERIOR])
  expect(await ui.find({ type: 'Text', text: /^\s*Qué espero de ti$/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /^\s*La pregunta$/ })).toBeUndefined()
})
