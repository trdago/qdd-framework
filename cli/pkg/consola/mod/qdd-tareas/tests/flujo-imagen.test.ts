import { expect, mock, test } from 'claude-code/testing'

// Imagen por nodo (propuesta de qdd-movile-42): el nodo elegido que tiene imagen ofrece «Abrir imagen», que le pide a qdd
// abrirla con el visor del sistema. El panel no lee el archivo ni arma rutas: solo nombra el flujo y el nodo.

const PANEL = {
  plugin: 'qdd-tareas',
  component: 'Pane',
  requestId: 'qdd-flujos',
  viewport: { columns: 160, rows: 40 },
  props: { title: 'Flujos', isFocused: true, bodyColumns: 60, placement: 'dock', scroll: { offset: 0, bodyRows: 30 }, viewportRows: 40 },
} as const

const dibujo = {
  id: 'pago',
  nombre: 'Cómo se cobra',
  lineas: ['┌────────┐', '│ Inicio │', '│ 📷 inicio.png │', '└────────┘', '( Fin )'],
  nodos: [
    { id: 'inicio', tipo: 'paso', nombre: 'Inicio', siguen: ['fin'], imagen: 'inicio.png' },
    { id: 'fin', tipo: 'resultado', nombre: 'Fin' },
  ],
  por_enviar: [],
  puede_deshacer: false,
}

function preparar(on, llamadas: string[][]) {
  mock.clock(on)
  mock.env(on, {})
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-1' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('process.run', ($, e) => {
    llamadas.push([...e.argv])
    if (e.argv.includes('binario')) return { value: { exitCode: 1, stdout: '', stderr: '' } }
    if (e.argv.includes('panel')) return { value: { exitCode: 0, stdout: JSON.stringify({ formato: 1, carpeta: '/work', acciones: [], herramientas: [], flujos: [{ id: 'pago', nombre: 'Cómo se cobra', nodos: 2, huella: 'h1' }] }), stderr: '' } }
    if (e.argv[1] === 'flujo' && e.argv[2] === 'ver') return { value: { exitCode: 0, stdout: JSON.stringify(dibujo), stderr: '' } }
    return { value: { exitCode: 0, stdout: '', stderr: '' } }
  })
}

const esperar = () => new Promise((res) => setTimeout(res, 20))

test('un nodo con imagen ofrece abrirla, y uno sin imagen no', async ($, on) => {
  const llamadas: string[][] = []
  preparar(on, llamadas)
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  const ui = await $.ui.mount({ ...PANEL, surface: 'terminal' })
  await esperar()
  await ui.press({ key: 'fl-n-inicio' })
  await esperar()
  await ui.press({ key: 'fl-abrir-imagen' })
  await esperar()
  expect(llamadas.filter((a) => a[1] === 'flujo' && a[2] === 'imagen')).toEqual([['qdd', 'flujo', 'imagen', '--abrir', '--', 'pago', 'inicio']])

  await ui.press({ key: 'fl-n-fin' })
  await esperar()
  expect(await ui.find({ key: 'fl-abrir-imagen' })).toBeUndefined()
})
