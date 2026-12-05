import { expect, mock, test } from 'claude-code/testing'

// «Para ti» por verbo (elegido con la opción recomendada, 2026-11-26): «pregunta» mezclaba cosas distintas. Cada ⏳ va
// en la sección de lo que pide (◆ Decidir, ✓ Por verificar, ✋ Hacer) con los botones que qdd le manda: Funciona y No
// funciona, Listo y No puedo. Uno de un qdd anterior, sin pide ni opciones, va en Decidir con los botones de siempre.

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-tareas',
  viewport: { columns: 160, rows: 40 },
  props: { title: 'Tareas', isFocused: true, bodyColumns: 60, placement: 'dock', scroll: { offset: 0, bodyRows: 40 } },
} as const

const opcion = (valor, etiqueta) => ({ valor, etiqueta, descripcion: '' })
const VERIFICAR = { pregunta: 'pregunta:espera-v', atender: 'atender:barra:1', donde: 'Barra · Pruebas', texto: '¿Funciona el botón nuevo?', pide: 'verificar', opciones: [opcion('hecho', 'Funciona'), opcion('no_funciona', 'No funciona'), opcion('todavia_no', 'Todavía no')] }
const HACER = { pregunta: 'pregunta:espera-h', atender: 'atender:relay:1', donde: 'Relay · Código', texto: '¿Creaste el secreto en el relay?', pide: 'hacer', opciones: [opcion('hecho', 'Listo'), opcion('no_puedo', 'No puedo'), opcion('todavia_no', 'Todavía no')] }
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


test('cada ⏳ en la sección de lo que pide, con sus botones', async ($, on) => {
  const ui = await montado($, on, [], [VERIFICAR, HACER, ANTERIOR])
  expect((await ui.find({ key: 'esperas-decidir' })).props.label).toContain('◆ Decidir · 1')
  expect((await ui.find({ key: 'esperas-verificar' })).props.label).toContain('✓ Por verificar · 1')
  expect((await ui.find({ key: 'esperas-hacer' })).props.label).toContain('✋ Hacer · 1')
  const orden = (await claves(ui)).filter((k) => String(k).startsWith('esperas-'))
  expect(orden).toEqual(['esperas-decidir', 'esperas-verificar', 'esperas-hacer'])
  const etiquetas = (await ui.findAll({ type: 'Button' })).map((b) => b.props.label)
  for (const e of ['Funciona', 'No funciona', 'Listo', 'No puedo', 'Ya lo hice']) expect(etiquetas).toContain(e)
})

test('«No funciona» le llega a qdd con su valor', async ($, on) => {
  const r = { acciones: [], esperas: [VERIFICAR], respuestas: [] as string[][] }
  preparar(on, r)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await esperar()
  const ui = await $.ui.mount({ ...PANEL, surface: 'terminal' })
  const boton = (await ui.findAll({ type: 'Button' })).find((b) => b.props.label === 'No funciona')
  await ui.press({ key: boton.props.key })
  await esperar()
  expect(r.respuestas).toEqual([['pregunta:espera-v', 'no_funciona']])
})

test('una sección se pliega sola, sin tocar las demás', async ($, on) => {
  const ui = await montado($, on, [], [VERIFICAR, HACER])
  await ui.press({ key: 'esperas-verificar' })
  expect((await ui.find({ key: 'esperas-verificar' })).props.label).toContain('▸')
  const etiquetas = (await ui.findAll({ type: 'Button' })).map((b) => b.props.label)
  expect(etiquetas).not.toContain('No funciona')
  expect(etiquetas).toContain('No puedo')
})
