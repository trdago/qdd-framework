import { expect, mock, test } from 'claude-code/testing'

// FND-350: Claude Code 2.1.337 rechaza $.env.get cuando no hay quien lo permita (el ambiente de una prueba que ya
// terminó). Un rechazo ahí no puede tumbar el panel: sin QDD_BIN se sigue con la ruta del binario.
test('si leer QDD_BIN falla, el panel sigue con qdd', async ($, on) => {
  const llamadas: string[][] = []
  mock.clock(on)
  on('env.get', () => {
    throw new Error('refused')
  })
  on('session.start', () => ({ cwd: '/work' }))
  on('session.id', () => ({ value: 'sesion-1' }))
  on('command.register', () => ({ value: undefined }))
  on('ui.open', () => ({ value: { isPlaced: true } }))
  on('process.run', ($, e) => {
    llamadas.push([...e.argv])
    return { value: { exitCode: 0, stdout: JSON.stringify({ formato: 1, estado: null, motivo: 'x', acciones: [] }), stderr: '' } }
  })
  await $.session.start({ surface: 'terminal', isInteractive: true, cwd: '/work' })
  await new Promise((res) => setTimeout(res, 50))
  expect(llamadas.some((a) => a[0] === 'qdd' && a.includes('panel'))).toBe(true)
})
