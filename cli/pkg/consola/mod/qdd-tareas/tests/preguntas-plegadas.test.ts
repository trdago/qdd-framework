import { expect, mock, test } from 'claude-code/testing'

// Pedido de la persona (2026-11-08): «deberían quedar en secciones distintas; un botón en la sección Para ti que puedo
// expandir si quiero y si no solo veo el número con un símbolo de pregunta, pero lo que estamos trabajando siempre
// primero». Los pedidos y las fichas (acciones) van primero en «▶ Para ti»; después «◆ Decidir · N» con los ⏳. Lo abierto en la
// terminal va arriba, a la vista (MEJ-057, la persona eligió «Arriba con botones», 2026-11-15).
// 2026-11-25 la persona dijo «no veo nada que me estés preguntando» con 30 ⏳ plegados: ahora llegan desplegados y «◆ Decidir · N»
// los pliega si ella quiere (el modo goal eligió la opción recomendada «Desplegadas, sin tope», 2026-11-26).
// Desde «Para ti» por verbo (2026-12-05) el «? N» de antes es cada sección («◆ Decidir · N», «✓ Por verificar · N»…).

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-tareas',
  viewport: { columns: 160, rows: 40 },
  props: { title: 'Tareas', isFocused: true, bodyColumns: 60, placement: 'dock', scroll: { offset: 0, bodyRows: 40 } },
} as const

const PEDIDO = { id: 'pedido:1', tipo: 'pedido', etiqueta: 'Mergear', detalle: 'gh pr merge', tecla: 'a', estado: 'pendiente', confirmar: true, turno: 12, siguiente: true }
const FICHA = { id: 'aprobar:x', tipo: 'aprobar', etiqueta: 'Aprobar «x»', detalle: 'qdd modules approve x', confirmar: true, turno: 13 }
const ESPERA = { id: 'pregunta:espera-1', tipo: 'pregunta', origen: 'estado', estado: 'pendiente', etiqueta: '⏳', detalle: '¿Sigo?', confirmar: true, turno: 14 }
const DIALOGO = { id: 'pregunta:abc', tipo: 'pregunta', origen: 'ia', estado: 'pendiente', etiqueta: '¿Cuál prefieres?', detalle: '¿Cuál prefieres?', confirmar: true, turno: 15 }
const EN_LA_TABLA = { pregunta: ESPERA.id, atender: 'atender:barra:1', donde: 'Barra · PR', texto: '¿Sigo?' }

function preparar(on, r) {
  mock.clock(on)
  mock.env(on, {})
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-1' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('process.run', ($, e) => {
    if (e.argv.includes('binario')) return { value: { exitCode: 1, stdout: '', stderr: '' } }
    if (e.argv.includes('panel')) return { value: { exitCode: 0, stdout: JSON.stringify({ formato: 1, carpeta: '/work', estado: null, motivo: 'x', acciones: r.acciones, esperas_persona: r.esperas }), stderr: '' } }
    return { value: { exitCode: 0, stdout: '{}', stderr: '' } }
  })
}

const esperar = () => new Promise((res) => setTimeout(res, 20))

async function montado($, on, acciones, esperas = [EN_LA_TABLA]) {
  preparar(on, { acciones, esperas })
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await esperar()
  return $.ui.mount({ ...PANEL, surface: 'terminal' })
}

async function claves(ui) {
  return (await ui.findAll({ type: 'Button' })).map((b) => b.props.key ?? b.key)
}

test('las acciones primero; los ⏳ se ven desplegados bajo «◆ Decidir · N», después de las acciones, y lo de la terminal va arriba', async ($, on) => {
  const ui = await montado($, on, [PEDIDO, FICHA, ESPERA, DIALOGO])
  const boton = await ui.find({ key: 'esperas-decidir' })
  expect(boton.props.label).toContain('◆ Decidir · 1')
  expect(boton.props.label).toContain('▾')
  expect(await ui.find({ key: 'espera-0' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /#15 ¿Cuál prefieres\?/ })).toBeDefined()
  const orden = (await claves(ui)).filter((k) => ['b-' + PEDIDO.id, 'b-' + FICHA.id, 'esperas-decidir'].includes(k))
  expect(orden).toEqual(['b-' + PEDIDO.id, 'b-' + FICHA.id, 'esperas-decidir'])
})

test('al tocar «◆ Decidir · N» se pliegan; otro toque las despliega, con su número y sus botones', async ($, on) => {
  const ui = await montado($, on, [PEDIDO, ESPERA, DIALOGO])
  await ui.press({ key: 'esperas-decidir' })
  expect(await ui.find({ key: 'espera-0' })).toBeUndefined()
  await ui.press({ key: 'esperas-decidir' })
  expect(await ui.find({ key: 'espera-0' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /#15 ¿Cuál prefieres\?/ })).toBeDefined()
})

test('solo preguntas: «Para ti» muestra solo el «◆ Decidir · N»', async ($, on) => {
  const ui = await montado($, on, [ESPERA])
  expect((await ui.find({ key: 'esperas-decidir' })).props.label).toContain('◆ Decidir · 1')
  expect(await ui.find({ key: 'b-' + PEDIDO.id })).toBeUndefined()
})

test('sin preguntas no hay botón «◆ Decidir · N»', async ($, on) => {
  const ui = await montado($, on, [PEDIDO], [])
  expect(await ui.find({ key: 'b-' + PEDIDO.id })).toBeDefined()
  expect(await ui.find({ key: 'esperas-decidir' })).toBeUndefined()
})
