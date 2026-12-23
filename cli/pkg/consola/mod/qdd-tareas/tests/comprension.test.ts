import { expect, mock, test } from 'claude-code/testing'

// RFC 0028, fase 2 (la persona eligió preguntar al integrar, con alternativas y explicación, 2026-11-29): un merge que
// trae algo nuevo muestra primero el relato de qué se construyó y cómo, después las preguntas una a una con un botón por
// alternativa, y se confirma recién cuando quedan entendidas. Los botones no tienen tecla: las teclas de otra consola
// no son la persona. qdd decide el paso; el panel solo dibuja lo que trae «comprension» y manda lo que se eligió.

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-tareas',
  viewport: { columns: 160, rows: 60 },
  props: { title: 'Tareas', isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 80 } },
  surface: 'terminal',
} as const

const RELATO = {
  que: 'Preguntas antes de integrar.',
  como: 'Un paquete que revisa el banco.',
  decidio_sola: 'Sin tool MCP propia.',
  descarto: 'Una IA que juzga.',
  sin_verificar: 'El teléfono.',
  c4: { nivel: 'componentes', diagrama: 'C4Component\n  Component(c, "comprension")\n  Rel(c, g, "lee")' },
}
const pedido = (comprension, extra = {}) => ({
  id: 'pedido:7', tipo: 'pedido', etiqueta: 'Integrar #365', detalle: 'qdd consola mergear-pr 365', estado: 'pendiente', confirmar: true, turno: 20,
  bloqueo: 'Antes de integrar #365: lee el relato y responde 3 preguntas (sin responder)', comprension, ...extra,
})
const EN_RELATO = pedido({ pr: 365, paso: 'relato', relato: RELATO, punto: 1, total: 3, constancia: 'sin responder' })
const EN_PREGUNTA = pedido({
  pr: 365, paso: 'pregunta', relato: RELATO, punto: 2, total: 3, constancia: 'respondiendo: punto 2 de 3',
  pregunta: { tipo: 'tecnico', texto: '¿Dónde quedan las respuestas?', alternativas: ['En el repo', 'En la carpeta de qdd', 'En el relay', 'En el PR'], reserva: true,
    explicacion: 'Lo que respondes es tuyo, no del código: piensa dónde guarda qdd lo que no va a git.' },
  anterior: { correcta: false, la_correcta: 'Integra como hoy', por_que: 'Un fix no es nuevo.', evidencia: 'comprension#2b0eb042' },
})
const ENTENDIDO = pedido({ pr: 365, paso: 'entendido', relato: RELATO, punto: 1, total: 3, constancia: 'Entendido: 3 de 3 (1 con reserva)' }, { tecla: 'a', bloqueo: undefined })

type Salida = { exitCode: number; stdout: string; stderr: string }
const ok = (d: unknown): Salida => ({ exitCode: 0, stdout: JSON.stringify(d), stderr: '' })
const pausa = () => new Promise((res) => setTimeout(res, 20))

function preparar(on, r) {
  mock.clock(on)
  mock.env(on, {})
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-1' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('prompt.submit', ($, e) => {
    r.enviados.push(e.text)
    return { text: e.text }
  })
  on('process.run', ($, e) => {
    const argv = [...e.argv]
    r.llamadas.push(argv)
    if (argv.includes('binario')) return { value: { exitCode: 1, stdout: '', stderr: '' } }
    if (argv[2] === 'panel') return { value: ok({ formato: 1, carpeta: '/work', estado: null, motivo: 'x', acciones: r.acciones }) }
    if (argv[2] === 'comprension' && argv[4] === 'otra') return { value: ok({ paso: 'sin_entender', otra_pedida: true, mensaje: 'La persona pidió otra oportunidad con la tarjeta del #365.' }) }
    if (argv[2] === 'comprension') return { value: ok({ paso: 'pregunta' }) }
    return { value: ok({}) }
  })
}

async function montado($, on, acciones) {
  const r = { acciones, llamadas: [] as string[][], enviados: [] as string[] }
  preparar(on, r)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await pausa()
  return { r, ui: await $.ui.mount({ ...PANEL }) }
}

const botones = async (ui) => (await ui.findAll({ type: 'Button' })).map((b) => b.props)

test('primero el relato de qué se construyó y cómo, con un botón «Leído» sin tecla y sin confirmar el merge', async ($, on) => {
  const { r, ui } = await montado($, on, [EN_RELATO])
  for (const texto of [/Preguntas antes de integrar\./, /Un paquete que revisa el banco\./, /Sin tool MCP propia\./, /Una IA que juzga\./, /El teléfono\./, /C4Component/, /Antes de integrar #365/]) {
    expect(await ui.find({ type: 'Text', text: texto })).toBeDefined()
  }
  const props = await botones(ui)
  expect(props.map((p) => p.key)).not.toContain('b-pedido:7')
  const leido = props.find((p) => p.key === 'comp-pedido:7-leido')
  expect(leido.label).toContain('Leído')
  expect(leido.hotkey).toBeUndefined()

  await ui.press({ key: 'comp-pedido:7-leido' })
  await pausa()
  expect(r.llamadas.filter((a) => a[2] === 'comprension')).toEqual([['qdd', 'consola', 'comprension', 'pedido:7', 'leido']])
  expect(r.enviados).toEqual([])
})

test('una pregunta a la vez, con un botón por alternativa y la explicación de la anterior', async ($, on) => {
  const { r, ui } = await montado($, on, [EN_PREGUNTA])
  expect(await ui.find({ type: 'Text', text: /Punto 2 de 3 · técnico · reserva/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /¿Dónde quedan las respuestas\?/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /✗ Era «Integra como hoy»/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Un fix no es nuevo\. · comprension#2b0eb042/ })).toBeDefined()

  const alternativas = (await botones(ui)).filter((p) => String(p.key).startsWith('comp-pedido:7-'))
  expect(alternativas.map((p) => p.label)).toEqual(['En el repo', 'En la carpeta de qdd', 'En el relay', 'En el PR'])
  expect(alternativas.every((p) => p.hotkey === undefined)).toBe(true)

  await ui.press({ key: 'comp-pedido:7-1' })
  await pausa()
  expect(r.llamadas.filter((a) => a[2] === 'comprension')).toEqual([['qdd', 'consola', 'comprension', 'pedido:7', '1']])
})

test('entendido, el merge se confirma como siempre y dice la constancia', async ($, on) => {
  const { ui } = await montado($, on, [ENTENDIDO])
  expect((await botones(ui)).map((p) => p.key)).toContain('b-pedido:7')
  expect(await ui.find({ type: 'Text', text: /✓ Entendido: 3 de 3 \(1 con reserva\)/ })).toBeDefined()
})

// FND-352 (la persona, 2026-12-05: «debería tener un botón que me explique con más detalles, queda muy críptico»):
// después de «Leído» la pregunta quedaba sola, sin el relato ni contexto. «Explícame» abre la explicación de la
// pregunta y vuelve a mostrar el relato; abrirlo no responde nada.
// contrato: comprension#c37ae267
test('«Explícame» abre la explicación de la pregunta y el relato, sin responder', async ($, on) => {
  const { r, ui } = await montado($, on, [EN_PREGUNTA])
  const explicacion = { type: 'Text', text: /piensa dónde guarda qdd lo que no va a git/ }
  const relato = { type: 'Text', text: /Un paquete que revisa el banco\./ }
  expect(await ui.find(explicacion)).toBeUndefined()
  expect(await ui.find(relato)).toBeUndefined()

  const boton = (await botones(ui)).find((p) => p.key === 'comp-explicame-pedido:7')
  expect(boton.label).toContain('Explícame')
  expect(boton.hotkey).toBeUndefined()

  await ui.press({ key: 'comp-explicame-pedido:7' })
  await pausa()
  expect(await ui.find(explicacion)).toBeDefined()
  expect(await ui.find(relato)).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /¿Dónde quedan las respuestas\?/ })).toBeDefined()
  expect(r.llamadas.filter((a) => a[2] === 'comprension')).toEqual([])

  expect((await botones(ui)).find((p) => p.key === 'comp-explicame-pedido:7').label).toContain('Ocultar')
  await ui.press({ key: 'comp-explicame-pedido:7' })
  await pausa()
  expect(await ui.find(explicacion)).toBeUndefined()
})

test('una pregunta preparada antes de «Explícame», sin explicación, igual vuelve a mostrar el relato', async ($, on) => {
  const sinExplicacion = pedido({ ...EN_PREGUNTA.comprension, pregunta: { ...EN_PREGUNTA.comprension.pregunta, explicacion: undefined } })
  const { ui } = await montado($, on, [sinExplicacion])
  await ui.press({ key: 'comp-explicame-pedido:7' })
  await pausa()
  expect(await ui.find({ type: 'Text', text: /Un paquete que revisa el banco\./ })).toBeDefined()
})

// La tarjeta (la persona, 2026-12-06: «deberían ser autoexplicativas con un formato definido, condensando la información
// en secciones que permitan distinguir el objetivo, cuál es la pregunta y qué esperas de mí»): una por PR, con tres
// secciones fijas, y sin apretar «Leído» antes: el relato queda detrás de «Explícame». «Qué espero de ti» va arriba: sin
// él, la persona no sabía que la pregunta era para mostrar que entendió.
// contrato: comprension#28fbab74
const TARJETA = pedido({
  pr: 365, paso: 'pregunta', relato: RELATO, punto: 1, total: 1, constancia: 'sin responder',
  pregunta: { tipo: 'negocio', espero: 'Que confirmes que entiendes qué cambia antes de integrarlo. La respuesta está en «Qué cambia»; no es un examen.',
    antes: 'La IA te pedía aprobar cosas con textos como «Mergear #367», que no se entienden.',
    ahora: 'Si la IA escribe algo así, qdd no te lo muestra y le pide que lo escriba en palabras normales.',
    para_que: 'Para que siempre sepas qué estás aprobando, aunque estés en el teléfono.',
    texto: 'La IA escribe «Mergear #367» para pedirte algo. ¿Qué ves tú?',
    alternativas: ['Llega con un aviso', 'qdd la reescribe', 'No llega a tu panel', 'Llega sin tecla'] },
}, { bloqueo: 'Antes de integrar #365: responde su tarjeta (sin responder)' })

test('la tarjeta dice qué cambia (antes y ahora), para qué y la pregunta, sin pasar antes por el relato', async ($, on) => {
  const { ui } = await montado($, on, [TARJETA])
  for (const texto of [/^\s*Qué espero de ti$/, /no es un examen/, /^\s*Qué cambia$/, /^\s*Antes: La IA te pedía aprobar/, /^\s*Ahora: Si la IA escribe algo así/, /^\s*Para qué$/, /aunque estés en el teléfono/, /^\s*La pregunta$/, /«Mergear #367» para pedirte algo/]) {
    expect(await ui.find({ type: 'Text', text: texto })).toBeDefined()
  }
  expect(await ui.find({ type: 'Text', text: /Punto 1 de 1/ })).toBeUndefined()
  expect(await ui.find({ type: 'Text', text: /Un paquete que revisa el banco\./ })).toBeUndefined()
  const alternativas = (await botones(ui)).filter((p) => /^comp-pedido:7-\d$/.test(String(p.key)))
  expect(alternativas.map((p) => p.label)).toEqual(['Llega con un aviso', 'qdd la reescribe', 'No llega a tu panel', 'Llega sin tecla'])
})

// La persona, 2026-12-07 (captura de la tarjeta de #437: «se ve muy desordenado»): las líneas largas volvían a la columna
// 0 porque la sangría eran espacios dentro del texto; las secciones iban pegadas, sin aire; las alternativas se
// repartían de a dos por línea con anchos distintos y «Explícame» quedaba entre la pregunta y sus respuestas. Ahora la
// sangría es de una caja, cada sección lleva un espacio arriba, las alternativas van una por línea y «Explícame» después.
test('la tarjeta se lee ordenada: sangría de caja, secciones con aire y una alternativa por línea', async ($, on) => {
  const largo = 'Una prueba decía de qué corrida salió, pero para ver sus capturas había que buscar la carpeta del run a mano.'
  const conSecciones = pedido({
    pr: 365, paso: 'pregunta', relato: RELATO, punto: 1, total: 1, constancia: 'sin responder',
    pregunta: { tipo: 'negocio', espero: 'Que confirmes que entiendes.', antes: largo, ahora: 'Un botón 📷.', para_que: 'Mirar sin salir.', texto: '¿Qué pasa?', alternativas: ['Una', 'Dos', 'Tres', 'Cuatro'], explicacion: 'Piensa.' },
  })
  const { ui } = await montado($, on, [conSecciones])

  const cuerpo = await ui.find({ key: 'comp-cuerpo-pedido:7' })
  expect(cuerpo?.props.paddingLeft).toBe(3)
  const textosDe = (n): { text: string }[] => (n?.type === 'Text' ? [{ text: (n.children || []).filter((h) => typeof h === 'string').join('') }] : (n?.children || []).filter((h) => typeof h === 'object').flatMap(textosDe))
  const textos = textosDe(cuerpo)
  expect(textos.some((t) => t.text.includes('buscar la carpeta del run a mano'))).toBe(true)
  for (const t of textos) expect(t.text).not.toMatch(/^\s/)

  for (const s of ['cambia', 'para-que', 'texto']) expect((await ui.find({ key: 'comp-seccion-' + s }))?.props.marginTop).toBe(1)

  const fila = await ui.find({ key: 'comp-fila-pedido:7' })
  expect(fila?.props.flexDirection).toBe('column')
  const orden = (await botones(ui)).map((p) => String(p.key)).filter((k) => k.startsWith('comp-'))
  expect(orden).toEqual(['comp-pedido:7-0', 'comp-pedido:7-1', 'comp-pedido:7-2', 'comp-pedido:7-3', 'comp-explicame-pedido:7'])
})

// Otra oportunidad (la persona, 2026-12-07: «no debería tener que preguntar qué hacemos con lo que contesté mal para
// tener otra oportunidad, debería tener un botón para volver a intentar»). Con un punto sin entender, la tarjeta muestra
// la explicación de la última y «↻ Otra oportunidad»: un clic lo anota en qdd y le pasa a la IA lo que tiene que hacer.
// contrato: comprension#46f8fd3e
const SIN_ENTENDER = pedido({
  pr: 365, paso: 'sin_entender', relato: RELATO, punto: 1, total: 1, constancia: 'sin entender el punto 1 de 1',
  anterior: { correcta: false, la_correcta: 'No, la ficha cambió en el mismo cambio', por_que: 'La IA ya la revisó.', evidencia: 'fichas#bb5d34ea' },
}, { bloqueo: 'Antes de integrar #365: el punto 1 quedó sin entender; «↻ Otra oportunidad» le pide a la IA que te lo explique con preguntas nuevas' })

test('con un punto sin entender, «↻ Otra oportunidad» se lo pide a la IA con un clic', async ($, on) => {
  const { r, ui } = await montado($, on, [SIN_ENTENDER])
  expect(await ui.find({ type: 'Text', text: /✗ Era «No, la ficha cambió en el mismo cambio»/ })).toBeDefined()
  const otra = (await botones(ui)).find((p) => p.key === 'comp-otra-pedido:7')
  expect(otra.label).toContain('Otra oportunidad')
  expect(otra.hotkey).toBeUndefined()

  await ui.press({ key: 'comp-otra-pedido:7' })
  await pausa()
  expect(r.llamadas.filter((a) => a[2] === 'comprension')).toEqual([['qdd', 'consola', 'comprension', 'pedido:7', 'otra']])
  expect(r.enviados).toEqual(['La persona pidió otra oportunidad con la tarjeta del #365.'])
})

test('pedida la otra oportunidad, la tarjeta dice que la IA prepara preguntas nuevas y no repite el botón', async ($, on) => {
  const PEDIDA = pedido({ ...SIN_ENTENDER.comprension, otra_pedida: true }, { bloqueo: 'Antes de integrar #365: la IA te explica el punto 1 y prepara preguntas nuevas' })
  const { ui } = await montado($, on, [PEDIDA])
  expect(await ui.find({ type: 'Text', text: /◌ La IA te lo explica en el chat y prepara preguntas nuevas/ })).toBeDefined()
  expect((await botones(ui)).map((p) => p.key)).not.toContain('comp-otra-pedido:7')
})
