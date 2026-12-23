import { expect, mock, test } from 'claude-code/testing'

// RFC 0032, DATA-02 (la persona, 2026-12-07: «QDD debería exigir verificar que exista un contrato siempre que toca
// datos»): un cambio a un contrato de datos ya entregado espera a la persona en «▶ Para ti», con el antes y el ahora y
// dos botones sin tecla. Su respuesta la registra qdd; con el no, la IA recibe qué hacer.
// contrato: fichas#1f7109dc

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-tareas',
  viewport: { columns: 160, rows: 60 },
  props: { title: 'Tareas', isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 80 } },
  surface: 'terminal',
} as const

const CAMBIO = {
  id: 'contrato:abc123def456', tipo: 'contrato', turno: 7, de_persona: true, carpeta: '/work/arbol',
  etiqueta: '¿El contrato de «exportar_csv» ahora espera esto?', detalle: 'tests/test_csv.py',
  contrato: { ficha: 'cobros', superficie: 'exportar_csv', archivo: 'tests/test_csv.py', antes: ["assert filas[0] == ['id', 'total']"], ahora: ["assert filas[0] == ['id', 'total', 'moneda']"] },
}

type Salida = { exitCode: number; stdout: string; stderr: string }
const ok = (d: unknown): Salida => ({ exitCode: 0, stdout: JSON.stringify(d), stderr: '' })
const pausa = () => new Promise((res) => setTimeout(res, 20))

async function montado($, on, acciones) {
  const r = { llamadas: [] as string[][], enviados: [] as string[] }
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
    if (argv[2] === 'panel') return { value: ok({ formato: 1, carpeta: '/work', estado: null, motivo: 'x', acciones }) }
    if (argv[2] === 'contrato') return { value: ok({ estado: argv[4] === 'si' ? 'aprobado' : 'rechazado', mensaje: 'La persona rechazó el cambio al contrato de datos «exportar_csv».' }) }
    return { value: ok({}) }
  })
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await pausa()
  return { r, ui: await $.ui.mount({ ...PANEL }) }
}

const botones = async (ui) => (await ui.findAll({ type: 'Button' })).map((b) => b.props)

test('un cambio de contrato se ve en «Para ti» con el antes, el ahora y dos botones sin tecla', async ($, on) => {
  const { ui } = await montado($, on, [CAMBIO])
  for (const texto of [/#7 ¿El contrato de «exportar_csv» ahora espera esto\?/, /ficha cobros · tests\/test_csv\.py/, /Antes/, /\['id', 'total'\]$/, /Ahora/, /'moneda'\]/]) {
    expect(await ui.find({ type: 'Text', text: texto })).toBeDefined()
  }
  const props = (await botones(ui)).filter((p) => String(p.key).startsWith('contrato-'))
  expect(props.map((p) => p.label)).toEqual(['✓ Sí, ahora espera esto', '✗ No, déjala como estaba'])
  expect(props.every((p) => p.hotkey === undefined)).toBe(true)
})

test('con el no, qdd lo registra y la IA recibe qué hacer', async ($, on) => {
  const { r, ui } = await montado($, on, [CAMBIO])
  await ui.press({ key: 'contrato-no-' + CAMBIO.id })
  await pausa()
  expect(r.llamadas.filter((a) => a[2] === 'contrato')).toEqual([['qdd', 'consola', 'contrato', CAMBIO.id, 'no']])
  expect(r.enviados).toEqual(['La persona rechazó el cambio al contrato de datos «exportar_csv».'])
})
