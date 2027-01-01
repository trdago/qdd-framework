// Mod de Claude Code con las tareas en curso del proyecto (QDD, RFC 0006 §3.4.1, §3.7, §3.9 y §3.10; blueprint
// consola-claude-code). Dibuja el panel liviano: una línea de resumen en color, la tabla de las 4 tareas pendientes más
// nuevas con «✓» y «Quitar» y, separadas por una línea fina, «▶ Para ti» (los comandos que la IA dejó para la
// persona y sus preguntas, issue #149), ❌ Fallas y la fila de Acciones (FND-090). Del proyecto se ve solo el nombre de la carpeta. La confirmación
// y el resultado de un botón van en su misma sección. Cada pedido se ve en su estado: pendiente (botón con su
// tecla), en espera de otro, ejecutando o hecho (en gris, sin botón: FND-070, FND-080), «todavía no» (pendiente, con
// su aviso en gris: FND-082) y con falla (en rojo, con «↻ Reintentar»). La lógica vive en la CLI: el mod recibe de 'qdd consola seguir' lo mismo que da 'qdd consola panel --json' (sin ese flujo, lo lee cada INTERVALO_MS) y solo dibuja; una
// acción se pide con 'qdd consola accion <id>', que qdd vuelve a comprobar. Lo que escribe pasa antes por «s  Sí».
// Sin qdd, con un qdd antiguo o sin .qdd/project/estado.yaml, el panel dice cómo crearlo y el resto de la consola
// sigue igual. QDD_BIN apunta a otro binario de qdd (p. ej. uno de prueba).

import * as asistente from './asistente.js'

const PANE = 'qdd-tareas'
const TITULO = 'Tareas'
const INTERVALO_MS = 2000
// BOTONES_FILA: lo que ocupan «✓» y «Quitar» al final de la fila, con su separación.
const BOTONES_FILA = 10
const TOPE_MS = 3000
// TOPE_CUADROS_MS es lo más que un efecto deja un hueco en blanco: en Linux un lote de 21 celdas tarda 7 ms, en Windows al
// menos 200 ms; lo que tarda más se corta y se dibuja sin efecto (MEJ-017).
const TOPE_CUADROS_MS = 250
// PRESUPUESTO_MS es lo más que un mensaje de la persona o el inicio de una sesión esperan a qdd (MEJ-015): lo que tarde más
// sigue en segundo plano. Directo, qdd tarda de 50 a 400 ms en Windows (issue 109), así que en un equipo cargado lo normal
// aún llega a tiempo y la línea de CCC-C30 viaja con su mensaje.
const PRESUPUESTO_MS = 400
const TOPE_ACCION_MS = 60000
const TOPE_AUDITAR_MS = 600000
const LINEAS_RESULTADO = 4
// OPCIONALES son los tipos de acción opcionales que este panel dibuja; qdd los ofrece solo si se piden (FND-092).
// «herramientas» y «mejoras» piden esos datos en el mismo JSON, sin un proceso propio para leerlos (MEJ-020).
// VERSION_DEL_PANEL la cambia el instalador por la versión de qdd que lo instala (FND-236): Claude Code lee este archivo
// al abrir la consola, así que una abierta antes de actualizar sigue con el anterior. El panel la manda como
// «panel:<versión>» y qdd avisa que hay que reiniciar la consola; un qdd anterior ignora lo que no conoce en --con.
const VERSION_DEL_PANEL = "__QDD_VERSION__"
const OPCIONALES = ['atender', 'herramientas', 'mejoras', 'flujos', 'esperas_persona', 'pregunta', 'otros', 'panel:' + VERSION_DEL_PANEL]
// Tarea en curso (RFC 0006 §3.13, blueprint estado-por-tareas): el ● late con un tic local de LATIDO_MS (cambia de
// fase cada 2 tics, 1 s) y destella un tic con el color de acento en cada pulso. Los pulsos del agente van a la CLI
// como mucho cada PULSO_MIN_MS.
const LATIDO_MS = 500
const PULSO_MIN_MS = 5000
// Mientras una herramienta sigue corriendo (un render, una prueba larga), la tarea late cada LATIDO_EN_VUELO_MS: un
// minuto, menos que los 2 en que se apaga sola (FND-344, MEJ-122).
const LATIDO_EN_VUELO_MS = 60_000
// Los colores de la marca (qdd-movile/docs/marca/tokens.json, Gruvbox Material): el ámbar es lo que espera a la persona;
// el texto normal queda en el color de la terminal.
// trazo (grey1, el borde de campo) y secundario (grey2) apagan lo que acompaña: bordes, flechas y descripciones.
const COLOR = { espera: '#d8a657', enCurso: '#7daea3', bien: '#a9b665', falla: '#ea6962', texto: '#d4be98', sobreMarca: '#282828', trazo: '#928374', secundario: '#a89984' }
const ACENTO = COLOR.enCurso

// ── Materializar (pedido del usuario, 2026-11-01) ──────────────────────────────────────────────────────────────────
// Lo que cambia aparece como las ventanas del usuario (hypr-materialize): caracteres en el acento, bloques que se
// afinan y el texto nítido; lo que se va, al revés. Solo lo mínimo que cambió (una celda, un nombre, una tarjeta), y
// solo con los efectos encendidos ('qdd consola efectos'). qdd calcula los cuadros una vez por cambio ('qdd consola
// materializar'); el elemento Client del panel (materializar.js) solo los reproduce. Sin Client (otra superficie) o
// sin cuadros, se dibuja lo de siempre.
const vistos = new Map() // clave → huella de lo último dibujado
const cuadrosPorPedir = [] // lo que pidió el dibujo en curso
const animaciones = new Map() // clave → { huella, n, cuadros, ms, fallo } (lo que se materializa)
const fantasmas = new Map() // clave → { lineas, n, cuadros, ms, fallo } (un pedido que se va)
const tarjetasVistas = new Map() // id de pedido → sus líneas, para que al irse se vaya materializando
// TOPE_VISTOS: celdas de tareas que ya no existen. Al llegar se olvida todo: lo peor es materializar otra vez lo visible.
const TOPE_VISTOS = 2000
let Client = null
// CON_CLIENT: las superficies que dibujan Client. La tabla de las demás (vscode, mobile) también trae el nombre, pero
// dibuja un fragmento: ahí la fila se quedaba en blanco (FND-272).
const CON_CLIENT = new Set(['terminal', 'desktop'])
let contador = 0

function conEfectos() {
  return Boolean(Client && datos?.efectos?.activo)
}

// materializa: plano, o su materialización si cambió lo que muestra (huella). La primera vez que el panel dibuja algo
// también se materializa: el panel aparece como una ventana.
function materializa($, Text, clave, lineas, plano, huella = JSON.stringify(lineas)) {
  const antes = vistos.get(clave)
  vistos.set(clave, huella)
  if (!conEfectos()) return plano
  const a = animaciones.get(clave)
  if (a && a.huella === huella) return a.fallo ? plano : a.cuadros ? reproductor(clave, a) : enBlanco(Text, clave, lineas)
  if (antes === huella) return plano
  const nueva = { huella, n: ++contador }
  animaciones.set(clave, nueva)
  pedirCuadros($, nueva, lineas, true)
  return enBlanco(Text, clave, lineas)
}

function reproductor(clave, a) {
  return Client({ key: 'mat-' + clave + '-' + a.n, module: './materializar.js', props: { cuadros: a.cuadros, ms: a.ms, clave } })
}

// enBlanco ocupa lo mismo que el texto mientras llegan los cuadros (hasta TOPE_CUADROS_MS): nada se mueve de lugar.
function enBlanco(Text, clave, lineas) {
  const blanco = (t) => [...t].map((c) => (c === '\uFE0F' ? '' : c.codePointAt(0) >= 0x1f000 || /[\u2300-\u27bf\u2b00-\u2bff]/.test(c) ? '  ' : ' ')).join('')
  return Text({ key: 'blanco-' + clave, children: [lineas.map((l) => l.map((x) => blanco(x.texto)).join('')).join('\n')] })
}

// pedirCuadros junta lo que pide un mismo dibujo y lo manda en un solo proceso, al terminar de dibujar (MEJ-017: abrir
// el panel lanzaba uno por celda).
function pedirCuadros($, anim, lineas, abrir) {
  cuadrosPorPedir.push({ anim, pedido: { lineas, abrir, semilla: anim.n, acento: datos?.efectos?.acento || ACENTO } })
  if (cuadrosPorPedir.length === 1) Promise.resolve().then(() => vaciarCuadros($))
}

async function vaciarCuadros($) {
  const pendientes = cuadrosPorPedir.splice(0)
  const lote = await loteDeCuadros($, pendientes.map((p) => p.pedido))
  pendientes.forEach(({ anim }, i) => {
    const j = lote[i]
    anim.cuadros = caben(j?.cuadros) ? j.cuadros : null
    anim.ms = j?.cuadro_ms || 40
    anim.fallo = !anim.cuadros
  })
  $.ui.invalidate('ui.render')
}

// TOPE_PROPS_CLIENT: Claude Code no dibuja un panel cuyo Client lleve más de 100.000 caracteres en sus props (FND-400);
// se deja margen para la clave y el resto de las props. Unos cuadros que no caben se dibujan planos.
const TOPE_PROPS_CLIENT = 90000

function caben(cuadros) {
  if (!Array.isArray(cuadros) || cuadros.length === 0) return false
  return JSON.stringify(cuadros).length <= TOPE_PROPS_CLIENT
}

// loteDeCuadros: sin respuesta (o de un qdd que no conoce el lote), ningún cuadro: se dibuja lo de siempre.
async function loteDeCuadros($, pedidos) {
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'consola', 'materializar'], { stdin: JSON.stringify({ lote: pedidos }), timeoutMs: TOPE_CUADROS_MS })
    if (r.exitCode !== 0) return []
    return JSON.parse(r.stdout).lote || []
  } catch {
    return []
  }
}

// seVan: los pedidos que estaban y ya no están se van materializando al revés (0,4 s), en el lugar del final.
function seVan($, Text, ids) {
  for (const [id, lineas] of tarjetasVistas) {
    if (ids.has(id)) continue
    tarjetasVistas.delete(id)
    if (!conEfectos()) continue
    const g = { lineas, n: ++contador }
    fantasmas.set('g:' + id, g)
    pedirCuadros($, g, lineas, false)
  }
  for (const [clave, g] of fantasmas) if (g.fallo) fantasmas.delete(clave)
  return [...fantasmas].map(([clave, g]) => (g.cuadros ? reproductor(clave, g) : enBlanco(Text, clave, g.lineas))).filter(Boolean)
}

// lineasDeTarjeta: lo que se ve de un pedido, como líneas para materializar.
function lineasDeTarjeta(a) {
  const s = estadoDe(a)
  const marca = { espera: '◌', ejecutando: '⟳', hecho: '✓', fallo: '✗', armado: '◷' }[s.estado]
  const cabeza = marca ? [{ texto: marca + '  ' + a.etiqueta, tenue: s.estado !== 'fallo', color: s.estado === 'fallo' ? COLOR.falla : undefined }] : [{ texto: a.tecla + '  ' + a.etiqueta, negrita: true }]
  return [cabeza, [{ texto: '   $ ' + primeraLinea(a.detalle), tenue: true }]]
}

let datos = null // { estado, motivo, acciones }
let falla = ''
let firma = ''
let confirmando = null // la acción que espera el segundo paso
let resultado = null // { titulo, ok, texto, zona }
let ocupado = false
// Revisión de lo que espera a la persona (tecla l): cuándo se mandó la última, para que dos l seguidas manden una sola.
let revisionEnviada = -Infinity
const REVISION_CADA_MS = 60_000
// Botón 📷 (pedido de la persona, 2026-11-07): fotoHay es lo que dijo «qdd foto --hay» (si, no, no_se; null con un qdd que
// no lo conoce) y fotoAviso, cómo terminó el último 📷, que se borra solo a las FOTO_AVISO_LECTURAS lecturas.
let fotoHay = null
let fotoAviso = null
const FOTO_AVISO_LECTURAS = 5
const TOPE_FOTO_MS = 15000
let iniciado = false // ya pasó la primera lectura de session.start
// CODIGO_TODAVIA_NO es la salida de un pedido cuya condición aún no se cumple (qdd: consola.CodigoTodaviaNo).
const CODIGO_TODAVIA_NO = 75
const pedidosVistos = new Set() // ids de los pedidos que ya abrieron el panel
// locales: lo que el panel ya sabe de un pedido antes que qdd (o con un qdd anterior a 2.6.2, que no guarda el
// estado): id → { estado, fin }. Así un pedido aceptado nunca vuelve a ofrecerse.
const locales = new Map()
let tic = 0 // tics del latido; la fase cambia cada 2
let rutaDirecta = null // promesa con la ruta del binario (binario)
let enFlujo = false // hay un 'qdd consola seguir' abierto
let sinFlujo = false // este qdd no lo trae: se lee como siempre
let contextoAtrasado = '' // lo que 'consola ciclo' entregó cuando su mensaje ya se había ido
let releyendo = false // hay una lectura de leerSinSolapar en curso
let releerOtra = false // algo cambió mientras se leía: hace falta una más
let flujoProbado = false // ya entregó una línea: si se corta, se vuelve a abrir
let lineasDelFlujo = 0 // para que una lectura lenta no pise algo más nuevo
let lecturasPedidas = 0 // para que una respuesta vieja no pise a una lectura más nueva
const destellos = {} // id → tics de destello que quedan
const pulsos = {} // id → último pulso visto en el JSON
let ultimoEnvio = -Infinity // cuándo se envió el último pulso a la CLI
let enVuelo = 0 // herramientas que todavía corren

// binario: QDD_BIN manda; si no, la ruta real del binario, para no pasar por el envoltorio de Node (y en Windows, por cmd)
// en cada llamada. Un qdd sin 'consola binario' sigue con 'qdd'. Si leer QDD_BIN se rechaza (Claude Code 2.1.337 lo
// rechaza sin quien lo permita), es como no tenerla (FND-350).
async function binario($) {
  const propio = await $.env.get('QDD_BIN').catch(() => '')
  if (propio) return propio
  rutaDirecta ??= resolverBinario($)
  return rutaDirecta
}

async function resolverBinario($) {
  try {
    const r = await $.process.run(['qdd', 'consola', 'binario'], { timeoutMs: TOPE_MS })
    const ruta = (r.stdout || '').trim()
    if (r.exitCode === 0 && /^(\/|[A-Za-z]:\\)[^\n]*$/.test(ruta)) return ruta
  } catch (err) {
    $.ui.log('no se resolvió el binario de qdd: ' + String(err?.message ?? err))
  }
  return 'qdd'
}

// Flujo (RFC 0016, MEJ-020): un solo proceso, 'qdd consola seguir', trae cada cambio del panel; mientras esté abierto no
// se lanza un proceso por lectura. Si se corta (qdd se actualizó, por ejemplo), el panel vuelve a leer, pregunta de nuevo
// la ruta del binario y lo abre otra vez. Un qdd que no lo trae no entrega ni una línea y sigue leyendo como siempre.
function abrirFlujo($) {
  if (enFlujo || sinFlujo) return
  enFlujo = true
  seguirFlujo($)
    .catch((err) => {
      sinFlujo = !flujoProbado
      $.ui.log('se cortó el flujo del panel: ' + String(err?.message ?? err))
    })
    .finally(() => {
      enFlujo = false
      rutaDirecta = null
      telefono.enFlujo = false
    })
}

async function seguirFlujo($) {
  const bin = await binario($)
  const mia = await sesionPropia($)
  const con = [...OPCIONALES, ...(mia ? ['telefono:' + mia] : [])]
  const stream = $.process.spawn({ argv: [bin, 'consola', 'seguir', '--con', con.join(',')] })
  let resto = ''
  for await (const trozo of stream) {
    if (trozo.stream === 'stderr') continue
    const lineas = (resto + trozo.text).split('\n')
    resto = lineas.pop()
    for (const linea of lineas) {
      if (linea) await lineaDelFlujo($, linea)
    }
  }
  sinFlujo = !flujoProbado
}

async function lineaDelFlujo($, linea) {
  const nuevo = JSON.parse(linea)
  flujoProbado = true
  // Sin esperar: darle el mensaje a la IA puede tardar, y el panel debe seguir recibiendo sus líneas.
  if (nuevo.telefono_entregar) {
    entregarDelFlujo($, nuevo.telefono_entregar).catch((err) => $.ui.log('qdd: no se entregó lo del teléfono: ' + String(err?.message ?? err), { to: 'debug' }))
    return
  }
  lineasDelFlujo += 1
  await aplicar($, nuevo, '')
}

// leer pide el panel a la CLI y redibuja solo si cambió.
async function leer($) {
  const bin = await binario($)
  const lineasAntes = lineasDelFlujo
  const esta = ++lecturasPedidas
  let nuevo = null
  let motivo = ''
  try {
    let r = await $.process.run([bin, 'consola', 'panel', '--json', '--con', OPCIONALES.join(',')], { timeoutMs: TOPE_MS })
    // Un qdd anterior a --con no lo conoce: se lee sin los opcionales.
    if (r.exitCode !== 0 && /unknown flag/.test(r.stderr || '')) r = await $.process.run([bin, 'consola', 'panel', '--json'], { timeoutMs: TOPE_MS })
    motivo = r.exitCode === 0 ? '' : (r.stderr || '').trim() || 'esta versión de qdd no trae «qdd consola panel»: actualiza qdd'
    nuevo = r.exitCode === 0 ? JSON.parse(r.stdout) : null
  } catch (err) {
    motivo = 'no se pudo ejecutar ' + bin + ': ' + String(err?.message ?? err)
    rutaDirecta = null
  }
  // Mientras se leía llegó algo del flujo o se pidió otra lectura: son más nuevos que esta.
  if (lineasDelFlujo !== lineasAntes || esta !== lecturasPedidas) return avisar($)
  await aplicar($, nuevo, motivo)
}

// aplicar redibuja solo si cambió, venga de una lectura o del flujo.
async function aplicar($, nuevo, motivo) {
  const huella = JSON.stringify([nuevo, motivo])
  if (huella === firma) return avisar($)
  firma = huella
  datos = nuevo
  falla = motivo
  await datosDeLaLinea($, nuevo)
  // Lo aceptado que qdd ya anotó (ejecutando, hecho o con falla) deja de ser local.
  for (const a of nuevo?.acciones || []) if (locales.has(a.id) && a.estado && a.estado !== 'pendiente') locales.delete(a.id)
  podar(nuevo)
  verPulsos()
  $.ui.invalidate('ui.render')
  await abrirSiLlegaUnPedido($)
  await avisar($)
}

// podar: lo que ya no está en el panel no se sigue recordando (MEJ-014). Una lectura que falló no dice que algo se haya ido.
function podar(nuevo) {
  if (!nuevo) return
  const acciones = new Set((nuevo.acciones || []).map((a) => a.id))
  const frentes = new Set((nuevo.estado?.frentes || []).map((f) => f.id))
  for (const id of pedidosVistos) if (!acciones.has(id)) pedidosVistos.delete(id)
  for (const id of teclasConfirmadas.keys()) if (!acciones.has(id)) teclasConfirmadas.delete(id)
  for (const id of locales.keys()) if (!acciones.has(id)) locales.delete(id)
  for (const id of Object.keys(pulsos)) if (!frentes.has(id)) delete pulsos[id]
  for (const id of Object.keys(destellos)) if (!frentes.has(id)) delete destellos[id]
  if (vistos.size < TOPE_VISTOS) return
  vistos.clear()
  animaciones.clear()
}

// datosDeLaLinea toma lo que viaja en el JSON del panel. Un qdd que no lo trae sigue con sus lecturas propias (MEJ-020).
async function datosDeLaLinea($, nuevo) {
  mejoras.toca = typeof nuevo?.mejoras_toca === 'boolean' ? nuevo.mejoras_toca : null
  if (nuevo?.telefono_en_flujo) {
    telefono.enFlujo = true
    telefono.latio = true
  }
  herramientasEnPanel = Array.isArray(nuevo?.herramientas)
  if (herramientasEnPanel) await aplicarHerramientas($, nuevo.herramientas)
  conoceFlujos = Array.isArray(nuevo?.flujos)
  await aplicarFlujos($, conoceFlujos ? nuevo.flujos : [])
}

// ── Flujos (RFC 0012, ampliación) ──────────────────────────────────────────────────────────────────────────────────
// Todos los flujos van en una sola pestaña, «Flujos» (pedido de la persona, 2026-11-07: con 20 flujos de prueba, una
// pestaña por flujo era inmanejable, y cerrarlas también). Arriba, un mapa de todos con sus pruebas; al elegir uno se
// dibuja, y ‹ › pasan al anterior y al siguiente. qdd lo dibuja para el ancho de la pestaña ('qdd flujo ver') solo
// cuando el flujo o el ancho cambian; el panel muestra las líneas, y materializa solo las que no estaban.
const PANE_FLUJOS = 'qdd-flujos'
const TITULO_FLUJOS = 'Flujos'
const PANE_FLUJO = 'qdd-flujo-' // la pestaña de un flujo de las versiones anteriores: se cierra sola
let flujos = []
let flujoActual = '' // el flujo que se dibuja; '' muestra el mapa
let pestanasViejasCerradas = false
let conoceFlujos = false // un qdd sin flujos no los trae: no se ofrece crear uno
let flujosLeidos = false // la primera lista no abre nada: lo que ya estaba no le quita lugar a la conversación
const dibujos = new Map() // id → { huella, ancho, lineas, nombre, descripcion, aviso }
const dibujandoFlujo = new Set() // id|huella|ancho que ya se pidió

async function aplicarFlujos($, lista) {
  const antes = flujos
  flujos = lista
  const cambiados = flujosLeidos ? lista.filter((f) => antes.find((x) => x.id === f.id)?.huella !== f.huella) : []
  flujosLeidos = true
  await cerrarPestanasViejas($, lista)
  for (const f of antes) {
    if (lista.some((x) => x.id === f.id)) continue
    dibujos.delete(f.id)
    ediciones.delete(f.id)
    if (flujoActual === f.id) flujoActual = ''
  }
  if (cambiados.length === 0) return
  flujoActual = cambiados.at(-1).id
  await abrirPestanaFlujos($)
}

// cerrarPestanasViejas: una versión anterior abría una pestaña por flujo; se cierran una vez, al leer la lista.
async function cerrarPestanasViejas($, lista) {
  if (pestanasViejasCerradas) return
  pestanasViejasCerradas = true
  for (const f of lista) await $.ui.close({ id: PANE_FLUJO + f.id }).catch(() => {})
}

async function abrirFlujos($) {
  if (flujos.length === 0) return abrirFlujoNuevo($, PANE)
  await abrirPestanaFlujos($)
}

// ── Flujos a pantalla completa (pedido de la persona, 2026-11-08) ──────────────────────────────────────────────────
// «Cuando estamos en modo flujo debería iniciar de forma expandida usando toda la pantalla». Con la terminal en pantalla
// completa (el panel al lado del chat), abrir Flujos le pide al motor todo el ancho; es un pedido, no una orden: el ancho
// que la persona arrastró gana. ⤡ (z) la deja al lado del chat y ⤢ la vuelve a expandir; ← Tareas (t) vuelve al
// tablero con el reparto de siempre, porque cada apertura sin columns lo restituye.
const pantalla = { columnas: 0, completa: false }
let flujosAnchos = true

function anchoDeFlujos() {
  if (!flujosAnchos || !pantalla.completa || pantalla.columnas <= 0) return {}
  return { columns: pantalla.columnas }
}

async function abrirPestanaFlujos($, extra = {}) {
  await $.ui.open({ id: PANE_FLUJOS, title: TITULO_FLUJOS, ...anchoDeFlujos(), ...extra })
}

function controlesDePestana($, Button) {
  if (!pantalla.completa) return []
  return [
    Button({ key: 'fl-ancho', label: flujosAnchos ? 'z  ⤡ Al lado' : 'z  ⤢ Pantalla completa', hotkey: 'z', plain: true, onPress: () => alternarAncho($) }),
    Button({ key: 'fl-tareas', label: 't  ← Tareas', hotkey: 't', plain: true, onPress: () => $.ui.open({ id: PANE, title: TITULO, focus: true }) }),
  ]
}

async function alternarAncho($) {
  flujosAnchos = !flujosAnchos
  await abrirPestanaFlujos($, { focus: true })
  $.ui.invalidate('ui.render')
}

function irAFlujo($, id) {
  flujoActual = id
  $.ui.invalidate('ui.render')
}

// flujoElegido: con un solo flujo no hay mapa que elegir; con más, el que se eligió si sigue en la lista.
function flujoElegido() {
  if (flujos.length === 1) return flujos[0]
  return flujos.find((f) => f.id === flujoActual)
}

function pruebasDeFlujo(f) {
  const p = f.pruebas
  if (!p) return ''
  const partes = [['✓', p.pasa], ['✗', p.falla], ['☐', p.pendiente]].filter(([, n]) => n).map(([s, n]) => s + n)
  return partes.length ? ' · ' + partes.join(' ') : ''
}

function vistaFlujos($, Box, Text, Button, Input, Select, ancho) {
  if (flujos.length === 0) {
    return Box({
      flexDirection: 'column',
      children: [
        Text({ key: 'fl-sin', dimColor: true, wrap: 'wrap', children: ['Este proyecto todavía no tiene flujos.'] }),
        Button({ key: 'fl-nuevo', label: '+ Nuevo flujo', plain: true, onPress: () => abrirFlujoNuevo($, PANE_FLUJOS) }),
        ...formularioFlujoNuevo($, Box, Text, Button, Input, PANE_FLUJOS),
      ],
    })
  }
  const f = flujoElegido()
  if (!f) return mapaDeFlujos($, Box, Text, Button, Input)
  return Box({ flexDirection: 'column', children: [...barraDeFlujo($, Box, Text, Button, f), ...compartido(Box, Text, Button, $, f.id), dibujarFlujo($, Box, Text, Button, Input, Select, f.id, ancho)] })
}

// barraDeFlujo: la navegación entre flujos y, en la esquina, «Compartir» (RFC 0025, fase 3b).
function barraDeFlujo($, Box, Text, Button, f) {
  const s = edicionDe(f.id)
  const compartir = Button({ key: 'fl-compartir', label: s.compartiendo ? '↗ Compartiendo…' : 'c  ↗ Compartir', hotkey: 'c', plain: true, onPress: () => compartirFlujo($, f.id) })
  const navegacion = navegacionDeFlujos($, Box, Text, Button, f)
  const esquina = Box({ key: 'fl-esquina', flexDirection: 'row', columnGap: 2, children: [...controlesDePestana($, Button), compartir] })
  return [Box({ key: 'fl-barra', flexDirection: 'row', justifyContent: navegacion.length ? 'space-between' : 'flex-end', children: [...navegacion, esquina] })]
}

// compartirFlujo (pedido de la persona, 2026-11-08: «debería bastar con un click en una esquina que diga compartir para
// que genere el enlace»): qdd publica la página en el Worker de Cloudflare de la persona con el token del baúl (la
// primera vez en esta consola, el baúl pide su permiso en «Para ti») o, sin Cloudflare, escribe el archivo. El enlace
// lleva la llave de la invitación: se copia y se muestra aquí, nunca en el chat.
async function compartirFlujo($, id) {
  const s = edicionDe(id)
  if (s.compartiendo) return
  s.compartiendo = true
  s.compartido = null
  $.ui.invalidate('ui.render')
  try {
    const bin = await binario($)
    const mia = await sesionPropia($)
    const r = await $.process.run([bin, 'flujo', 'compartir', '--enlace', '--rol', 'cliente', '--json', ...(mia ? ['--sesion', mia] : []), '--', id], { timeoutMs: TOPE_COMPARTIR_MS })
    s.compartido = resultadoDeCompartir(r)
    if (s.compartido.enlace) s.compartido.copiado = await copiar($, s.compartido.enlace)
  } catch (err) {
    s.compartido = { error: String(err?.message ?? err) }
  } finally {
    s.compartiendo = false
    $.ui.invalidate('ui.render')
  }
}

const TOPE_COMPARTIR_MS = 120000

// resultadoDeCompartir lee la última línea JSON de qdd; sin ella, el error que dio.
function resultadoDeCompartir(r) {
  const linea = String(r.stdout || '').trim().split('\n').filter(Boolean).at(-1) || ''
  try {
    const x = JSON.parse(linea)
    if (x && typeof x === 'object') return x
  } catch {}
  return { error: sinMarcaDeQdd(r.stderr) || 'qdd no pudo compartir el flujo' }
}

async function copiar($, texto) {
  try {
    const r = await $.ui.copy({ text: texto })
    return r?.copied !== false
  } catch {
    return false
  }
}

// compartido: lo que dejó el último «Compartir» de este flujo, bajo la barra.
function compartido(Box, Text, Button, $, id) {
  const c = edicionDe(id).compartido
  if (!c) return []
  if (c.error) return [Text({ key: 'fl-compartido', color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + c.error] })]
  if (c.permiso) return [Text({ key: 'fl-compartido', color: COLOR.espera, wrap: 'wrap', children: ['🔑 ' + c.mensaje] })]
  if (!c.enlace) return [Text({ key: 'fl-compartido', wrap: 'wrap', children: ['Archivo: ' + c.archivo] }), Text({ key: 'fl-compartido-nota', dimColor: true, wrap: 'wrap', children: [c.mensaje] })]
  return [
    Text({ key: 'fl-compartido', color: COLOR.bien, wrap: 'wrap', children: [c.copiado ? '↗ Enlace copiado: pégalo en un correo o un chat' : '↗ Enlace listo: cópialo de aquí'] }),
    Text({ key: 'fl-enlace', wrap: 'wrap', children: [c.enlace] }),
    Box({ key: 'fl-compartido-acciones', flexDirection: 'row', columnGap: 2, children: [
      Button({ key: 'fl-copiar', label: 'Copiar de nuevo', plain: true, onPress: async () => { c.copiado = await copiar($, c.enlace); $.ui.invalidate('ui.render') } }),
      Text({ key: 'fl-compartido-nota', dimColor: true, wrap: 'wrap', children: [c.mensaje] }),
    ] }),
  ]
}

// mapaDeFlujos: cada flujo en una fila, con sus nodos, sus pruebas y lo que tiene por enviar; un clic lo abre.
function mapaDeFlujos($, Box, Text, Button, Input) {
  const filas = flujos.map((f, i) => {
    const tecla = i < 9 ? String(i + 1) : ''
    const detalle = f.problema ? ' · ⚠ ' + f.problema : ' · ' + f.nodos + ' nodos' + pruebasDeFlujo(f) + (f.por_enviar ? ' · ' + f.por_enviar + ' por enviar' : '')
    return Button({ key: 'fl-ir-' + f.id, label: (tecla ? tecla + '  ' : '   ') + f.nombre + detalle, ...(tecla ? { hotkey: tecla } : {}), plain: true, onPress: () => irAFlujo($, f.id) })
  })
  return Box({
    flexDirection: 'column',
    children: [
      Box({ key: 'fl-mapa-barra', flexDirection: 'row', justifyContent: 'space-between', children: [Text({ key: 'fl-mapa-titulo', weight: 'bold', children: [flujos.length + ' flujos · elige uno'] }), Box({ key: 'fl-esquina', flexDirection: 'row', columnGap: 2, children: controlesDePestana($, Button) })] }),
      Box({ key: 'fl-mapa-lista', flexDirection: 'column', marginTop: 1, children: filas }),
      Box({ key: 'fl-nuevo-fila', marginTop: 1, children: [Button({ key: 'fl-nuevo', label: '+ Nuevo flujo', plain: true, dimColor: true, onPress: () => abrirFlujoNuevo($, PANE_FLUJOS) })] }),
      ...formularioFlujoNuevo($, Box, Text, Button, Input, PANE_FLUJOS),
    ],
  })
}

// navegacionDeFlujos: dónde está entre todos, y cómo pasar al anterior, al siguiente o volver al mapa.
function navegacionDeFlujos($, Box, Text, Button, f) {
  if (flujos.length < 2) return []
  const i = flujos.findIndex((x) => x.id === f.id)
  const vecino = (paso) => flujos[(i + paso + flujos.length) % flujos.length].id
  return [
    Box({
      key: 'fl-navegar',
      flexDirection: 'row',
      flexWrap: 'wrap',
      columnGap: 2,
      children: [
        Button({ key: 'fl-mapa', label: 'w  ☰ Mapa', hotkey: 'w', plain: true, onPress: () => irAFlujo($, '') }),
        Button({ key: 'fl-anterior', label: 'p  ‹', hotkey: 'p', plain: true, onPress: () => irAFlujo($, vecino(-1)) }),
        Text({ key: 'fl-posicion', dimColor: true, children: [i + 1 + ' de ' + flujos.length] }),
        Button({ key: 'fl-siguiente', label: '›  n', hotkey: 'n', plain: true, onPress: () => irAFlujo($, vecino(1)) }),
      ],
    }),
  ]
}

// ── Niveles y grupos (#186, partes B y C) ─────────────────────────────────────────────────────────────────────────────
// Un flujo grande abre en el panorama: un grupo por caja, con sus hitos. 1, 2 y 3 cambian el nivel (panorama, camino
// principal, todo) y en el panorama cada grupo se abre solo. qdd pliega y dibuja; el panel solo pide la vista.
const FLUJO_GRANDE = 15
const NIVELES = [
  { nivel: 1, nombre: 'Panorama' },
  { nivel: 2, nombre: 'Camino' },
  { nivel: 3, nombre: 'Todo' },
]
const NOMBRE_DE_NIVEL = { 1: 'hito', 2: 'paso', 3: 'desvío' }

function nivelDe(f, s) {
  if (s.nivel) return s.nivel
  return f.nodos >= FLUJO_GRANDE ? 1 : 3
}

// slugDeGrupo es el mismo id que qdd le da al grupo (flujo.IDGrupo, sin «grupo-»).
const slugDeGrupo = (g) =>
  String(g)
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')

function argsDeVista(nivel, abiertos) {
  const detalle = conDetalle ? ['--detalle'] : []
  if (nivel >= 3) return detalle
  const abrir = nivel === 1 && abiertos.length ? ['--abrir', abiertos.join(',')] : []
  return ['--nivel', String(nivel), ...abrir, ...detalle]
}

// Solo títulos (pedido de la persona, 2026-11-08: «dentro de los nodos tiene que existir un título visible para
// guiarme […] debería estar solo el título primero y, si quiero ver el detalle, verlo»). qdd dibuja cada nodo con su
// título; h pide el dibujo con --detalle, que pone la descripción debajo del título, separada por una línea. La tarjeta
// del nodo elegido muestra siempre su descripción.
let conDetalle = false

function botonDeDetalle($, Button) {
  return Button({ key: 'fl-ver-detalle', label: conDetalle ? 'h  ▭ Solo títulos' : 'h  ☰ Ver detalle', hotkey: 'h', plain: true, onPress: () => alternarDetalle($) })
}

function alternarDetalle($) {
  conDetalle = !conDetalle
  $.ui.invalidate('ui.render')
}

function cambiarNivel($, s, nivel) {
  s.nivel = nivel
  $.ui.invalidate('ui.render')
}

function alternarGrupo($, s, grupo) {
  s.abiertos = s.abiertos.includes(grupo) ? s.abiertos.filter((g) => g !== grupo) : [...s.abiertos, grupo]
  $.ui.invalidate('ui.render')
}

// vistaDeNiveles: los botones de nivel, y en el panorama un botón por grupo para abrirlo o plegarlo.
function vistaDeNiveles($, Box, Button, f, s, d) {
  const grupos = d.grupos || []
  if (f.nodos < 8 && grupos.length === 0) return [Box({ key: 'fl-niveles', flexDirection: 'row', marginTop: 1, children: [botonDeDetalle($, Button)] })]
  const nivel = nivelDe(f, s)
  const botones = [
    ...NIVELES.map((n) =>
      Button({ key: 'fl-nivel-' + n.nivel, label: (n.nivel === nivel ? '● ' : '○ ') + n.nivel + ' ' + n.nombre, hotkey: String(n.nivel), plain: true, onPress: () => cambiarNivel($, s, n.nivel) }),
    ),
    botonDeDetalle($, Button),
  ]
  const filas = [Box({ key: 'fl-niveles', flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, marginTop: 1, children: botones })]
  if (nivel !== 1 || grupos.length === 0) return filas
  const deGrupos = grupos.map((g) =>
    Button({ key: 'fl-grupo-' + slugDeGrupo(g), label: (s.abiertos.includes(g) ? '▾ ' : '▸ ') + g, plain: true, dimColor: !s.abiertos.includes(g), onPress: () => alternarGrupo($, s, g) }),
  )
  return [...filas, Box({ key: 'fl-grupos', flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: deGrupos })]
}

async function pedirDibujo($, f, ancho, elegido, generacion, vista = []) {
  const pedido = [f.id, f.huella, ancho, elegido, generacion, vista.join(' ')].join('|')
  if (dibujandoFlujo.has(pedido)) return
  dibujandoFlujo.add(pedido)
  const previo = dibujos.get(f.id)
  const hecho = { huella: f.huella, ancho, elegido, generacion, vista: vista.join(' '), lineas: previo?.lineas || [], nodos: previo?.nodos || [], por_enviar: previo?.por_enviar || [], puede_deshacer: !!previo?.puede_deshacer, nombre: f.nombre, descripcion: '', aviso: '' }
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'flujo', 'ver', f.id, '--ancho', String(ancho), '--json', ...(elegido ? ['--elegido', elegido] : []), ...vista], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0) hecho.aviso = (r.stderr || '').trim() || 'qdd no pudo dibujar este flujo'
    if (r.exitCode === 0) Object.assign(hecho, JSON.parse(r.stdout))
  } catch (err) {
    hecho.aviso = String(err?.message ?? err)
  }
  dibujandoFlujo.delete(pedido)
  dibujos.set(f.id, hecho)
  $.ui.invalidate('ui.render')
  verTarjeta($, edicionDe(f.id), hecho)
}

// sinResaltar: elegir un nodo solo cambia sus bordes; no es un cambio del flujo, así que no se materializa.
const RESALTADO = { '┏': '┌', '┓': '┐', '┗': '└', '┛': '┘', '━': '─', '┃': '│', '▶': '(', '◀': ')' }
const sinResaltar = (linea) => linea.replace(/[┏┓┗┛━┃▶◀]/g, (c) => RESALTADO[c])

// filasDeFlujo: una línea repetida tiene clave propia, y una línea que solo cambió de lugar no vuelve a materializarse.
// Acciones sobre el nodo en el dibujo (pedido de la persona, 2026-11-08: «no me gusta tener que bajar hasta abajo para una
// acción al nodo … que fuera directa sobre el elemento para no perder el hilo»): qdd parte cada línea por nodo
// (segmentos), el nodo es un botón ahí donde se ve, y la tarjeta del elegido se abre justo debajo de su última línea.
function filasDeFlujo($, Box, Text, Button, Input, Select, id, s, d, ancho) {
  const vecesVista = new Map()
  const tarjetaEn = ultimaLineaDe(d, s.elegido)
  return d.lineas.flatMap((linea, i) => {
    const base = sinResaltar(linea)
    const vez = vecesVista.get(base) || 0
    vecesVista.set(base, vez + 1)
    const clave = 'fl:' + id + ':' + base + ':' + vez
    const plano = lineaPulsable($, Box, Text, Button, id, s, d, clave, linea, i)
    const fila = materializa($, Text, clave, [[{ texto: linea }]], plano, base)
    if (i !== tarjetaEn) return [fila]
    return [fila, tarjetaEnElDibujo($, Box, Text, Button, Input, Select, id, s, d, ancho)]
  })
}

// ultimaLineaDe: la última línea del dibujo con un tramo del nodo; -1 si qdd no entrega segmentos (uno anterior) o el
// nodo no se ve. Con -1, la tarjeta queda en la lista de nodos, como antes.
function ultimaLineaDe(d, nodo) {
  if (!nodo || !Array.isArray(d.segmentos)) return -1
  return d.segmentos.findLastIndex((fila) => (fila || []).some((seg) => seg.nodo === nodo))
}

// Peso visual (pedido de la persona, 2026-11-08: «le falta peso visual […] colores para marcar cosas, siempre respetando
// el branding»): qdd marca el rol de cada trozo de un nodo (titulo, detalle, estado, enlace; sin rol es borde). El título
// va en negrita, el borde y las flechas en el gris de la marca, y el nodo elegido entero en el acento. Solo cambia el
// color: las columnas son las de qdd. Un qdd sin roles dibuja como antes, para no apagar sus títulos.
function lineaPulsable($, Box, Text, Button, id, s, d, clave, linea, i) {
  const segmentos = d.segmentos?.[i]
  const marca = conRoles(d)
  if (!segmentos) return Text({ key: clave, color: marca ? COLOR.trazo : undefined, wrap: 'truncate-end', children: [linea] })
  const partes = tramosPorNodo(segmentos).map((tramo, j) => {
    const nodo = tramo[0].nodo
    if (!nodo) return Text({ key: clave + ':' + j, color: marca ? COLOR.trazo : undefined, wrap: 'truncate-end', children: [tramo[0].texto] })
    const label = tramo.map((seg) => seg.texto).join('')
    const onPress = () => pulsarEnDibujo($, id, s, d, nodo)
    if (!marca) return Button({ key: 'fl-dn:' + nodo + ':' + i, label, plain: true, onPress })
    const elegido = nodo === s.elegido
    const children = tramo.map((seg, k) => Text({ key: 'fl-dn:' + nodo + ':' + i + ':' + k, ...estiloDeTramo(seg.rol, seg.texto, elegido), children: [seg.texto] }))
    return Button({ key: 'fl-dn:' + nodo + ':' + i, label, plain: true, onPress, children })
  })
  return Box({ key: clave, flexDirection: 'row', children: partes })
}

const conRoles = (d) => Array.isArray(d.segmentos) && d.segmentos.some((fila) => (fila || []).some((seg) => seg.rol))

// tramosPorNodo junta los segmentos seguidos del mismo nodo: un nodo es un solo botón aunque su línea tenga varios roles.
function tramosPorNodo(segmentos) {
  const tramos = []
  for (const seg of segmentos) {
    const ultimo = tramos.at(-1)
    if (ultimo && seg.nodo && ultimo[0].nodo === seg.nodo) {
      ultimo.push(seg)
      continue
    }
    tramos.push([seg])
  }
  return tramos
}

function estiloDeTramo(rol, texto, elegido) {
  if (rol === 'titulo') return { weight: 'bold', color: elegido ? ACENTO : COLOR.texto }
  if (rol === 'detalle') return { color: COLOR.secundario }
  if (rol === 'estado') return { color: colorDeEstado(texto) }
  if (rol === 'enlace') return { italic: true, color: elegido ? ACENTO : COLOR.secundario }
  if (elegido) return { weight: 'bold', color: ACENTO }
  return { color: COLOR.trazo }
}

function colorDeEstado(texto) {
  if (texto.includes('❌')) return COLOR.falla
  if (texto.includes('⏳')) return COLOR.espera
  if (texto.includes('✅')) return COLOR.bien
  return COLOR.secundario
}

// pulsarEnDibujo: la caja de un grupo en el panorama lo abre o lo pliega; un nodo hace lo mismo que en la lista.
function pulsarEnDibujo($, id, s, d, nodo) {
  if (nodo.startsWith('grupo-')) {
    const grupo = (d.grupos || []).find((g) => 'grupo-' + slugDeGrupo(g) === nodo)
    if (grupo) alternarGrupo($, s, grupo)
    return
  }
  pulsarNodo($, id, s, d, d.nodos.find((n) => n.id === nodo) || { id: nodo })
}

function tarjetaEnElDibujo($, Box, Text, Button, Input, Select, id, s, d, ancho) {
  const n = d.nodos.find((x) => x.id === s.elegido)
  if (!n) return Box({ key: 'fl-ficha' })
  return Box({
    key: 'fl-ficha',
    flexDirection: 'column',
    paddingLeft: 2,
    marginBottom: 1,
    children: [...avisosDeEdicion(Text, s), ...fichaDeNodo($, Box, Text, Button, Input, Select, id, s, n, Math.max(10, ancho - 4))],
  })
}

const AVISO_DE_MODO = { mover: 'Elige el nodo después del que va.', flechas: 'Elige un nodo: un clic pone o quita la flecha (→).' }

function avisosDeEdicion(Text, s) {
  return [
    ...(AVISO_DE_MODO[s.modo] ? [Text({ key: 'fl-modo-aviso', color: COLOR.espera, wrap: 'wrap', children: [AVISO_DE_MODO[s.modo]] })] : []),
    ...(s.aviso ? [Text({ key: 'fl-edicion-aviso', color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + s.aviso] })] : []),
    ...(s.pista ? [Text({ key: 'fl-edicion-pista', color: COLOR.espera, wrap: 'wrap', children: [s.pista] })] : []),
  ]
}

function dibujarFlujo($, Box, Text, Button, Input, Select, id, ancho) {
  const f = flujos.find((x) => x.id === id)
  if (!f) return Text({ dimColor: true, wrap: 'wrap', children: ['Este flujo ya no está en el proyecto.'] })
  if (f.problema) return Text({ color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + f.problema] })
  const s = edicionDe(id)
  const d = dibujos.get(id)
  const vista = argsDeVista(nivelDe(f, s), s.abiertos)
  if (!d || d.huella !== f.huella || d.ancho !== ancho || (d.elegido || '') !== s.elegido || d.generacion !== s.generacion || d.vista !== vista.join(' ')) pedirDibujo($, f, ancho, s.elegido, s.generacion, vista)
  if (!d) return Text({ dimColor: true, children: ['Dibujando…'] })
  return Box({
    flexDirection: 'column',
    children: [
      Text({ key: 'fl-nombre', weight: 'bold', size: 'title', wrap: 'wrap', children: [d.nombre] }),
      ...(d.descripcion ? [Text({ key: 'fl-desc', dimColor: true, wrap: 'wrap', children: [d.descripcion] })] : []),
      ...(d.aviso ? [Text({ key: 'fl-aviso', color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + d.aviso] })] : []),
      ...vistaDeNiveles($, Box, Button, f, s, d),
      Box({ key: 'fl-dibujo', flexDirection: 'column', marginTop: 1, children: filasDeFlujo($, Box, Text, Button, Input, Select, id, s, d, ancho) }),
      ...preguntasDelFlujo($, Box, Text, Button, Input, id, s, d, ancho),
      ...nodosDelFlujo($, Box, Text, Button, Input, Select, id, s, d, ancho),
      ...pendientesDelFlujo($, Box, Text, Button, id, s, d, ancho),
      Box({ key: 'fl-nuevo-fila', marginTop: 1, children: [Button({ key: 'fl-nuevo', label: '+ Nuevo flujo', plain: true, dimColor: true, onPress: () => abrirFlujoNuevo($, PANE_FLUJOS) })] }),
      ...formularioFlujoNuevo($, Box, Text, Button, Input, PANE_FLUJOS),
    ],
  })
}

// ── Editar y comentar un flujo (RFC 0012, fases 2 y 3; sprint 6) ───────────────────────────────────────────────────────
// La persona elige un nodo con un clic y lo trabaja. qdd valida cada cambio y dice qué le llega a la IA; el panel solo
// arma el comando y muestra lo que qdd entrega. Una edición espera a «Enviar» o al próximo mensaje del chat, para no
// gastar un turno por cambio; un comentario y un «?» llaman a la IA en el acto, porque piden una respuesta.
const ediciones = new Map() // id → { elegido, modo, valores, aviso, ocupado, generacion }

function edicionDe(id) {
  if (!ediciones.has(id)) ediciones.set(id, { elegido: '', modo: '', valores: {}, aviso: '', pista: '', ocupado: false, generacion: 0, nivel: 0, abiertos: [] })
  return ediciones.get(id)
}

const sinMarcaDeQdd = (texto) => String(texto || '').trim().replace(/^\[!\]\s*/, '')

// correrFlujo corre una edición y vuelve a dibujar. Si qdd la rechaza, el formulario queda como estaba, con el porqué.
async function correrFlujo($, id, args, llamarALaIA = false) {
  const s = edicionDe(id)
  if (s.ocupado) return
  s.ocupado = true
  s.aviso = ''
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'flujo', ...args], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0) {
      s.aviso = sinMarcaDeQdd(r.stderr) || 'qdd no pudo hacer ese cambio'
      return
    }
    s.modo = ''
    s.valores = {}
    s.pista = ''
    if (llamarALaIA) await enviarFlujo($, bin, id)
  } catch (err) {
    s.aviso = String(err?.message ?? err)
  } finally {
    s.ocupado = false
    s.generacion++
    $.ui.invalidate('ui.render')
  }
}

// enviarFlujo reclama lo pendiente: qdd no lo entrega dos veces. Si la IA no pudo recibirlo, vuelve a quedar pendiente.
async function enviarFlujo($, bin, id) {
  const s = edicionDe(id)
  const r = await $.process.run([bin, 'flujo', 'enviar', '--json', '--', id], { timeoutMs: TOPE_MS })
  if (r.exitCode !== 0) {
    s.aviso = sinMarcaDeQdd(r.stderr) || 'qdd no pudo preparar el envío'
    return
  }
  const { mensaje, n } = JSON.parse(r.stdout)
  if (!n) return
  const motivo = await motivoDeRechazo($, mensaje)
  if (!motivo) return
  await $.process.run([bin, 'flujo', 'devolver', '--n', String(n), '--', id], { timeoutMs: TOPE_MS }).catch(() => {})
  s.aviso = 'La IA no lo recibió (' + motivo + '). Queda por enviar.'
}

async function enviarAhora($, id) {
  const s = edicionDe(id)
  if (s.ocupado) return
  s.ocupado = true
  s.aviso = ''
  try {
    await enviarFlujo($, await binario($), id)
  } catch (err) {
    s.aviso = String(err?.message ?? err)
  } finally {
    s.ocupado = false
    s.generacion++
    $.ui.invalidate('ui.render')
  }
}

// conTexto guarda lo que la persona escribió antes de mandarlo: si qdd lo rechaza, vuelve al campo (FND-184). Al
// guardarse, correrFlujo limpia los valores.
const conTexto = (s, campo, correr) => (v) => {
  s.valores[campo] = v
  return correr(v)
}

function cambiarModo($, id, s, modo, valores = {}) {
  s.modo = modo
  s.valores = valores
  s.aviso = ''
  s.pista = ''
  $.ui.invalidate('ui.render')
  if (CAMPO_DE_MODO[modo]) enfocarCampo($, PANE_FLUJOS, s, CAMPO_DE_MODO[modo])
}

// Sin esto lo que se escribe se va al chat: un clic en un botón no le da las teclas a la pestaña, y el campo necesitaría
// un segundo clic que nada avisa. Si el chat tiene texto, Claude Code no suelta las teclas, y entonces se le dice a la persona.
const CAMPO_DE_MODO = { comentar: 'fl-texto', item: 'fl-item-texto', preguntar: 'fl-pregunta', 'preguntar-flujo': 'fl-pregunta-flujo', despues: 'fl-nombre', rama: 'fl-nombre', editar: 'fl-nombre' }

async function enfocarCampo($, sitio, s, key) {
  const titulo = sitio === PANE ? TITULO : sitio === PANE_FLUJOS ? TITULO_FLUJOS : sitio
  const r = await $.ui
    .open({ id: sitio, title: titulo, focus: true })
    .then(() => $.ui.focus({ requestId: sitio, key }))
    .catch((err) => ({ deny: String(err?.message ?? err) }))
  if (!r?.deny) return
  s.pista = 'Haz clic en el campo para escribir aquí.'
  $.ui.invalidate('ui.render')
}

// pulsarNodo: el clic elige el nodo o, si se está moviendo o conectando, dice cuál es el otro.
function pulsarNodo($, id, s, d, n) {
  if (s.modo === 'mover' && n.id !== s.elegido) return correrFlujo($, id, ['mover', '--de', 'persona', '--despues-de', n.id, '--', id, s.elegido])
  if (s.modo === 'flechas' && n.id !== s.elegido) return correrFlujo($, id, [saleDe(d, s.elegido, n.id) ? 'desconectar' : 'conectar', '--de', 'persona', '--con', n.id, '--', id, s.elegido])
  s.elegido = s.elegido === n.id ? '' : n.id
  s.verTarjeta = !!s.elegido
  cambiarModo($, id, s, '')
}

// verTarjeta: al elegir un nodo, su tarjeta se trae a la vista apenas llega el dibujo que la tiene; si ya se ve, no se
// mueve nada (nearest).
function verTarjeta($, s, d) {
  if (!s.verTarjeta || d.elegido !== s.elegido || ultimaLineaDe(d, s.elegido) < 0) return
  s.verTarjeta = false
  Promise.resolve()
    .then(() => $.ui.scroll({ in: PANE_FLUJOS, to: { key: 'fl-ficha' }, block: 'nearest' }))
    .catch(() => {})
}

const saleDe = (d, desde, hacia) => (d.nodos.find((n) => n.id === desde)?.siguen || []).includes(hacia)

function acortar(texto, ancho) {
  const letras = [...texto]
  return letras.length <= ancho ? texto : letras.slice(0, Math.max(1, ancho - 1)).join('') + '…'
}

// envolver parte un texto por palabras: cada línea se materializa por su cuenta, y una palabra larga se corta.
function envolver(texto, ancho) {
  const lineas = []
  let actual = ''
  for (const palabra of texto.split(' ')) {
    const junto = actual ? actual + ' ' + palabra : palabra
    if ([...junto].length <= ancho) {
      actual = junto
      continue
    }
    if (actual) lineas.push(actual)
    actual = acortar(palabra, ancho)
  }
  if (actual) lineas.push(actual)
  return lineas
}

// preguntasDelFlujo: lo que la persona le preguntó al flujo completo y lo que la IA respondió, y el botón para preguntar.
function preguntasDelFlujo($, Box, Text, Button, Input, id, s, d, ancho) {
  const lista = d.comentarios || []
  const cancelar = Button({ key: 'fl-cancelar-pregunta', label: 'Cancelar', plain: true, dimColor: true, onPress: () => cambiarModo($, id, s, '') })
  const campo = s.modo === 'preguntar-flujo'
    ? [Input({ key: 'fl-pregunta-flujo', label: 'Pregunta sobre el flujo', placeholder: 'para qué sirve, qué significa una palabra', value: s.valores.pregunta, submitLabel: 'preguntar', onSubmit: conTexto(s, 'pregunta', (v) => correrFlujo($, id, ['preguntar', '--', id, v], true)) }), cancelar]
    : [Button({ key: 'fl-preguntar-flujo', label: 'Preguntar sobre el flujo', hotkey: 'i', plain: true, onPress: () => cambiarModo($, id, s, 'preguntar-flujo') })]
  return [Box({ key: 'fl-preguntas', flexDirection: 'column', marginTop: 1, children: [...hilo($, Text, id + ':', lista, ancho), ...campo] })]
}

// nodosDelFlujo: la lista de todos los nodos, para el teclado y para los que el nivel esconde. Si el nodo elegido se ve en
// el dibujo, su tarjeta está allá, junto a él, y aquí solo queda marcado.
function nodosDelFlujo($, Box, Text, Button, Input, Select, id, s, d, ancho) {
  if (d.nodos.length === 0) return []
  const enDibujo = ultimaLineaDe(d, s.elegido) >= 0
  if (enDibujo) {
    return [
      Box({ key: 'fl-nodos', marginTop: 1, children: [Text({ weight: 'semibold', dimColor: true, wrap: 'truncate-end', children: ['Todos los nodos · o tócalos en el dibujo'] })] }),
      ...d.nodos.flatMap((n) => filaDeNodo($, Box, Text, Button, Input, Select, id, s, d, n, ancho, false)),
    ]
  }
  return [
    Box({ key: 'fl-nodos', marginTop: 1, children: [Text({ weight: 'semibold', wrap: 'truncate-end', children: [AVISO_DE_MODO[s.modo] || 'Nodos · tócalos en el dibujo o elige uno aquí'] })] }),
    ...(s.aviso ? [Text({ key: 'fl-edicion-aviso', color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + s.aviso] })] : []),
    ...(s.pista ? [Text({ key: 'fl-edicion-pista', color: COLOR.espera, wrap: 'wrap', children: [s.pista] })] : []),
    ...d.nodos.flatMap((n) => filaDeNodo($, Box, Text, Button, Input, Select, id, s, d, n, ancho, true)),
  ]
}

function filaDeNodo($, Box, Text, Button, Input, Select, id, s, d, n, ancho, conTarjeta) {
  const abierto = s.elegido === n.id
  const comentarios = n.comentarios || []
  const marca = abierto ? '▾ ' : s.modo === 'flechas' && saleDe(d, s.elegido, n.id) ? '→ ' : '▸ '
  const notas = (comentarios.length ? ' · ' + comentarios.length + ' ✎' : '') + resumenDeItems(n.items || []) + tiempoDeNodo(d, n)
  const texto = acortar(n.nombre + notas, Math.max(1, ancho - 4))
  const clave = 'fl-n-' + n.id
  const boton = Button({ key: clave, label: marca + texto, plain: true, onPress: () => pulsarNodo($, id, s, d, n) })
  const fila = materializa($, Text, 'fln:' + id + ':' + n.id, [[{ texto: marca + texto }]], boton, n.nombre + notas)
  if (!abierto || !conTarjeta) return [fila]
  return [fila, Box({ key: 'fl-ficha', flexDirection: 'column', paddingLeft: 2, children: fichaDeNodo($, Box, Text, Button, Input, Select, id, s, n, Math.max(10, ancho - 4)) })]
}

// nivelDeNodo: el nivel que puso la persona o el calculado, y su grupo (#186).
function nivelDeNodo(Text, n, d) {
  const nivel = n.nivel || d.niveles?.[n.id]
  if (!nivel) return []
  const partes = ['Nivel ' + nivel + ' · ' + NOMBRE_DE_NIVEL[nivel] + (n.nivel ? '' : ' (calculado)')]
  if (n.grupo) partes.push('grupo ' + n.grupo)
  return [Text({ key: 'fl-n-nivel', dimColor: true, wrap: 'truncate-end', children: [partes.join(' · ')] })]
}

function fichaDeNodo($, Box, Text, Button, Input, Select, id, s, n, ancho) {
  const descripcion = n.descripcion ? [Text({ key: 'fl-n-desc', dimColor: true, wrap: 'wrap', children: [n.descripcion] })] : []
  const d = dibujos.get(id) || {}
  return [...descripcion, ...nivelDeNodo(Text, n, d), ...itemsDeNodo($, Box, Text, Button, id, n), ...historiasDeNodo(Box, Text, d, n), ...hiloDeNodo($, Text, id, n, ancho), ...accionesDeNodo($, Box, Text, Button, Input, Select, id, s, n)]
}

// historiasDeNodo: las historias de usuario que tocan el nodo (RFC 0025), con sus criterios, su origen y su tarea.
function historiasDeNodo(Box, Text, d, n) {
  return (d.historias || []).filter((h) => (h.nodos || []).includes(n.id)).map((h) => {
    const frase = [h.como && 'como ' + h.como, 'quiero ' + h.quiero, h.para && 'para ' + h.para].filter(Boolean).join(', ')
    const de = [h.origen, h.tarea && 'tarea ' + h.tarea].filter(Boolean).join(' · ')
    return Box({
      key: 'fl-historia-' + h.id,
      flexDirection: 'column',
      children: [
        Text({ key: 'fl-historia-t-' + h.id, wrap: 'wrap', children: ['📖 ' + h.id + ' · ' + frase] }),
        ...(h.criterios || []).map((c, i) => Text({ key: 'fl-historia-c-' + h.id + '-' + i, dimColor: true, wrap: 'wrap', children: ['  · ' + c] })),
        ...(de ? [Text({ key: 'fl-historia-de-' + h.id, dimColor: true, size: 'caption', wrap: 'truncate-end', children: ['  ' + de] })] : []),
      ],
    })
  })
}

// ── Ítems de un nodo (pedido de la persona, 2026-11-07) ───────────────────────────────────────────────────────────────
// Al probar con qdd-human son las pruebas del paso, cada una pendiente (☐), pasada (✓) o fallada (✗); en cualquier flujo,
// notas, características y funciones. Agregar uno es una edición más: espera a «Enviar» o al próximo mensaje.
const SIMBOLO_PRUEBA = { pendiente: '☐', pasa: '✓', falla: '✗' }
const TIPOS_DE_ITEM = [
  { value: 'prueba', label: 'prueba' },
  { value: 'nota', label: 'nota' },
  { value: 'caracteristica', label: 'característica' },
  { value: 'funcion', label: 'función' },
]

// resumenDeItems: cuántas pruebas pasan, fallan y faltan, y cuántos ítems más tiene, para la fila del nodo.
function resumenDeItems(items) {
  const pruebas = items.filter((it) => it.tipo === 'prueba')
  const cuenta = (estado) => pruebas.filter((it) => it.estado === estado).length
  const partes = [['✓', cuenta('pasa')], ['✗', cuenta('falla')], ['☐', cuenta('pendiente')]].filter(([, n]) => n).map(([s, n]) => s + n)
  const otros = items.length - pruebas.length
  return (partes.length ? ' · ' + partes.join(' ') : '') + (otros ? ' · ' + otros + ' 📝' : '')
}

function itemsDeNodo($, Box, Text, Button, id, n) {
  return (n.items || []).map((it) => {
    const prueba = it.tipo === 'prueba'
    const etiqueta = TIPOS_DE_ITEM.find((t) => t.value === it.tipo)?.label || it.tipo
    const texto = prueba ? SIMBOLO_PRUEBA[it.estado] + ' ' + it.texto : etiqueta + ': ' + it.texto
    const color = it.estado === 'falla' ? COLOR.falla : it.estado === 'pasa' ? COLOR.bien : undefined
    const marcar = (estado) => correrFlujo($, id, ['item', 'marcar', '--de', 'persona', '--evidencia', 'a mano', '--', id, n.id, it.id, estado])
    // MEJ-039: ↻ pide volver a correrla; llama a la IA en el acto, como un comentario, porque pide una respuesta.
    const probar = () => correrFlujo($, id, ['item', 'probar', '--de', 'persona', '--', id, n.id, it.id], true)
    const compartida = it.visible === 'compartida'
    const compartir = () => correrFlujo($, id, ['item', 'compartir', '--de', 'persona', ...(compartida ? ['--interna'] : []), '--', id, n.id, it.id])
    const botones = [
      ...(prueba ? [] : [Button({ key: 'fl-item-ver-' + it.id, label: compartida ? 'la ve el cliente' : 'interna', plain: true, dimColor: !compartida, onPress: compartir })]),
      ...(prueba ? [Button({ key: 'fl-item-pasa-' + it.id, label: '✓', plain: true, onPress: () => marcar('pasa') }), Button({ key: 'fl-item-falla-' + it.id, label: '✗', plain: true, onPress: () => marcar('falla') }), Button({ key: 'fl-item-probar-' + it.id, label: '↻', plain: true, onPress: probar })] : []),
      ...(prueba && evidenciaEsRuta(it.evidencia) ? [Button({ key: 'fl-item-evidencia-' + it.id, label: '📷', plain: true, onPress: () => correrFlujo($, id, ['item', 'evidencia', '--abrir', '--', id, n.id, it.id]) })] : []),
      Button({ key: 'fl-item-quitar-' + it.id, label: '−', plain: true, dimColor: true, onPress: () => correrFlujo($, id, ['item', 'quitar', '--de', 'persona', '--', id, n.id, it.id]) }),
    ]
    const evidencia = it.evidencia || (it.inicio && it.fin) ? [Text({ key: 'fl-item-ev-' + it.id, dimColor: true, size: 'caption', wrap: 'truncate-end', children: ['  ' + corridaDe(it)] })] : []
    return Box({
      key: 'fl-item-' + it.id,
      flexDirection: 'column',
      children: [Box({ key: 'fl-item-fila-' + it.id, flexDirection: 'row', columnGap: 1, children: [Text({ key: 'fl-item-t-' + it.id, color, wrap: 'wrap', children: [texto] }), ...botones] }), ...evidencia],
    })
  })
}

// MEJ-040: la evidencia que cita una carpeta o un archivo del proyecto (la del run de qdd-human) se abre con 📷; «a mano»
// o un commit no. qdd flujo item evidencia --abrir revisa que exista y no salga del proyecto.
function evidenciaEsRuta(ev) {
  return typeof ev === 'string' && ev.includes('/') && !/\s/.test(ev) && !ev.startsWith('/') && !ev.split('/').includes('..')
}

// corridaDe: la evidencia de la marca; en una prueba pendiente que ya corrió, es su última corrida y cuándo (MEJ-039).
function corridaDe(it) {
  if (it.estado !== 'pendiente') return conDuracion(it, it.evidencia)
  const cuando = it.cuando ? new Date(it.cuando).toLocaleString('es-CL', { dateStyle: 'short', timeStyle: 'short' }) + ' · ' : ''
  return 'última corrida: ' + cuando + conDuracion(it, it.evidencia)
}

// MEJ-041: cuánto tardó la corrida en cada paso. Una prueba guarda inicio y fin; un nodo dura desde el primer inicio
// hasta el último fin de sus pruebas, y el más lento del flujo lleva 🐢 si hay al menos dos con tramo para comparar.
function msDeTramo(inicio, fin) {
  const a = Date.parse(inicio)
  const b = Date.parse(fin)
  if (Number.isNaN(a) || Number.isNaN(b) || b < a) return null
  return b - a
}

function duracionTexto(ms) {
  if (ms < 1000) return '<1 s'
  const s = Math.floor(ms / 1000)
  if (s < 60) return s + ' s'
  if (s < 3600) return Math.floor(s / 60) + ' min ' + String(s % 60).padStart(2, '0') + ' s'
  return Math.floor(s / 3600) + ' h ' + String(Math.floor((s % 3600) / 60)).padStart(2, '0') + ' min'
}

function conDuracion(it, texto) {
  const ms = it.inicio && it.fin ? msDeTramo(it.inicio, it.fin) : null
  if (ms === null) return texto
  return '⏱ ' + duracionTexto(ms) + (texto ? ' · ' + texto : '')
}

function msDeNodo(n) {
  const tramos = (n.items || []).filter((it) => it.tipo === 'prueba' && it.inicio && it.fin && msDeTramo(it.inicio, it.fin) !== null)
  if (tramos.length === 0) return null
  const inicio = Math.min(...tramos.map((it) => Date.parse(it.inicio)))
  const fin = Math.max(...tramos.map((it) => Date.parse(it.fin)))
  return fin - inicio
}

function tiempoDeNodo(d, n) {
  const ms = msDeNodo(n)
  if (ms === null) return ''
  const conTramo = (d.nodos || []).map(msDeNodo).filter((x) => x !== null)
  const lento = conTramo.length >= 2 && ms === Math.max(...conTramo)
  return ' · ⏱ ' + duracionTexto(ms) + (lento ? ' 🐢' : '')
}

function formularioItem($, Input, Select, id, s, n, cancelar) {
  const tipo = s.valores.tipoItem || 'prueba'
  const elegir = (v) => {
    s.valores.tipoItem = v
    $.ui.invalidate('ui.render')
  }
  const agregar = (texto) => correrFlujo($, id, ['item', 'agregar', '--de', 'persona', '--', id, n.id, s.valores.tipoItem || 'prueba', texto])
  return [
    Select({ key: 'fl-item-tipo', label: 'Tipo', options: TIPOS_DE_ITEM, value: tipo, onSelect: elegir }),
    Input({ key: 'fl-item-texto', label: tipo === 'prueba' ? 'Qué probar' : 'Texto', placeholder: tipo === 'prueba' ? 'algo específico que tiene que pasar' : 'una nota, una característica, una función', value: s.valores.texto, submitLabel: 'agregar', onSubmit: conTexto(s, 'texto', agregar) }),
    cancelar,
  ]
}

// hiloDeNodo: los comentarios de la persona y de la IA, en orden; una pregunta va con ❓. Un comentario nuevo se materializa.
function hiloDeNodo($, Text, id, n, ancho) {
  return hilo($, Text, id + ':' + n.id, n.comentarios || [], ancho)
}

function hilo($, Text, donde, comentarios, ancho) {
  return comentarios.flatMap((c, i) => {
    const quien = c.de === 'ia' ? 'IA: ' : c.pregunta ? '❓ Tú: ' : 'Tú: '
    const origen = c.de_nodo ? ' (de «' + c.de_nodo + '»)' : ''
    return envolver(quien + c.texto + origen, ancho).map((linea, j) => {
      const clave = 'flc:' + donde + ':' + i + ':' + j
      return materializa($, Text, clave, [[{ texto: linea }]], Text({ key: clave, color: c.de === 'ia' ? COLOR.bien : undefined, wrap: 'truncate-end', children: [linea] }), linea)
    })
  })
}

function accionesDeNodo($, Box, Text, Button, Input, Select, id, s, n) {
  const cancelar = Button({ key: 'fl-cancelar', label: 'Cancelar', plain: true, dimColor: true, onPress: () => cambiarModo($, id, s, '') })
  if (s.modo === 'mover' || s.modo === 'flechas') return [cancelar]
  if (s.modo === 'item') return formularioItem($, Input, Select, id, s, n, cancelar)
  if (s.modo === 'preguntar') return [Input({ key: 'fl-pregunta', label: 'Pregunta sobre este nodo', placeholder: 'qué hace, qué significa una palabra', value: s.valores.pregunta, submitLabel: 'preguntar', onSubmit: conTexto(s, 'pregunta', (v) => correrFlujo($, id, ['preguntar', '--', id, n.id, v], true)) }), cancelar]
  if (s.modo === 'comentar') return [Input({ key: 'fl-texto', label: 'Comentario', placeholder: 'qué ves, qué falta, qué no se entiende', value: s.valores.texto, submitLabel: 'enviar', onSubmit: conTexto(s, 'texto', (v) => correrFlujo($, id, ['comentar', '--de', 'persona', '--', id, n.id, v], true)) }), cancelar]
  if (s.modo === 'despues' || s.modo === 'rama') return formularioAgregar($, Input, Select, id, s, n, cancelar)
  if (s.modo === 'editar') return formularioEditar($, Box, Button, Input, Select, id, s, n, cancelar)
  const accion = (key, tecla, etiqueta, onPress) => Button({ key, label: etiqueta, hotkey: tecla, plain: true, onPress })
  return [
    Box({
      key: 'fl-acciones',
      flexDirection: 'row',
      flexWrap: 'wrap',
      columnGap: 2,
      children: [
        accion('fl-comentar', 'c', 'Comentar', () => cambiarModo($, id, s, 'comentar')),
        accion('fl-preguntar', 'g', 'Preguntar', () => cambiarModo($, id, s, 'preguntar')),
        accion('fl-item', 'b', 'Ítem', () => cambiarModo($, id, s, 'item')),
        accion('fl-detalle', 'd', 'Detalle', () => correrFlujo($, id, ['pedir-detalle', '--', id, n.id], true)),
        accion('fl-editar', 'e', 'Editar', () => cambiarModo($, id, s, 'editar', { nombre: n.nombre, descripcion: n.descripcion || '', tipo: n.tipo, nivel: String(n.nivel || 0), grupo: n.grupo || '' })),
        accion('fl-despues', 'a', 'Después', () => cambiarModo($, id, s, 'despues', { tipo: 'paso' })),
        accion('fl-rama', 'r', 'Rama', () => cambiarModo($, id, s, 'rama', { tipo: 'paso' })),
        accion('fl-mover', 'm', 'Mover', () => cambiarModo($, id, s, 'mover')),
        accion('fl-flechas', 'f', 'Flechas', () => cambiarModo($, id, s, 'flechas')),
        accion('fl-quitar', 'x', 'Quitar', () => correrFlujo($, id, ['quitar', '--de', 'persona', '--', id, n.id])),
        // Imagen por nodo: qdd la abre con el visor del sistema; el panel no lee el archivo.
        ...(n.imagen ? [Button({ key: 'fl-abrir-imagen', label: '📷 Abrir imagen', plain: true, onPress: () => correrFlujo($, id, ['imagen', '--abrir', '--', id, n.id]) })] : []),
      ],
    }),
  ]
}

function campoTipo($, Select, s) {
  return Select({
    key: 'fl-tipo',
    label: 'Tipo',
    options: [{ value: 'paso', label: 'paso (caja)' }, { value: 'resultado', label: 'resultado (círculo)' }],
    value: s.valores.tipo,
    onSelect: (v) => {
      s.valores.tipo = v
      $.ui.invalidate('ui.render')
    },
  })
}

function campoNivel($, Select, s) {
  return Select({
    key: 'fl-nivel',
    label: 'Nivel',
    options: [
      { value: '0', label: 'calculado' },
      { value: '1', label: '1 hito (se ve en el panorama)' },
      { value: '2', label: '2 paso del camino' },
      { value: '3', label: '3 desvío o rechazo' },
    ],
    value: s.valores.nivel,
    onSelect: (v) => {
      s.valores.nivel = v
      $.ui.invalidate('ui.render')
    },
  })
}

function formularioAgregar($, Input, Select, id, s, n, cancelar) {
  const agregar = (nombre) => correrFlujo($, id, ['agregar', '--de', 'persona', '--nombre', nombre, '--tipo', s.valores.tipo, ...(s.modo === 'rama' ? ['--rama'] : []), '--', id, n.id])
  return [campoTipo($, Select, s), Input({ key: 'fl-nombre', label: s.modo === 'rama' ? 'Nombre de la rama' : 'Nombre del nodo', value: s.valores.nombre, submitLabel: 'agregar', onSubmit: conTexto(s, 'nombre', agregar) }), cancelar]
}

function formularioEditar($, Box, Button, Input, Select, id, s, n, cancelar) {
  const campo = (key, nombre, etiqueta) => Input({
    key,
    label: etiqueta,
    value: s.valores[nombre],
    submitLabel: 'listo',
    onInput: (v) => {
      s.valores[nombre] = v
      $.ui.invalidate('ui.render')
    },
    onSubmit: (v) => {
      s.valores[nombre] = v
      $.ui.invalidate('ui.render')
    },
  })
  // El grupo y el nivel van solo si cambiaron: un qdd anterior no los conoce.
  const grupo = s.valores.grupo !== undefined && s.valores.grupo !== (n.grupo || '') ? ['--grupo', s.valores.grupo] : []
  const nivel = s.valores.nivel !== undefined && s.valores.nivel !== String(n.nivel || 0) ? ['--nivel', s.valores.nivel] : []
  const guardar = () => correrFlujo($, id, ['modificar', '--de', 'persona', '--nombre', s.valores.nombre, '--descripcion', s.valores.descripcion, '--tipo', s.valores.tipo, ...grupo, ...nivel, '--', id, n.id])
  return [
    campo('fl-nombre', 'nombre', 'Nombre'),
    campo('fl-descripcion', 'descripcion', 'Descripción'),
    campoTipo($, Select, s),
    campoNivel($, Select, s),
    campo('fl-grupo', 'grupo', 'Grupo (una caja en el panorama)'),
    Box({ key: 'fl-guardar-fila', flexDirection: 'row', columnGap: 2, children: [Button({ key: 'fl-guardar', label: 'Guardar', variant: 'primary', onPress: guardar }), cancelar] }),
  ]
}

// pendientesDelFlujo: lo que la IA todavía no recibe. Mientras tanto, se puede deshacer.
function pendientesDelFlujo($, Box, Text, Button, id, s, d, ancho) {
  const lista = d.por_enviar || []
  if (lista.length === 0 && !d.puede_deshacer) return []
  const enviar = lista.length ? [Button({ key: 'fl-enviar', label: 'v  Enviar a la IA (' + lista.length + ')', hotkey: 'v', variant: 'primary', onPress: () => enviarAhora($, id) })] : []
  const deshacer = d.puede_deshacer ? [Button({ key: 'fl-deshacer', label: 'u  Deshacer', hotkey: 'u', onPress: () => correrFlujo($, id, ['deshacer', '--', id]) })] : []
  return [
    Box({ key: 'fl-pendientes', marginTop: 1, children: [Text({ weight: 'semibold', wrap: 'truncate-end', children: ['Por enviar a la IA · también va con tu próximo mensaje'] })] }),
    ...lista.map((linea, i) => Text({ key: 'fl-pendiente-' + i, dimColor: true, wrap: 'truncate-end', children: [acortar(linea, ancho)] })),
    Box({ key: 'fl-pendientes-acciones', flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: [...enviar, ...deshacer] }),
  ]
}

// lleveDelChat: el mensaje que la persona acaba de escribir se llevó lo pendiente; las pestañas lo vuelven a leer.
function lleveDelChat($) {
  for (const [id, d] of dibujos) if (d.por_enviar?.length) edicionDe(id).generacion++
  $.ui.invalidate('ui.render')
}

// Un flujo nuevo, para que la persona pueda empezar uno sin pedírselo a la IA. El campo se abre donde se pulsó: una
// pestaña aparte quedaría atrás y sin teclas, porque Claude Code no se las da mientras otra pestaña tiene el foco.
const flujoNuevo = { sitio: '', aviso: '', pista: '', hecho: '', ocupado: false }

async function abrirFlujoNuevo($, sitio) {
  Object.assign(flujoNuevo, { sitio, aviso: '', pista: '', hecho: '' })
  $.ui.invalidate('ui.render')
  await enfocarCampo($, sitio, flujoNuevo, 'fl-nuevo-nombre')
}

async function crearFlujo($, nombre) {
  if (flujoNuevo.ocupado) return
  flujoNuevo.ocupado = true
  flujoNuevo.aviso = ''
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'flujo', 'nuevo', '--json', '--', nombre], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0) {
      flujoNuevo.aviso = sinMarcaDeQdd(r.stderr) || 'qdd no pudo crear el flujo'
      return
    }
    flujoNuevo.hecho = '✓ «' + JSON.parse(r.stdout).nombre + '» ya está en la pestaña Flujos'
    flujoNuevo.pista = ''
    await releer($)
  } catch (err) {
    flujoNuevo.aviso = String(err?.message ?? err)
  } finally {
    flujoNuevo.ocupado = false
    $.ui.invalidate('ui.render')
  }
}

function cerrarFlujoNuevo($) {
  Object.assign(flujoNuevo, { sitio: '', aviso: '', pista: '', hecho: '' })
  $.ui.invalidate('ui.render')
}

function formularioFlujoNuevo($, Box, Text, Button, Input, sitio) {
  if (flujoNuevo.sitio !== sitio) return []
  if (flujoNuevo.hecho) {
    return [
      Box({
        key: 'fl-nuevo-hecho',
        flexDirection: 'row',
        flexWrap: 'wrap',
        columnGap: 2,
        children: [Text({ key: 'fl-nuevo-listo', color: COLOR.bien, wrap: 'wrap', children: [flujoNuevo.hecho] }), Button({ key: 'fl-nuevo-cerrar', label: 'Listo', plain: true, dimColor: true, onPress: () => cerrarFlujoNuevo($) })],
      }),
    ]
  }
  return [
    Box({
      key: 'fl-nuevo-form',
      flexDirection: 'column',
      children: [
        Text({ key: 'fl-nuevo-ayuda', dimColor: true, wrap: 'wrap', children: ['Un flujo muestra cómo funciona algo, con nodos. Parte con un nodo y lo sigues desde la pestaña Flujos.'] }),
        ...(flujoNuevo.aviso ? [Text({ key: 'fl-nuevo-aviso', color: COLOR.falla, wrap: 'wrap', children: ['⚠ ' + flujoNuevo.aviso] })] : []),
        ...(flujoNuevo.pista ? [Text({ key: 'fl-nuevo-pista', color: COLOR.espera, wrap: 'wrap', children: [flujoNuevo.pista] })] : []),
        Input({ key: 'fl-nuevo-nombre', label: 'Nombre', placeholder: 'qué explica este flujo', submitLabel: 'crear', onSubmit: (v) => crearFlujo($, v) }),
        Button({ key: 'fl-nuevo-cancelar', label: 'Cancelar', plain: true, dimColor: true, onPress: () => cerrarFlujoNuevo($) }),
      ],
    }),
  ]
}

// Aviso al chat (pedido del usuario, 2026-11-02: «el chat principal tiene que enterarse y verse una leyenda cuando
// acepto la tarea en el panel»). Al confirmar un pedido, el panel le dice a qdd qué sesión lo confirma y le deja a la
// IA una nota invisible de que corre aparte; la banda de arriba del prompt dice «▶ … en marcha» (o «◷ … armado»)
// mientras corre. Al terminar, qdd marca el pedido «por avisar» a esa sesión: el panel lo reclama con «qdd consola
// avisado» (sale con 0 solo la primera vez, aunque haya varias sesiones o un reload del mod), envía el mensaje de qdd
// a la IA, que sigue sola, y notifica en el escritorio.
let sesion = null // id de esta sesión; '' si no se pudo leer (entonces no hay aviso)
const teclasConfirmadas = new Map() // id de pedido → la tecla con que se confirmó (la banda la nombra)
const reclamados = new Set() // pedidos cuyo aviso ya se pidió a qdd en esta carga

async function sesionPropia($) {
  if (sesion !== null) return sesion
  try {
    sesion = String((await $.session.id()) || '')
  } catch {
    sesion = ''
  }
  return sesion
}

// notaParaLaIA: la IA sabe que el pedido ya corre (no lo repite ni lo vuelve a pedir) y que el resultado le llega solo.
async function notaParaLaIA($, a) {
  const texto = '[qdd] La persona confirmó en el panel el pedido «' + a.etiqueta + '»: corre aparte (o queda armado hasta que esté listo); no lo ejecutes ni lo pidas de nuevo. Cuando termine te llega su resultado.'
  try {
    await $.session.append({ message: { type: 'user', content: [{ type: 'text', text: texto }] } })
  } catch (err) {
    $.ui.log('no se anotó el pedido para la IA: ' + String(err?.message ?? err))
  }
}

// enMarchaAqui: los pedidos que esta sesión confirmó y todavía corren o esperan armados.
function enMarchaAqui() {
  return pedidos(datos?.acciones || []).filter((a) => {
    const { estado } = estadoDe(a)
    const propio = a.sesion ? a.sesion === sesion : teclasConfirmadas.has(a.id)
    return propio && (estado === 'ejecutando' || estado === 'armado')
  })
}

// banda: una línea por pedido en marcha, arriba del prompt; sin ninguno, la banda es la de siempre.
function banda($, e, next) {
  const lista = enMarchaAqui()
  if (e.props.hasSurvey || lista.length === 0) return next(e)
  const { Box, Text } = $.ui.resolve(e)
  const filas = lista.slice(0, Math.max(1, e.props.maxRows || 1)).map((a) => {
    const tecla = teclasConfirmadas.get(a.id)
    const nombre = (tecla ? '[' + tecla + '] ' : '') + a.etiqueta
    if (estadoDe(a).estado === 'armado') return Text({ key: 'banda-' + a.id, color: COLOR.espera, children: '◷ ' + nombre + ' · armado: corre solo cuando esté listo' })
    return Text({ key: 'banda-' + a.id, color: ACENTO, children: '▶ ' + nombre + ' · en marcha' })
  })
  return Box({ key: 'banda', flexDirection: 'column', children: filas })
}

// avisar reclama y entrega los avisos de esta sesión. Uno que qdd ya no ofrece (reintentado, ya avisado) se olvida.
async function avisar($) {
  const mia = await sesionPropia($)
  const listos = pedidos(datos?.acciones || []).filter((a) => a.avisar && a.mensaje && mia && a.sesion === mia)
  for (const id of [...reclamados]) if (!listos.some((a) => a.id === id)) reclamados.delete(id)
  for (const a of listos.filter((x) => !reclamados.has(x.id))) await entregar($, a, mia)
}

// MEJ-108: lo que el panel le manda solo a la IA (el resultado de un pedido, el aviso de la cola de mejoras, el
// recordatorio del modo goal) no es un mensaje de la persona. Si marcara su ciclo, qdd anotaría otra huella y olvidaría
// que el pedido acababa de terminar, y la nota de avance de la IA retiraría el pedido que esperaba a ese. Lo que manda un
// botón del panel o el teléfono sí es de la persona y sigue marcándolo. Cada texto se descuenta una vez.
const AUTOMATICOS_TOPE = 20
const automaticos = []

function aLaIASolo($, texto) {
  automaticos.push(String(texto).trim())
  if (automaticos.length > AUTOMATICOS_TOPE) automaticos.shift()
  return $.prompt.submit({ text: texto })
}

function fueAutomatico(prompt) {
  const i = automaticos.indexOf(String(prompt || '').trim())
  if (i < 0) return false
  automaticos.splice(i, 1)
  return true
}

async function entregar($, a, mia) {
  reclamados.add(a.id)
  const bin = await binario($)
  let r = null
  try {
    r = await $.process.run([bin, 'consola', 'avisado', a.id, '--sesion', mia], { timeoutMs: TOPE_MS })
  } catch (err) {
    reclamados.delete(a.id)
    $.ui.log('no se reclamó el aviso del pedido: ' + String(err?.message ?? err))
    return
  }
  if (r.exitCode !== 0) return
  teclasConfirmadas.delete(a.id)
  $.ui.invalidate('ui.render')
  // FND-187: qdd devuelve el mensaje tal como quedó al reclamarlo; la lectura del panel pudo cambiar entremedio. Un qdd
  // anterior no imprime nada y va el de la lectura.
  const alReclamar = String(r.stdout || '').trim()
  const mensaje = /^[✓✗]/.test(alReclamar) ? alReclamar : a.mensaje
  aLaIASolo($, mensaje).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  const fallo = mensaje.startsWith('✗')
  $.ui.notify((fallo ? '✗ ' : '✓ ') + a.etiqueta + (fallo ? ' falló' : ' terminó'), { title: 'qdd' }).catch((err) => $.ui.log('no se notificó: ' + String(err?.message ?? err)))
}

// verPulsos marca un destello en cada tarea cuyo pulso cambió desde la lectura anterior (lo deja cualquier fuente).
function verPulsos() {
  for (const f of datos?.estado?.frentes || []) {
    const pulso = f.actividad?.pulso
    if (!pulso) continue
    if (pulsos[f.id] && pulsos[f.id] !== pulso) destellos[f.id] = 2
    pulsos[f.id] = pulso
  }
}

function hayEnCurso() {
  return (datos?.estado?.frentes || []).some((f) => f.actividad?.running)
}

// latir avanza el tic local y redibuja solo si hay una tarea en curso o un destello pendiente.
function latir($) {
  const habia = Object.values(destellos).some((n) => n > 0)
  for (const id of Object.keys(destellos)) destellos[id] = Math.max(0, destellos[id] - 1)
  if (!hayEnCurso() && !habia) return
  tic += 1
  $.ui.invalidate('ui.render')
}

// pulsar destella al instante la tarea actual y, como mucho cada PULSO_MIN_MS, deja el pulso en la CLI sin esperar:
// la herramienta o el subagente siguen su curso aunque qdd tarde o falle. Sin tarea en curso el pulso igual va: qdd
// no toca la actividad y lo anota como uso real (qdd uso).
async function pulsar($, fuente) {
  const actual = datos?.estado?.actual
  if (actual) {
    destellos[actual] = 2
    $.ui.invalidate('ui.render')
  }
  const ahora = await $.clock.now()
  if (ahora - ultimoEnvio < PULSO_MIN_MS) return
  ultimoEnvio = ahora
  const bin = await binario($)
  $.process.run([bin, 'estado', 'pulso', '--fuente', fuente], { timeoutMs: TOPE_MS }).catch(() => {})
}

// latirEnVuelo: una herramienta larga no llama a otras, así que no late; el reloj la late por ella (FND-344).
async function latirEnVuelo($) {
  if (enVuelo === 0) return
  if ((await $.clock.now()) - ultimoEnvio < LATIDO_EN_VUELO_MS) return
  await pulsar($, 'agente')
}

// enCurso: «● running» de una tarea en curso; el ● alterna tenue y brillante, y destella en claro con un pulso.
function enCurso(Text, f) {
  if (!f.actividad?.running) return []
  const destella = (destellos[f.id] || 0) > 0
  const brillante = Math.floor(tic / 2) % 2 === 0
  return [
    Text({ key: 'run-' + f.id, color: destella ? COLOR.texto : COLOR.enCurso, dimColor: !destella && !brillante, children: ['●'] }),
    Text({ key: 'runt-' + f.id, color: COLOR.enCurso, size: 'caption', children: ['running'] }),
  ]
}

// Un comando pedido por la IA abre el panel (sin quitarle el foco a la conversación), una vez por pedido.
async function abrirSiLlegaUnPedido($) {
  const nuevos = pedidos(datos?.acciones || []).filter((a) => ejecutable(a) && !pedidosVistos.has(a.id))
  for (const a of nuevos) pedidosVistos.add(a.id)
  // Un PR abierto (a.pr) o una versión nueva de qdd (a.version_nueva) son opcionales: se ofrecen, pero no abren el panel.
  if (!iniciado || !nuevos.some((a) => !a.pr && !a.version_nueva)) return
  await $.ui.open({ id: PANE, title: TITULO })
}

function pedidos(lista) {
  return lista.filter((a) => a.tipo === 'pedido')
}

// estadoDe: el estado que manda es el de qdd, salvo mientras el panel lo ejecuta o cuando qdd aún lo da por pendiente.
// estadoDe: lo que dice qdd, salvo justo después de aceptar un pedido, mientras qdd todavía lo muestra pendiente
// (FND-070: nunca se ofrece dos veces). Un «todavía no» anotado después de aceptarlo manda: vuelve a tener botón.
function estadoDe(a) {
  const local = locales.get(a.id)
  const remoto = a.estado || 'pendiente'
  const avisoNuevo = local && a.aviso_en && new Date(a.aviso_en) >= new Date(local.inicio || 0)
  if (local && remoto === 'pendiente' && !avisoNuevo) return local
  return { estado: remoto, inicio: a.inicio, fin: a.fin, resultado: a.resultado }
}

// ejecutable: se puede confirmar. Uno que espera a otro también (con su tecla): queda armado y corre cuando el otro
// termine (armado.go).
function ejecutable(a) {
  const { estado } = estadoDe(a)
  return estado === 'pendiente' || estado === 'fallo' || (estado === 'espera' && Boolean(a.tecla))
}

function hora(iso) {
  const t = new Date(iso)
  if (Number.isNaN(t.getTime())) return ''
  const dos = (n) => String(n).padStart(2, '0')
  return dos(t.getHours()) + ':' + dos(t.getMinutes())
}

// celda alinea un símbolo con su abreviatura: ✅ ⏳ ❌ ocupan 2 columnas; — (no aplica), · (sin empezar) y ? una.
const ANGOSTOS = new Set(['—', '·', '?'])
function celda(s) {
  return ANGOSTOS.has(s) ? s + ' ' : s
}

// total: el de qdd (el mismo que la barra, FND-086); un qdd anterior no lo trae y se cuenta la lista.
function total(n, lista) {
  return typeof n === 'number' ? n : lista.length
}

// colorFrente: la tarea toma el color de su peor etapa.
function colorFrente(f) {
  if (f.simbolos.includes('❌')) return COLOR.falla
  if (f.simbolos.includes('⏳')) return COLOR.espera
  return COLOR.bien
}

// anchoDe: las columnas de un texto; un emoji ocupa 2.
function anchoDe(s) {
  return [...s].reduce((n, c) => n + (/\p{Emoji_Presentation}/u.test(c) ? 2 : 1), 0)
}

// alAncho: un texto a lo más de n columnas, con «…» si sobra. Un botón dobla su texto sin mirar el wrap de sus hijos:
// lo que va dentro de uno se corta aquí.
function alAncho(s, n) {
  if (anchoDe(s) <= n) return s
  let cortado = ''
  for (const c of s) {
    if (anchoDe(cortado + c) > n - 1) return cortado + '…'
    cortado += c
  }
  return cortado
}

// nombre: el último segmento de una ruta (con / o \\): del proyecto se ve solo el nombre de la carpeta (FND-090).
function nombre(ruta) {
  const partes = String(ruta || '').split(/[\\/]+/).filter(Boolean)
  return partes[partes.length - 1] || String(ruta || '')
}

// enProyecto: la carpeta de un pedido nombrada desde la del proyecto («qdd/npm»); fuera de él, solo su nombre.
function enProyecto(ruta) {
  const raiz = datos?.carpeta || ''
  if (!ruta) return ''
  if (raiz && (ruta + '/').startsWith(raiz + '/')) return nombre(raiz) + ruta.slice(raiz.length).replace(/\\/g, '/')
  return nombre(ruta)
}

// zona: la sección donde van la confirmación y el resultado de una acción, la del botón que se pulsó.
function zona(a) {
  if (a.tipo === 'pedido' || a.turno) return 'pedidos'
  if (a.tipo === 'descartar' || a.tipo === 'ya-lo-vi') return 'tabla'
  return 'acciones'
}

// separador: una línea fina a todo el ancho entre secciones, con el título debajo y un dato atenuado a la derecha.
function separador(Box, Text, key, texto, color, derecha, ancho) {
  return Box({
    key,
    flexDirection: 'column',
    marginTop: 1,
    children: [
      Text({ key: key + '-linea', dimColor: true, wrap: 'truncate-end', children: ['─'.repeat(Math.max(8, ancho))] }),
      Box({
        flexDirection: 'row',
        justifyContent: 'space-between',
        columnGap: 1,
        children: [
          Box({ flexShrink: 0, children: [Text({ key: key + '-t', color, weight: 'bold', children: [texto] })] }),
          ...(derecha ? [Box({ flexShrink: 1, children: [Text({ dimColor: true, size: 'caption', wrap: 'truncate-start', children: [derecha] })] })] : []),
        ],
      }),
    ],
  })
}

// etapas: los ⏳ y ❌ son etapas, no tareas (FND-088): «1 etapa espera», «10 etapas esperan».
function etapas(n, uno, varios) {
  return n + (n === 1 ? ' etapa ' + uno : ' etapas ' + varios)
}

// cuantas: «4 tareas», o «4 de 9 tareas» si hay pendientes más antiguas que no entran.
function cuantas(e) {
  const n = e.frentes.length
  return e.ocultos > 0 ? n + ' de ' + (n + e.ocultos) + ' tareas' : n + (n === 1 ? ' tarea' : ' tareas')
}

// cabecera: el isotipo y el título con la hora; a la derecha, la carpeta del proyecto (solo su nombre) y la versión de
// qdd. Debajo, el resumen con el color de cada conteo y, en su propia fila, los botones: junto al título no cabían y se
// pisaban (FND-140). Un conteo en cero no se muestra (FND-090). El panel no abre nada por su cuenta: pide 'abrir-carpeta',
// que qdd ofrece solo si el sistema tiene abridor.
function cabecera(Box, Text, Button, $, e, lista) {
  const cuando = e ? e.hace || hora(e.actualizado) : ''
  const abrirla = lista.find((a) => a.id === 'abrir-carpeta')
  const donde = [datos.carpeta ? nombre(datos.carpeta) : '', datos.version || ''].filter(Boolean).join(' · ')
  const fila = Box({
    flexDirection: 'row',
    justifyContent: 'space-between',
    columnGap: 2,
    children: [
      Box({
        flexDirection: 'row',
        flexShrink: 0,
        columnGap: 1,
        children: [Text({ key: 'isotipo', color: COLOR.espera, weight: 'bold', children: ['▶_'] }), Text({ key: 'titulo', weight: 'bold', size: 'title', children: [TITULO + (cuando ? ' · ' + cuando : '')] })],
      }),
      ...(donde ? [Box({ flexShrink: 1, children: [Text({ key: 'ruta', dimColor: true, wrap: 'truncate-start', children: [donde] })] })] : []),
    ],
  })
  const herramientas = Box({
    key: 'herramientas',
    flexDirection: 'row',
    flexWrap: 'wrap',
    columnGap: 2,
    children: [
      Button({ key: 'leer', label: '↻', hotkey: 'l', plain: true, onPress: () => releer($) }),
      Button({ key: 'blueprints', label: 'Blueprints', hotkey: 'p', plain: true, onPress: () => abrirBlueprints($) }),
      Button({ key: 'proyectos', label: 'Proyectos', hotkey: 'y', plain: true, onPress: () => abrirProyectos($) }),
      Button({ key: 'config', label: 'Config', hotkey: 'k', plain: true, onPress: () => abrirConfig($) }),
      ...(fotoHay === 'si' || fotoHay === 'no_se' ? [Button({ key: 'foto', label: '📷 Foto', hotkey: 't', plain: true, onPress: () => traerFoto($) })] : []),
      ...(conoceFlujos ? [Button({ key: 'flujos', label: 'Flujos', plain: true, onPress: () => abrirFlujos($) })] : []),
      ...(abrirla ? [Button({ key: 'b-abrir-carpeta', label: 'Abrir carpeta', hotkey: 'o', plain: true, onPress: () => pedir($, abrirla) })] : []),
    ],
  })
  const avisoVersion = [
    ...(datos.aviso_version ? [Text({ key: 'aviso-version', color: COLOR.espera, wrap: 'wrap', children: [datos.aviso_version] })] : []),
    ...(fotoAviso ? [Text({ key: 'aviso-foto', color: fotoAviso.ok ? COLOR.bien : COLOR.falla, wrap: 'wrap', children: [fotoAviso.texto] })] : []),
  ]
  if (!e) return Box({ key: 'cabecera', flexDirection: 'column', children: [fila, ...avisoVersion, herramientas] })
  const aviso = e.viejo
    ? [Text({ key: 'viejo', color: COLOR.espera, wrap: 'wrap', children: ['⚠ Sin actualizar ' + e.hace + ': lo que dice ⏳ puede haber cambiado'] })]
    : []
  const esperan = total(e.esperan, e.esperas)
  const fallan = total(e.fallan, e.fallas)
  const paraTiN = lista.filter((a) => (a.tipo === 'pedido' && ejecutable(a)) || (a.tipo !== 'pedido' && a.turno)).length
  const conteos = [
    ...(paraTiN ? [Text({ key: 'r-para-ti', color: COLOR.sobreMarca, backgroundColor: COLOR.espera, weight: 'bold', children: ['▶ ' + paraTiN + ' para ti'] })] : []),
    Text({ key: 'r-tareas', children: [cuantas(e)] }),
    ...(esperan ? [Text({ key: 'r-esperas', color: COLOR.espera, weight: 'semibold', children: ['⏳ ' + etapas(esperan, 'espera', 'esperan')] })] : []),
    ...(fallan ? [Text({ key: 'r-fallas', color: COLOR.falla, weight: 'semibold', children: ['❌ ' + etapas(fallan, 'falla', 'fallan')] })] : []),
    ...(esperan || fallan || e.frentes.length === 0 ? [] : [Text({ key: 'r-limpio', color: COLOR.bien, children: ['✓ nada espera ni falla'] })]),
  ]
  const punto = (i) => Text({ key: 'p-' + i, dimColor: true, children: ['·'] })
  const conPuntos = conteos.flatMap((t, i) => (i === 0 ? [t] : [punto(i), t]))
  return Box({
    key: 'cabecera',
    flexDirection: 'column',
    children: [
      fila,
      Box({
        key: 'resumen',
        flexDirection: 'row',
        flexWrap: 'wrap',
        columnGap: 1,
        children: conPuntos,
      }),
      ...aviso,
      ...avisoVersion,
      herramientas,
    ],
  })
}

// tabla: una fila por tarea con sus etapas y, al final, «✓» (ya la vio, si hay etapas por ver) y «Quitar»; los dos piden
// «s  Sí» porque escriben en estado.yaml.
// Cada etapa ⏳ o ❌ que qdd ofrece atender es un botón: le envía a la IA el mensaje de qdd para que se pronuncie.
// La ✕ y las etapas se pulsan con el mouse; las tareas más antiguas que no entran se cuentan debajo.
// Árbol (blueprint estado-por-tareas, objetivos y dependencias): qdd entrega las filas en orden, cada una con su
// prefijo («│  └─ »), su objetivo y a quién espera; el panel pone la cabecera de cada objetivo (el foco primero) y
// deja las etapas en columnas a la derecha. Pinchar el nombre de una tarea o de un objetivo le envía a la IA la
// pregunta que trae qdd («¿Cómo vamos con…?»).
// Ciclos (estado-por-tareas, EPT-K05): un objetivo que sigue su propio ciclo trae sus etapas en e.ciclos; bajo su
// cabecera van las abreviaturas de ese ciclo y sus filas, un símbolo por etapa. La leyenda nombra cada ciclo.
function tabla(Box, Text, Button, $, e, lista, ancho) {
  const ciclos = e.ciclos || []
  const cicloDe = (o) => ciclos.find((c) => c.nombre === o.ciclo)
  const columnas = 3 * Math.max(e.etapas.length, ...ciclos.map((c) => c.etapas.length)) + 2
  const etiqueta = (f) => (f.prefijo || '') + f.nombre + (f.notas?.length ? ' · ' + f.notas.join(' · ') : '')
  const objetivos = e.objetivos || []
  // Las etapas quedan siempre contra el borde derecho; una tarea en curso descuenta su «● running».
  const running = e.frentes.some((f) => f.actividad?.running) ? 10 : 0
  const nombreAncho = Math.max(8, ancho - columnas - BOTONES_FILA - running)
  const fila = (key, nombre, derecha, estilo, cierre) =>
    Box({
      key,
      flexDirection: 'row',
      columnGap: 1,
      children: [
        Box({ width: nombreAncho, children: [nombre === null ? Text({ children: [''] }) : typeof nombre === 'string' ? Text({ ...estilo, wrap: 'truncate-end', children: [nombre] }) : nombre] }),
        ...derecha,
        ...cierre,
      ],
    })
  const etapasDe = (f) =>
    f.simbolos.map((s, i) => {
      const a = lista.find((x) => x.id === 'atender:' + f.id + ':' + i)
      const lineas = [[{ texto: celda(s), color: colorFrente(f) }]]
      if (a) return materializa($, Text, 'c:' + f.id + ':' + i, lineas, Button({ key: 'e-' + f.id + '-' + i, label: s, plain: true, onPress: () => atender($, a) }), s)
      return materializa($, Text, 'c:' + f.id + ':' + i, lineas, Text({ key: 'c-' + f.id + '-' + i, color: colorFrente(f), children: [celda(s)] }), s)
    })
  // Sin ✓ queda el hueco, para que «Quitar» no se mueva de una fila a otra.
  const botonesFila = (f) => {
    const quitar = lista.find((x) => x.id === 'descartar:' + f.id)
    if (!quitar) return []
    const visto = lista.find((x) => x.id === 'ya-lo-vi:' + f.id)
    return [
      visto ? Button({ key: 'v-' + f.id, label: '✓', plain: true, onPress: () => pedir($, visto) }) : Text({ key: 'v-' + f.id, children: [' '] }),
      Button({ key: 'x-' + f.id, label: 'Quitar', plain: true, dimColor: true, onPress: () => pedir($, quitar) }),
    ]
  }
  // nombreDe: el prefijo atenuado, el nombre con su color y a quién espera, en una sola fila; con pregunta de qdd, todo
  // es un botón.
  const nombreDe = (f) => {
    const notas = f.notas?.length ? ' · ' + f.notas.join(' · ') : ''
    const resto = nombreAncho - anchoDe(f.prefijo || '')
    const corto = alAncho(f.nombre, notas ? Math.max(12, resto - anchoDe(notas)) : resto)
    const partes = [
      ...(f.prefijo ? [Text({ key: 'pre', dimColor: true, children: [f.prefijo] })] : []),
      Text({ key: 'nom', color: colorFrente(f), children: [corto] }),
      ...(notas ? [Text({ key: 'notas', color: COLOR.espera, dimColor: true, children: [alAncho(notas, resto - anchoDe(corto))] })] : []),
    ]
    const lineas = [[...(f.prefijo ? [{ texto: f.prefijo, tenue: true }] : []), { texto: corto, color: colorFrente(f) }, ...(notas ? [{ texto: alAncho(notas, resto - anchoDe(corto)), color: COLOR.espera, tenue: true }] : [])]]
    const plano = !f.pregunta ? (f.prefijo || notas ? Text({ wrap: 'truncate-end', children: partes }) : f.nombre) : Button({ key: 'n-' + f.id, plain: true, onPress: () => preguntar($, f.pregunta), children: partes })
    return materializa($, Text, 'n:' + f.id, lineas, plano, etiqueta(f))
  }
  const filaTarea = (f) => fila('f-' + f.id, nombreDe(f), etapasDe(f), { color: colorFrente(f) }, [...enCurso(Text, f), ...botonesFila(f)])
  // cabeceraObjetivo: el nombre se recorta y su estado queda siempre a la derecha. Los objetivos sin tareas a la vista
  // van juntos, sin una línea en blanco entre cada uno.
  const cabeceraObjetivo = (o, junto) => {
    const estado = alAncho(o.simbolo + ' ' + o.resumen, Math.max(12, ancho - 26))
    const titulo = alAncho('🎯 ' + o.nombre + (o.foco ? ' · foco' : ''), ancho - anchoDe(estado) - 2)
    const color = o.foco ? datos?.efectos?.acento || ACENTO : undefined
    return Box({
      key: 'o-' + o.id,
      flexDirection: 'row',
      justifyContent: 'space-between',
      columnGap: 2,
      marginTop: junto ? 0 : 1,
      children: [
        Box({
          flexShrink: 1,
          children: [
            materializa(
              $,
              Text,
              'o:' + o.id,
              [[{ texto: titulo, negrita: true, color }]],
              Button({ key: 'o-' + o.id + '-nombre', plain: true, onPress: () => preguntar($, o.pregunta), children: [Text({ key: 'o', weight: 'bold', color, children: [titulo] })] }),
              o.nombre + (o.foco ? '·foco' : ''),
            ),
          ],
        }),
        Box({ flexShrink: 0, children: [Text({ key: 'o-estado', dimColor: true, children: [estado] })] }),
      ],
    })
  }
  const cabeceraCiclo = (o, c) => fila('cab-' + o.id, null, [Text({ dimColor: true, size: 'caption', children: [c.abreviaturas.join(' ')] })], {}, [])
  const filas = []
  if (objetivos.length === 0) filas.push(...e.frentes.map(filaTarea))
  let anteriorVacio = false
  for (const o of objetivos) {
    const tareas = e.frentes.filter((f) => f.objetivo === o.id)
    filas.push(cabeceraObjetivo(o, anteriorVacio && tareas.length === 0))
    anteriorVacio = tareas.length === 0
    const c = cicloDe(o)
    if (c) filas.push(cabeceraCiclo(o, c))
    filas.push(...tareas.map(filaTarea))
  }
  const sueltas = objetivos.length ? e.frentes.filter((f) => !f.objetivo) : []
  if (sueltas.length) {
    filas.push(Box({ key: 'o-sin', marginTop: 1, children: [Text({ dimColor: true, weight: 'bold', children: ['🎯 sin objetivo'] })] }))
    filas.push(...sueltas.map(filaTarea))
  }
  const nombrar = (etapas, abrev) => etapas.map((etapa, i) => abrev[i] + ' ' + etapa).join(' · ')
  const leyendas = [nombrar(e.etapas, e.abreviaturas), ...ciclos.map((c) => c.nombre + ': ' + nombrar(c.etapas, c.abreviaturas))]
  // Las ocultas que esperan a la persona no se pierden entre las más antiguas: una línea las cuenta y las despliega (FND-296).
  const tuyas = e.ocultas_tuyas || []
  const verTuyas = tuyas.length && !tuyasVisibles ? [Button({ key: 'ver-tuyas', label: '⏳ ' + tuyas.length + ' esperan por ti', plain: true, onPress: () => verLasTuyas($) })] : []
  const filasTuyas = tuyas.length && tuyasVisibles ? tuyas.map(filaTarea) : []
  const resto = e.ocultos - tuyas.length
  const antiguas = resto > 0 ? [Text({ key: 'ocultas', dimColor: true, size: 'caption', children: ['+' + resto + ' más antiguas · qdd estado ver'] })] : []
  return Box({
    key: 'tabla',
    flexDirection: 'column',
    marginTop: 1,
    children: [
      fila('cab', 'Tarea', [Text({ dimColor: true, size: 'caption', children: [e.abreviaturas.join(' ')] })], { dimColor: true, size: 'caption' }, []),
      ...filasGoal(Text),
      ...filas,
      ...verTuyas,
      ...filasTuyas,
      ...antiguas,
      ...leyendas.map((l, i) => Text({ key: 'leyenda-' + i, dimColor: true, size: 'caption', wrap: 'wrap', children: [l] })),
      ...enZona(Box, Text, Button, $, 'tabla'),
    ],
  })
}

// preguntar envía a la conversación la pregunta que qdd da para una tarea u objetivo: la IA responde avance, bloqueos
// y siguiente paso, y actualiza el estado con evidencia.
function preguntar($, texto) {
  if (!texto) return
  resultado = { titulo: '¿Cómo vamos?', ok: true, texto: '→ enviado a la IA', zona: 'tabla' }
  $.prompt.submit({ text: texto }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  $.ui.invalidate('ui.render')
}

// releer: «l ↻» vuelve a leer el tablero en el acto, sin esperar a la próxima lectura, y le pide a la IA que vuelva a
// evaluar todo lo que espera a la persona (pedido de la persona, 2026-11-26: «preguntas van quedando en el camino como
// residuo […] y ya están contestadas»).
async function releer($) {
  await leer($)
  if (proyectos) await leerProyectos($)
  await pedirRevision($)
  $.ui.invalidate('ui.render')
}

// pedirRevision manda a la IA lo que arma qdd consola revisar: cada ⏳ de la persona y cada pedido sin confirmar, para
// que cierre con evidencia lo ya respondido y deje solo lo que aporta valor. Dos l seguidas mandan una sola revisión;
// sin nada que revisar, o con un qdd sin el comando, la l solo relee.
async function pedirRevision($) {
  const ahora = await $.clock.now()
  if (ahora - revisionEnviada < REVISION_CADA_MS) return
  const bin = await binario($)
  let rev = null
  try {
    const r = await $.process.run([bin, 'consola', 'revisar', '--json'], { timeoutMs: TOPE_MS })
    rev = r.exitCode === 0 ? JSON.parse(r.stdout || 'null') : null
  } catch {
    rev = null
  }
  if (!rev) return
  if (!rev.texto) {
    resultado = { titulo: '↻ Releído', ok: true, texto: '✓ Nada te espera', zona: 'tabla' }
    return
  }
  revisionEnviada = ahora
  resultado = { titulo: '↻ Revisar lo que te espera', ok: true, texto: '→ la IA revisa ' + rev.total + ' y deja solo lo que aporta valor', zona: 'tabla' }
  $.prompt.submit({ text: rev.texto }).catch((err) => $.ui.log('no se envió la revisión a la IA: ' + String(err?.message ?? err)))
}

// fallas: cada etapa en ❌ como «• tarea › etapa» y debajo, atenuado, qué falla.
function fallas(Box, Text, items, ancho) {
  if (items.length === 0) return []
  return [
    separador(Box, Text, 's-fallas', '❌ Fallas', COLOR.falla, String(items.length), ancho),
    ...items.map((p, i) =>
      Box({
        key: 's-fallas-' + i,
        flexDirection: 'column',
        children: [
          Text({ color: COLOR.falla, wrap: 'wrap', children: ['• ' + p.frente + ' › ' + p.etapa] }),
          Text({ dimColor: true, wrap: 'wrap', children: ['  ' + p.texto] }),
        ],
      }),
    ),
  ]
}

// tecla: la que qdd da a cada pedido (a, b, d…), 1…9 para las fichas en el orden en que qdd las entrega, c para
// revisar el estado, u para auditar, o para abrir la carpeta, m para el ciclo de mejoras y k para el modo goal.
function teclas(acciones) {
  const asignadas = {}
  let n = 0
  for (const a of acciones) {
    if (a.tecla) {
      asignadas[a.id] = a.tecla
      continue
    }
    if (a.tipo === 'aprobar') {
      n += 1
      asignadas[a.id] = String(n)
      continue
    }
    if (a.id === 'revisar-estado') asignadas[a.id] = 'c'
    if (a.id === 'auditar') asignadas[a.id] = 'u'
    if (a.id === 'abrir-carpeta') asignadas[a.id] = 'o'
    if (a.id === 'mejoras-ciclo') asignadas[a.id] = 'm'
    if (a.id === ACCION_GOAL || a.id === 'goal-desactivar') asignadas[a.id] = 'z'
  }
  return asignadas
}

async function ejecutar($, a) {
  const esPedido = a.tipo === 'pedido'
  let todaviaNo = false
  if (esPedido && !ejecutable(a)) return
  ocupado = true
  confirmando = null
  if (esPedido) locales.set(a.id, { estado: 'ejecutando', inicio: new Date().toISOString() })
  resultado = { titulo: a.etiqueta, ok: true, texto: 'ejecutando ' + primeraLinea(a.detalle) + '…', zona: zona(a) }
  $.ui.invalidate('ui.render')
  const bin = await binario($)
  const mia = esPedido && a.confirmar ? await sesionPropia($) : ''
  const argv = [bin, 'consola', 'accion', a.id, ...(a.confirmar ? ['--confirmado'] : []), ...(mia ? ['--sesion', mia] : [])]
  let lanzado = false
  try {
    // Un pedido solo se lanza: qdd lo corre aparte y el panel queda libre (FND-089); el resultado llega por la cola.
    let r = await $.process.run(argv, { timeoutMs: a.id === 'auditar' ? TOPE_AUDITAR_MS : TOPE_ACCION_MS, ...entornoDe(a) })
    // Un qdd anterior a --sesion no lo conoce: el pedido corre igual, sin aviso al terminar.
    if (mia && r.exitCode !== 0 && /unknown flag/.test(r.stderr || '')) r = await $.process.run(argv.slice(0, -2), { timeoutMs: TOPE_ACCION_MS })
    const texto = ((r.stdout || '') + (r.stderr || '')).trim().split('\n').slice(-LINEAS_RESULTADO).join('\n')
    resultado = { titulo: a.etiqueta, ok: r.exitCode === 0, texto: texto || 'sin salida', zona: zona(a) }
    todaviaNo = r.exitCode === CODIGO_TODAVIA_NO
    if (todaviaNo) resultado = { ...resultado, todaviaNo: true }
    lanzado = esPedido && r.exitCode === 0
  } catch (err) {
    resultado = { titulo: a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: zona(a) }
  }
  // Lanzado: la tarjeta del pedido dice cómo va; sin recuadro de resultado. Rechazado o «todavía no»: manda qdd.
  if (lanzado) resultado = null
  if (esPedido && !lanzado) locales.delete(a.id)
  if (lanzado) teclasConfirmadas.set(a.id, a.tecla)
  if (lanzado) await notaParaLaIA($, a)
  ocupado = false
  firma = ''
  await leer($)
  $.ui.invalidate('ui.render')
}

// Los avisos pedidos mientras la IA trabaja (FND-192): enviados en el acto quedaban en la cola del chat y llegaban
// después de que la IA cerró la etapa, uno por pulsación. Se guarda uno por etapa y se pide al terminar el turno.
const avisosGuardados = new Map() // id de atender → { a, zona }

// atender pide a qdd el mensaje de una etapa (qdd lo vuelve a calcular: si ya no espera, no hay nada que enviar) y lo
// envía a la conversación como un mensaje de la persona. Con la IA en un turno, lo guarda para cuando termine.
async function atender($, a, zona = 'tabla') {
  if (ocupado) return
  confirmando = null
  if (goal.enTurno) {
    avisosGuardados.set(a.id, { a, zona })
    resultado = { titulo: a.etiqueta, ok: true, texto: '◷ se envía cuando la IA termine, si todavía espera', zona }
    $.ui.invalidate('ui.render')
    return
  }
  ocupado = true
  const bin = await binario($)
  let texto = ''
  try {
    const r = await $.process.run([bin, 'consola', 'accion', a.id], { timeoutMs: TOPE_MS })
    texto = r.exitCode === 0 ? (r.stdout || '').trim() : ''
    resultado = { titulo: a.etiqueta, ok: false, texto: ((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida', zona }
  } catch (err) {
    resultado = { titulo: a.etiqueta, ok: false, texto: String(err?.message ?? err), zona }
  }
  if (texto) {
    resultado = { titulo: a.etiqueta, ok: true, texto: '→ enviado a la IA', zona }
    $.prompt.submit({ text: texto }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  }
  ocupado = false
  $.ui.invalidate('ui.render')
}

// soltarAvisos pide a qdd, ya con el turno terminado, los avisos guardados: el que ya no espera no se envía.
async function soltarAvisos($) {
  const guardados = [...avisosGuardados.values()]
  avisosGuardados.clear()
  for (const { a, zona } of guardados) await atender($, a, zona)
}

// revisarFoto pregunta si hay una imagen copiada: solo lista los tipos del portapapeles (≈7 ms en Linux). Donde no se
// puede saber barato (no_se), no vuelve a preguntar y el botón queda siempre.
async function revisarFoto($) {
  if (fotoAviso && ++fotoAviso.lecturas >= FOTO_AVISO_LECTURAS) {
    fotoAviso = null
    $.ui.invalidate('ui.render')
  }
  if (fotoHay === 'no_se') return
  const bin = await binario($)
  let hay = null
  try {
    const r = await $.process.run([bin, 'foto', '--hay'], { timeoutMs: TOPE_MS })
    const v = (r.stdout || '').trim()
    hay = r.exitCode === 0 && ['si', 'no', 'no_se'].includes(v) ? v : null
  } catch {
    hay = null
  }
  if (hay === fotoHay) return
  fotoHay = hay
  $.ui.invalidate('ui.render')
}

// traerFoto trae la imagen con qdd foto y deja «mira <ruta>» en el cursor del chat, sin enviarlo: la IA no tiene que
// descubrir qdd foto. Donde no se sabe si hay imagen, qdd foto también prueba con la última captura.
async function traerFoto($) {
  const bin = await binario($)
  const argv = fotoHay === 'si' ? [bin, 'foto', '--de', 'portapapeles', '--json'] : [bin, 'foto', '--json']
  let r = null
  try {
    const salida = await $.process.run(argv, { timeoutMs: TOPE_FOTO_MS })
    r = JSON.parse(salida.stdout || '{}')
  } catch (err) {
    r = { error: String(err?.message ?? err) }
  }
  if (!r.ruta_corta) {
    fotoAviso = { ok: false, texto: '📷 ' + (r.error || 'qdd foto no trajo una imagen'), lecturas: 0 }
    $.ui.invalidate('ui.render')
    return
  }
  await $.prompt.fill({ text: 'mira ' + r.ruta_corta + ' ', mode: 'insert' }).catch((err) => $.ui.log('no se escribió en el chat: ' + String(err?.message ?? err)))
  fotoAviso = { ok: true, texto: '📷 ' + r.ruta_corta + ' quedó en el chat', lecturas: 0 }
  $.ui.invalidate('ui.render')
}

// descartar quita un pedido de la cola sin ejecutarlo.
async function descartar($, a) {
  ocupado = true
  confirmando = null
  const bin = await binario($)
  try {
    const r = await $.process.run([bin, 'consola', 'descartar', a.id.slice('pedido:'.length)], { timeoutMs: TOPE_MS })
    resultado = { titulo: 'Descartado: ' + a.etiqueta, ok: r.exitCode === 0, texto: ((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
  } catch (err) {
    resultado = { titulo: 'Descartar ' + a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  ocupado = false
  await leer($)
  $.ui.invalidate('ui.render')
}

function pedir($, a) {
  if (ocupado) return
  if (a.tipo === 'pedido' && !ejecutable(a)) return
  if (!a.confirmar) {
    ejecutar($, a)
    return
  }
  confirmando = a
  $.ui.invalidate('ui.render')
}

function confirmacion(Box, Text, Button, $) {
  const a = confirmando
  return Box({
    key: 'confirmar',
    flexDirection: 'column',
    borderStyle: 'single',
    borderColor: COLOR.espera,
    paddingX: 1,
    children: [
      Text({ color: COLOR.espera, dimColor: true, size: 'caption', children: [a.tipo === 'pedido' ? 'Confirma antes de ejecutar' : 'Escribe en el proyecto'] }),
      Text({ color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: ['¿' + a.etiqueta + '?'] }),
      Text({ dimColor: a.tipo !== 'pedido', mono: a.tipo === 'pedido', wrap: 'wrap', children: ['Ejecutará: ' + a.detalle] }),
      ...(a.tipo === 'pedido' && a.estado === 'espera' ? [Text({ color: COLOR.espera, wrap: 'wrap', children: ['◷ Corre solo cuando ' + esperaDe(a) + ' termine: tu intención queda tomada.'] })] : []),
      ...(a.carpeta ? [Text({ dimColor: true, size: 'caption', wrap: 'truncate-start', children: ['En: ' + enProyecto(a.carpeta)] })] : []),
      Box({
        flexDirection: 'row',
        columnGap: 2,
        marginTop: 1,
        children: [
          Button({ key: 'si', label: 's  Sí', hotkey: 's', variant: 'primary', onPress: () => ejecutar($, a) }),
          Button({
            key: 'no',
            label: 'n  No',
            hotkey: 'n',
            onPress: () => {
              confirmando = null
              $.ui.invalidate('ui.render')
            },
          }),
          ...(a.tipo === 'pedido' ? [Button({ key: 'descartar', label: 'x  Descartar', hotkey: 'x', onPress: () => descartar($, a) })] : []),
        ],
      }),
    ],
  })
}

function esperaDe(a) {
  if (a.espera_turno?.length) return numeros(a)
  return (a.espera || []).map((t) => '[' + t + ']').join(' ') || 'otro pedido'
}

// RFC 0019: el número, lo que sigue y lo que espera vienen de qdd; el panel solo los escribe.
function numeros(a) {
  return (a.espera_turno || []).map((n) => '#' + n).join(' ')
}

function conNumero(a) {
  if (!a.turno) return a
  return { ...a, etiqueta: (a.siguiente ? '▶ ' : '') + '#' + a.turno + ' ' + a.etiqueta }
}

// desarmar es «✕ Dejar de esperar»: el pedido armado vuelve a pendiente (qdd consola desarmar).
async function desarmar($, a) {
  if (ocupado) return
  ocupado = true
  const bin = await binario($)
  try {
    const r = await $.process.run([bin, 'consola', 'desarmar', a.id.slice('pedido:'.length)], { timeoutMs: TOPE_MS })
    resultado = r.exitCode === 0 ? null : { titulo: 'Dejar de esperar ' + a.etiqueta, ok: false, texto: ((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
  } catch (err) {
    resultado = { titulo: 'Dejar de esperar ' + a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  locales.delete(a.id)
  ocupado = false
  firma = ''
  await leer($)
  $.ui.invalidate('ui.render')
}

// primeraLinea: un comando de varias líneas se ve en una, con cuántas faltan; entero solo al confirmarlo.
function primeraLinea(comando) {
  const lineas = String(comando || '').trim().split('\n')
  return lineas.length > 1 ? lineas[0] + '  … (+' + (lineas.length - 1) + ' líneas)' : lineas[0]
}

// tarjeta dibuja un pedido: qué (con su marca o su botón), el comando exacto en una línea y, atenuado, cómo va y en
// qué carpeta (desde la del proyecto, FND-090). Solo pendiente y con falla tienen botón; en espera y ejecutando van en
// gris; un hecho ocupa una línea.
function tarjeta(Box, Text, Button, $, a) {
  const s = estadoDe(a)
  const comando = Text({ key: 'cmd', mono: true, dimColor: true, wrap: 'truncate-end', children: ['   $ ' + primeraLinea(a.detalle)] })
  const donde = enProyecto(a.carpeta)
  const meta = (...partes) => {
    const texto = [...partes, donde ? 'en ' + donde : ''].filter(Boolean).join(' · ')
    return texto ? [Text({ key: 'meta', dimColor: true, size: 'caption', wrap: 'truncate-end', children: ['   ' + texto] })] : []
  }
  const caja = (cabeza, resto) => Box({ key: 'pedido-' + a.id, flexDirection: 'column', children: [cabeza, ...resto] })
  const gris = (marca) => Text({ key: 'que', dimColor: true, wrap: 'truncate-end', children: [marca + '  ' + a.etiqueta] })
  // RFC 0028: un merge con preguntas muestra el relato y las preguntas hasta que quedan entendidas.
  if (a.comprension && a.comprension.paso !== 'entendido' && (s.estado === 'pendiente' || s.estado === 'espera')) {
    const cabeza = Text({ key: 'que', color: COLOR.espera, weight: 'bold', wrap: 'truncate-end', children: ['◇  ' + a.etiqueta] })
    const bloqueo = a.bloqueo ? [Text({ key: 'bloqueo', color: COLOR.espera, wrap: 'wrap', children: [a.bloqueo] })] : []
    const pie = [Text({ key: 'cmd', mono: true, dimColor: true, wrap: 'truncate-end', children: ['$ ' + primeraLinea(a.detalle)] }), ...(donde ? [Text({ key: 'meta', dimColor: true, wrap: 'truncate-end', children: ['en ' + donde] })] : [])]
    const cuerpo = [...bloqueo, ...comprensionDe(Box, Text, Button, $, a), Box({ key: 'comp-pie-' + a.id, flexDirection: 'column', marginTop: 1, children: pie })]
    return caja(cabeza, [Box({ key: 'comp-cuerpo-' + a.id, flexDirection: 'column', paddingLeft: 3, children: cuerpo })])
  }
  // FND-213: esperaba a uno que se descartó; qdd dice por qué no se confirma.
  if (s.estado === 'espera' && !a.tecla && a.bloqueo) {
    return caja(gris('◌'), [comando, Text({ key: 'bloqueo', color: COLOR.espera, wrap: 'wrap', size: 'caption', children: ['   ' + a.bloqueo] }), ...meta('')])
  }
  if (s.estado === 'espera' && !a.tecla) {
    return caja(gris('◌'), [comando, ...meta('espera a ' + esperaDe(a))])
  }
  // Ya se puede confirmar: queda armado y corre solo cuando termine lo que espera.
  if (s.estado === 'espera') {
    return caja(Button({ key: 'b-' + a.id, label: a.tecla + '  ' + a.etiqueta, hotkey: a.tecla, onPress: () => pedir($, a) }), [comando, ...meta('espera a ' + esperaDe(a) + ' · confírmalo y corre solo')])
  }
  // Armado (pedido del usuario, 2026-11-01): ya tiene la intención de la persona. Lo importante primero y en color; lo
  // que dijo el comando, atenuado debajo (lectura en F).
  if (s.estado === 'armado') {
    const cuando = a.espera?.length ? 'cuando ' + esperaDe(a) + ' termine' : 'cuando esté listo'
    const intento = a.intentos ? ' · intento ' + a.intentos : ''
    const proximo = !a.espera?.length && hora(a.proximo) ? ' · reintenta ' + hora(a.proximo) : ''
    const dijo = a.aviso ? [Text({ key: 'aviso', dimColor: true, size: 'caption', wrap: 'wrap', children: ['   ' + a.aviso.trim().split('\n').slice(-1)[0]] })] : []
    return caja(Text({ key: 'que', color: COLOR.espera, weight: 'bold', wrap: 'truncate-end', children: ['◷  ' + a.etiqueta] }), [
      Text({ key: 'armado', color: COLOR.espera, wrap: 'wrap', children: ['   Armado · corre solo ' + cuando + intento + proximo] }),
      ...dijo,
      comando,
      ...meta(),
      Box({ key: 'desarmar', paddingLeft: 3, children: [Button({ key: 'desarmar-' + a.id, label: '✕ Dejar de esperar', plain: true, onPress: () => desarmar($, a) })] }),
    ])
  }
  if (s.estado === 'ejecutando') {
    return caja(gris('⟳'), [comando, ...meta(hora(s.inicio) ? 'ejecutando desde ' + hora(s.inicio) : 'ejecutando…')])
  }
  if (s.estado === 'hecho') {
    return Box({
      key: 'pedido-' + a.id,
      flexDirection: 'row',
      justifyContent: 'space-between',
      columnGap: 2,
      children: [
        Box({ flexShrink: 1, children: [gris('✓')] }),
        Box({ flexShrink: 0, children: [Text({ key: 'meta', dimColor: true, size: 'caption', children: [hora(s.fin) ? 'hecho ' + hora(s.fin) : 'hecho'] })] }),
      ],
    })
  }
  if (s.estado === 'fallo') {
    const error = (s.resultado || '').trim().split('\n').slice(-2).join('\n')
    return caja(Text({ key: 'que', color: COLOR.falla, weight: 'semibold', wrap: 'wrap', children: ['✗  ' + a.etiqueta] }), [
      comando,
      ...(error ? [Text({ key: 'error', color: COLOR.falla, dimColor: true, size: 'caption', wrap: 'wrap', children: ['   ' + error] })] : []),
      ...meta(hora(s.fin) ? 'falló ' + hora(s.fin) : 'falló'),
      Box({ key: 'reintentar', paddingLeft: 3, children: [Button({ key: 'b-' + a.id, label: a.tecla + '  ↻ Reintentar', hotkey: a.tecla, onPress: () => pedir($, a) })] }),
    ])
  }
  // «todavía no» (FND-082) sin armar (dejó de esperar, o un qdd anterior): primero y en color qué pasa; atenuado, lo que
  // dijo. Se puede volver a confirmar.
  const aviso = a.aviso
    ? [
        Text({ key: 'aviso-t', color: COLOR.espera, weight: 'bold', size: 'caption', children: ['   ◷ Todavía no' + (hora(a.aviso_en) ? ' · ' + hora(a.aviso_en) : '')] }),
        Text({ key: 'aviso', dimColor: true, size: 'caption', wrap: 'wrap', children: ['   ' + a.aviso.trim().split('\n').slice(-1)[0]] }),
      ]
    : []
  const entendido = a.comprension?.paso === 'entendido' ? [Text({ key: 'entendido', color: COLOR.bien, size: 'caption', children: ['   ✓ ' + a.comprension.constancia] })] : []
  return caja(Button({ key: 'b-' + a.id, label: a.tecla + '  ' + a.etiqueta, hotkey: a.tecla, variant: 'primary', onPress: () => pedir($, a) }), [...entendido, comando, ...aviso, ...meta()])
}

const PARTES_RELATO = [['que', 'Qué se construyó'], ['como', 'Cómo'], ['decidio_sola', 'Lo que la IA decidió sola'], ['descarto', 'Lo que descartó'], ['sin_verificar', 'Lo que no pudo verificar']]
const TIPO_PUNTO = { negocio: 'negocio', tecnico: 'técnico' }
const explicando = new Set() // pedidos con «Explícame» abierto (FND-352): solo se ve, no responde nada

// comprensionDe (RFC 0028): el paso que qdd dice. La tarjeta (qué cambia, antes y ahora; para qué; la pregunta)
// con un botón por alternativa y, arriba, la explicación de la anterior; el relato, detrás de «Explícame». Sin teclas:
// solo un clic de la persona responde. Un qdd anterior a la tarjeta todavía puede mandar el relato con «Leído».
function comprensionDe(Box, Text, Button, $, a) {
  const c = a.comprension
  // La sangría la pone la caja de la tarjeta (comp-cuerpo), no espacios en el texto: así una línea larga sigue alineada.
  const linea = (key, texto, extra = {}) => Text({ key, wrap: 'wrap', children: [texto], ...extra })
  const titulo = (key, texto) => linea(key, texto, { dimColor: true, weight: 'semibold' })
  const bloque = (clave, hijos) => Box({ key: 'comp-seccion-' + clave, flexDirection: 'column', marginTop: 1, children: hijos })
  const anterior = c.anterior
    ? [
        bloque('anterior', [
          linea('comp-anterior', c.anterior.correcta ? '✓ Correcta' : '✗ Era «' + c.anterior.la_correcta + '»', { color: c.anterior.correcta ? COLOR.bien : COLOR.falla, weight: 'semibold' }),
          linea('comp-porque', c.anterior.por_que + ' · ' + c.anterior.evidencia, { dimColor: true }),
        ]),
      ]
    : []
  const fila = (botones) => Box({ key: 'comp-fila-' + a.id, flexDirection: 'column', marginTop: 1, children: botones })
  const partesDelRelato = (pre) => PARTES_RELATO.map(([clave, nombre]) => bloque(pre + clave, [titulo(pre + 't-' + clave, nombre), linea(pre + clave, c.relato[clave] || '')]))
  if (c.paso === 'relato') {
    const partes = partesDelRelato('comp-')
    const c4 = (c.relato.c4?.diagrama || '').split('\n').slice(0, 20).map((l, i) => Text({ key: 'comp-c4-' + i, mono: true, dimColor: true, wrap: 'truncate-end', children: [l] }))
    const diagrama = bloque('c4', [titulo('comp-c4-t', 'C4 · ' + (c.relato.c4?.nivel || '')), Box({ key: 'comp-c4', flexDirection: 'column', paddingLeft: 2, children: c4 })])
    return [...partes.slice(0, 2), diagrama, ...partes.slice(2), fila([Button({ key: 'comp-' + a.id + '-leido', label: '✓ Leído: ver las preguntas', onPress: () => responderComprension($, a, 'leido') })])]
  }
  if (c.paso === 'sin_entender') {
    // Otra oportunidad (la persona, 2026-12-07): un clic, no escribirle a la IA. Ya pedida, dice que la IA la prepara.
    const otra = c.otra_pedida
      ? linea('comp-otra-espera', '◌ La IA te lo explica en el chat y prepara preguntas nuevas', { dimColor: true })
      : fila([Button({ key: 'comp-otra-' + a.id, label: '↻ Otra oportunidad', onPress: () => responderComprension($, a, 'otra') })])
    return [...anterior, otra]
  }
  if (c.paso !== 'pregunta' || !c.pregunta) return anterior
  const q = c.pregunta
  const cual = c.total === 1
    ? (q.reserva ? 'Otra pregunta sobre lo mismo' : '')
    : ['Punto ' + c.punto + ' de ' + c.total, TIPO_PUNTO[q.tipo] || q.tipo, q.reserva ? 'reserva' : ''].filter(Boolean).join(' · ')
  const botones = q.alternativas.map((alt, i) => Button({ key: 'comp-' + a.id + '-' + i, label: alt, onPress: () => responderComprension($, a, String(i)) }))
  const abierto = explicando.has(a.id)
  const explicame = Box({ key: 'comp-fila-explicame-' + a.id, flexDirection: 'row', marginTop: 1, children: [Button({ key: 'comp-explicame-' + a.id, label: abierto ? '▴ Ocultar la explicación' : '? Explícame', plain: true, dimColor: true, onPress: () => alternarExplicacion($, a.id) })] })
  const explicacion = q.explicacion ? [bloque('explicacion', [linea('comp-explicacion-t', 'Explicación', { weight: 'semibold', color: COLOR.espera }), linea('comp-explicacion', q.explicacion)])] : []
  const detalle = abierto ? [...explicacion, ...partesDelRelato('comp-x-')] : []
  const seccion = (clave, nombre, texto, extra = {}) => (texto ? [bloque(clave, [titulo('comp-' + clave + '-t', nombre), linea('comp-' + clave, texto, extra)])] : [])
  const cambia = q.antes || q.ahora
    ? [bloque('cambia', [titulo('comp-cambia-t', 'Qué cambia'), ...(q.antes ? [linea('comp-antes', 'Antes: ' + q.antes)] : []), ...(q.ahora ? [linea('comp-ahora', 'Ahora: ' + q.ahora)] : [])])]
    : []
  const pregunta = q.para_que || cambia.length ? seccion('texto', 'La pregunta', q.texto, { weight: 'semibold' }) : [bloque('texto', [linea('comp-texto', q.texto, { weight: 'semibold' })])]
  const tarjeta = [...seccion('espero', 'Qué espero de ti', q.espero), ...cambia, ...seccion('para-que', 'Para qué', q.para_que), ...pregunta]
  const encabezado = cual ? [linea('comp-cual', cual, { dimColor: true })] : []
  return [...anterior, ...encabezado, ...tarjeta, fila(botones), explicame, ...detalle]
}

// alternarExplicacion: «Explícame» abre o cierra la explicación y el relato de la pregunta (FND-352). Solo cambia lo
// que se ve: no llama a qdd ni cuenta como respuesta.
function alternarExplicacion($, id) {
  if (!explicando.delete(id)) explicando.add(id)
  $.ui.invalidate('ui.render')
}

// responderComprension: el botón de un paso. qdd lo registra como respondido en el panel y dice qué sigue; el panel
// vuelve a leer para dibujarlo. Con «otra», además le pasa a la IA el mensaje que devuelve qdd.
async function responderComprension($, a, eleccion) {
  if (ocupado) return
  ocupado = true
  confirmando = null
  const bin = await binario($)
  try {
    const salida = await $.process.run([bin, 'consola', 'comprension', a.id, eleccion], { timeoutMs: TOPE_MS })
    resultado = salida.exitCode === 0 ? null : { titulo: a.etiqueta, ok: false, texto: ((salida.stdout || '') + (salida.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
    const mensaje = salida.exitCode === 0 ? mensajeDeComprension(salida.stdout) : ''
    if (mensaje) $.prompt.submit({ text: mensaje }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  } catch (err) {
    resultado = { titulo: a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  ocupado = false
  await leer($)
  $.ui.invalidate('ui.render')
}

// mensajeDeComprension: con «↻ Otra oportunidad», qdd devuelve lo que la IA tiene que hacer; las demás respuestas no
// traen mensaje.
function mensajeDeComprension(stdout) {
  try {
    return JSON.parse(stdout || '{}').mensaje || ''
  } catch {
    return ''
  }
}

// enZona: la confirmación pendiente y el último resultado, si son de esta sección (FND-090). El recuadro del resultado
// es verde (✓), rojo (✗) o, si el comando dijo «todavía no», gris (◌, FND-082).
function enZona(Box, Text, Button, $, aqui) {
  const pregunta = confirmando && zona(confirmando) === aqui && aqui !== 'pedidos' ? [confirmacion(Box, Text, Button, $)] : []
  if (!resultado || resultado.zona !== aqui) return pregunta
  const marca = resultado.todaviaNo ? '◌ ' : resultado.ok ? '✓ ' : '✗ '
  const tinte = resultado.todaviaNo ? undefined : resultado.ok ? COLOR.bien : COLOR.falla
  return [
    ...pregunta,
    Box({
      key: 'resultado',
      flexDirection: 'column',
      borderStyle: 'single',
      borderColor: tinte,
      borderDimColor: true,
      paddingX: 1,
      children: [
        Text({ color: tinte, dimColor: !tinte, weight: 'semibold', wrap: 'wrap', children: [marca + resultado.titulo + (resultado.todaviaNo ? ' · todavía no' : '')] }),
        Text({ dimColor: true, size: 'caption', wrap: 'wrap', children: [resultado.texto] }),
      ],
    }),
  ]
}

// paraTi es lo que espera a la persona, en el orden que da qdd (RFC 0019) y con su número: primero lo abierto en la
// terminal, a la vista y con un botón por opción (MEJ-057, la persona eligió «Arriba con botones», 2026-11-15); después
// las acciones (pedidos y fichas), lo que no lleva turno y los hechos, y al final los ⏳, plegados en «? N» (pedido de la
// persona, 2026-11-08). Lo que se está confirmando cambia su tarjeta por la confirmación.
function paraTi(Box, Text, Button, $, todas, preguntas, ancho, otros = []) {
  const lista = pedidos(todas)
  const turnos = todas.filter((a) => a.turno)
  const locales = [...sinRegistrar.values()]
  const seVa = seVan($, Text, new Set(lista.map((a) => a.id)))
  for (const a of lista) tarjetasVistas.set(a.id, lineasDeTarjeta(conNumero(a)))
  if (lista.length === 0 && seVa.length === 0 && preguntas.length === 0 && turnos.length === 0 && locales.length === 0 && otros.length === 0) return []
  const hechos = lista.filter((a) => estadoDe(a).estado === 'hecho')
  const abiertos = lista.filter((a) => estadoDe(a).estado !== 'hecho' && !a.turno)
  const fichas = turnos.filter((a) => a.tipo === 'aprobar')
  const enTerminal = turnos.filter(esDeLaTerminal)
  const porHacer = lista.filter(ejecutable).length + fichas.length
  const enEspera = lista.filter((a) => estadoDe(a).estado === 'espera').length
  const corriendo = lista.filter((a) => estadoDe(a).estado === 'ejecutando').length
  const armados = lista.filter((a) => estadoDe(a).estado === 'armado').length
  const porResponder = preguntas.length + enTerminal.length + locales.length + turnos.filter((a) => a.tipo === 'contrato').length
  const nada = corriendo || porResponder ? [] : ['nada por hacer']
  const resumen = [...(porHacer ? [porHacer + ' por hacer'] : nada), ...(porResponder ? [porResponder + ' por responder'] : []), ...(corriendo ? [corriendo + ' ejecutando'] : []), ...(armados ? [armados + (armados === 1 ? ' armado' : ' armados')] : []), ...(enEspera ? [enEspera + ' en espera'] : []), ...(hechos.length ? [hechos.length + (hechos.length === 1 ? ' hecho' : ' hechos')] : [])].join(' · ')
  const dibujo = (a) => {
    const v = conNumero(a)
    return materializa($, Text, 'p:' + a.id, lineasDeTarjeta(v), tarjeta(Box, Text, Button, $, v), estadoDe(a).estado + '|' + a.tecla + '|' + v.etiqueta)
  }
  const tarjetaDe = (a) => (esConfirmacionDe(a) ? confirmacion(Box, Text, Button, $) : dibujo(a))
  const conLugar = new Set(turnos.map((a) => a.id))
  const sueltas = preguntas.filter((q) => !conLugar.has(q.pregunta))
  let puestas = 0
  const espera = (q) => [preguntaDeParaTi(Box, Text, Button, $, q, puestas++, ancho)]
  const preguntaEn = new Map(preguntas.map((q) => [q.pregunta, q]))
  const teclasFichas = teclas(fichas)
  const fila = (a) => {
    if (a.tipo === 'pedido') return [tarjetaDe(a)]
    if (a.tipo === 'aprobar') return [esConfirmacionDe(a) ? confirmacion(Box, Text, Button, $) : filaDeFicha(Button, $, a, teclasFichas[a.id])]
    if (a.tipo === 'contrato') return [tarjetaDeContrato(Box, Text, Button, $, a)]
    if (esDeLaTerminal(a)) return []
    const q = preguntaEn.get(a.id)
    if (!q) return []
    return espera(conLugarEnLaLista(q, a))
  }
  // Pedido de la persona (2026-11-08): las acciones (pedidos y fichas) van primero y las preguntas después, bajo «? N».
  // Llegan desplegadas y todas, sin tope (2026-11-26): con 30 plegadas la persona no veía ninguna. «? N» las pliega si
  // ella quiere. Cada una conserva su número de turno.
  const esAccion = (a) => a.tipo === 'pedido' || a.tipo === 'aprobar' || a.tipo === 'contrato'
  const enTurno = turnos.filter(esAccion).flatMap(fila)
  const arriba = [...enTerminal, ...locales].map((a) => preguntaArriba(Box, Text, Button, $, a))
  const cuerpo = [...arriba, ...enTurno, ...[...abiertos, ...hechos].map(tarjetaDe), ...seVa]
  // «Para ti» por verbo (2026-11-26): los ⏳ van en la sección de lo que piden, cada una con sus botones y plegable.
  const enLaLista = turnos.filter((a) => !esAccion(a) && !esDeLaTerminal(a)).flatMap((a) => (preguntaEn.has(a.id) ? [conLugarEnLaLista(preguntaEn.get(a.id), a)] : []))
  const esperas = [...enLaLista, ...sueltas]
  for (const [pide, titulo] of SECCIONES_ESPERA) {
    const deEsta = esperas.filter((q) => seccionDe(q) === pide)
    if (deEsta.length) cuerpo.push(...esperasPlegadas(Button, $, pide, titulo, deEsta.length, () => deEsta.flatMap(espera)))
  }
  return [
    separador(Box, Text, 't-pedidos', '▶ Para ti', porHacer || porResponder ? COLOR.espera : undefined, resumen, ancho),
    Box({ key: 'pedidos', flexDirection: 'column', rowGap: 1, children: [...cuerpo, ...otrosEnUnaLinea(Button, $, otros)] }),
    ...enZona(Box, Text, Button, $, 'pedidos'),
  ]
}

// otrosEnUnaLinea: los demás proyectos que esperan a la persona, contados y nombrados en una línea que abre la vista
// Proyectos (MEJ-086, la persona eligió «Solo este + una línea», 2026-11-15). Así el tablero de esta consola es de su
// proyecto, y lo de los demás no se pierde (#256).
function otrosEnUnaLinea(Button, $, otros) {
  if (otros.length === 0) return []
  const cuantos = otros.length === 1 ? '+ 1 proyecto te espera: ' : '+ ' + otros.length + ' proyectos te esperan: '
  const label = cuantos + otros.map((p) => p.proyecto).join(', ') + ' · ver en Proyectos (y)'
  return [Button({ key: 'pt-otros', label, plain: true, dimColor: true, onPress: () => abrirProyectos($) })]
}

// esConfirmacionDe: la confirmación abierta es de esta acción.
function esConfirmacionDe(a) {
  return confirmando?.id === a.id
}

// Las secciones de los ⏳ por lo que piden, en este orden. Uno sin pide (un qdd o una IA anterior) va en Decidir.
const SECCIONES_ESPERA = [
  ['decidir', '◆ Decidir'],
  ['verificar', '✓ Por verificar'],
  ['hacer', '✋ Hacer'],
]

function seccionDe(q) {
  return q.pide === 'verificar' || q.pide === 'hacer' ? q.pide : 'decidir'
}

// esperasPlegadas: el título de la sección con cuántas tiene y, salvo que la persona la plegó, sus ⏳ debajo. filas se
// calcula solo abierta.
const seccionesPlegadas = new Set()

function esperasPlegadas(Button, $, pide, titulo, n, filas) {
  const abierta = !seccionesPlegadas.has(pide)
  const boton = Button({ key: 'esperas-' + pide, label: (abierta ? '▾ ' : '▸ ') + titulo + ' · ' + n, plain: true, onPress: () => alternarSeccion($, pide) })
  if (!abierta) return [boton]
  return [boton, ...filas()]
}

function alternarSeccion($, pide) {
  const plegar = !seccionesPlegadas.delete(pide)
  if (plegar) seccionesPlegadas.add(pide)
  $.ui.invalidate('ui.render')
}

// esDeLaTerminal: una pregunta o un permiso que Claude Code tiene abierto en su diálogo; un ⏳ se responde en el chat.
function esDeLaTerminal(a) {
  return a.tipo === 'pregunta' && a.turno && a.origen !== 'estado'
}

// preguntaArriba: lo abierto en la terminal, con su número y un botón por opción si es una sola pregunta registrada en
// qdd (MEJ-057). Varias juntas, o una que qdd no registró, se responden en la terminal.
function preguntaArriba(Box, Text, Button, $, a) {
  const v = conNumero(a)
  const clave = a.id
  const titulo = Text({ key: 'terminal-' + clave, color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: [v.etiqueta] })
  const q = a.preguntas?.length === 1 && !a.preguntas[0].multiple ? a.preguntas[0] : null
  // responder_en «pc» (MEJ-094): sin el hook PermissionRequest, un botón no le llega a Claude Code.
  if (!q || !q.opciones?.length || a.responder_en === 'pc') {
    const donde = Text({ key: 'terminal-donde-' + clave, dimColor: true, size: 'caption', children: ['   respóndela en la terminal'] })
    return Box({ key: 'arriba-' + clave, flexDirection: 'column', children: [titulo, donde] })
  }
  const texto = q.texto && !v.etiqueta.includes(q.texto) ? [Text({ key: 'terminal-texto-' + clave, wrap: 'wrap', children: ['   ' + q.texto] })] : []
  const botones = q.opciones.map((o) => Button({ key: 'pq-' + clave + '-' + o.valor, label: o.etiqueta, onPress: () => responderEnPanel($, a, o) }))
  const donde = Text({ key: 'terminal-donde-' + clave, dimColor: true, size: 'caption', children: ['   o respóndela en la terminal'] })
  return Box({ key: 'arriba-' + clave, flexDirection: 'column', children: [titulo, ...texto, Box({ key: 'pq-fila-' + clave, flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, paddingLeft: 3, children: botones }), donde] })
}

// responderEnPanel: el botón de una opción. qdd la deja respondida y la sesión que espera la pregunta la entrega a
// Claude Code (preguntarAlTelefono); a la IA no se le escribe nada.
async function responderEnPanel($, a, o) {
  if (ocupado) return
  ocupado = true
  confirmando = null
  const bin = await binario($)
  try {
    const salida = await $.process.run([bin, 'consola', 'pregunta', 'responder', a.id, o.valor], { timeoutMs: TOPE_MS })
    const r = salida.exitCode === 0 ? JSON.parse(salida.stdout || '{}') : null
    resultado = r
      ? { titulo: a.etiqueta, ok: true, texto: r.aplicado || 'Respondida desde el panel: ' + o.etiqueta, zona: 'pedidos' }
      : { titulo: a.etiqueta, ok: false, texto: ((salida.stdout || '') + (salida.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
  } catch (err) {
    resultado = { titulo: a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  ocupado = false
  $.ui.invalidate('ui.render')
}

// tarjetaDeContrato (RFC 0032, DATA-02): un cambio a un contrato de datos ya entregado, con lo que la prueba esperaba
// antes y lo que espera ahora. Sin teclas: solo un clic de la persona lo aprueba. Con el no, la IA recibe qué hacer.
function tarjetaDeContrato(Box, Text, Button, $, a) {
  const c = a.contrato || { antes: [], ahora: [] }
  const linea = (key, texto, extra = {}) => Text({ key, wrap: 'wrap', children: [texto], ...extra })
  const lado = (clave, nombre, lineas) => Box({ key: 'contrato-' + clave + '-caja-' + a.id, flexDirection: 'column', marginTop: 1, children: [
    linea('contrato-' + clave + '-t-' + a.id, nombre, { dimColor: true, weight: 'semibold' }),
    ...lineas.map((l, i) => Text({ key: 'contrato-' + clave + '-' + i + '-' + a.id, mono: true, wrap: 'wrap', children: [l.trim()] })),
  ] })
  const botones = Box({ key: 'contrato-fila-' + a.id, flexDirection: 'column', marginTop: 1, children: [
    Button({ key: 'contrato-si-' + a.id, label: '✓ Sí, ahora espera esto', onPress: () => responderContrato($, a, 'si') }),
    Button({ key: 'contrato-no-' + a.id, label: '✗ No, déjala como estaba', onPress: () => responderContrato($, a, 'no') }),
  ] })
  return Box({ key: 'contrato-' + a.id, flexDirection: 'column', children: [
    linea('contrato-titulo-' + a.id, conNumero(a).etiqueta, { weight: 'semibold', color: COLOR.espera }),
    linea('contrato-donde-' + a.id, 'ficha ' + c.ficha + ' · ' + c.archivo, { dimColor: true, size: 'caption' }),
    lado('antes', 'Antes', c.antes || []),
    lado('ahora', 'Ahora', c.ahora || []),
    botones,
  ] })
}

// responderContrato: qdd registra el sí o el no (la puerta persona se lo rechaza a la IA) y devuelve el mensaje que la
// IA recibe en el chat.
async function responderContrato($, a, eleccion) {
  if (ocupado) return
  ocupado = true
  const bin = await binario($)
  try {
    const salida = await $.process.run([bin, 'consola', 'contrato', a.id, eleccion], { timeoutMs: TOPE_MS })
    resultado = salida.exitCode === 0 ? null : { titulo: a.etiqueta, ok: false, texto: ((salida.stdout || '') + (salida.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
    const mensaje = salida.exitCode === 0 ? mensajeDeComprension(salida.stdout) : ''
    if (mensaje) $.prompt.submit({ text: mensaje }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  } catch (err) {
    resultado = { titulo: a.etiqueta, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  ocupado = false
  await leer($)
  $.ui.invalidate('ui.render')
}

function filaDeFicha(Button, $, a, tecla) {
  const v = conNumero(a)
  return Button({ key: 'b-' + a.id, label: tecla + '  ' + v.etiqueta, hotkey: tecla, onPress: () => pedir($, a) })
}

function conLugarEnLaLista(q, a) {
  const donde = a.espera_turno?.length ? q.donde + ' · espera ' + numeros(a) : q.donde
  return { ...q, texto: conNumero({ ...a, etiqueta: q.texto }).etiqueta, donde }
}

// preguntaDeParaTi: un ⏳ que pregunta algo, con su texto, que la tabla solo muestra como símbolo (issue #149). Al tocarlo
// llega al chat como un ⏳ de la tabla, y ahí se responde. Debajo, los botones del teléfono (BOTONES_ESPERA), si qdd
// trae el id de su pregunta.
function preguntaDeParaTi(Box, Text, Button, $, q, i, ancho) {
  if (q.para_que || q.espero) return preguntaConSecciones(Box, Text, Button, $, q, i)
  const corto = alAncho(q.texto, Math.max(8, ancho - 2))
  const donde = Text({ key: 'espera-donde-' + i, dimColor: true, size: 'caption', wrap: 'truncate-end', children: [q.donde] })
  const boton = Button({ key: 'espera-' + i, label: corto, plain: true, onPress: () => atender($, { id: q.atender, etiqueta: q.donde }, 'pedidos') })
  const plano = Box({ key: 'espera-fila-' + i, flexDirection: 'column', children: [boton, donde] })
  const texto = materializa($, Text, 'q:' + q.atender, [[{ texto: corto, color: COLOR.espera }], [{ texto: q.donde, tenue: true }]], plano, q.texto)
  if (!q.pregunta) return texto
  const opciones = q.opciones?.length ? q.opciones.map((o) => [o.valor, o.etiqueta]) : BOTONES_ESPERA
  const botones = opciones.map(([valor, label]) => Button({ key: 'espera-' + valor + '-' + i, label, plain: true, dimColor: true, onPress: () => responderEspera($, q, valor) }))
  return Box({ key: 'espera-con-botones-' + i, flexDirection: 'column', children: [texto, Box({ key: 'espera-botones-' + i, flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: botones })] })
}

// preguntaConSecciones (pedido de la persona, 2026-12-06: «auto explicativas con un formato definido … el objetivo,
// cuál es la pregunta y qué esperas de mí»): el formato de la tarjeta antes de integrar. «Qué espero de ti», «Para qué» y
// «La pregunta» entera, sin cortarla al ancho; tocar la pregunta se la pasa a la IA como siempre.
function preguntaConSecciones(Box, Text, Button, $, q, i) {
  const titulo = (clave, texto) => Text({ key: 'espera-' + clave + '-t-' + i, dimColor: true, size: 'caption', weight: 'semibold', children: [texto] })
  const linea = (clave, texto) => Text({ key: 'espera-' + clave + '-' + i, wrap: 'wrap', children: [texto] })
  const seccion = (clave, nombre, texto) => (texto ? [titulo(clave, nombre), linea(clave, texto)] : [])
  const pregunta = Button({ key: 'espera-' + i, label: q.texto, plain: true, onPress: () => atender($, { id: q.atender, etiqueta: q.donde }, 'pedidos') })
  const donde = Text({ key: 'espera-donde-' + i, dimColor: true, size: 'caption', wrap: 'truncate-end', children: [q.donde] })
  const opciones = q.opciones?.length ? q.opciones.map((o) => [o.valor, o.etiqueta]) : BOTONES_ESPERA
  const botones = opciones.map(([valor, label]) => Button({ key: 'espera-' + valor + '-' + i, label, plain: true, dimColor: true, onPress: () => responderEspera($, q, valor) }))
  const fila = q.pregunta ? [Box({ key: 'espera-botones-' + i, flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: botones })] : []
  return Box({ key: 'espera-con-secciones-' + i, flexDirection: 'column', children: [donde, ...seccion('espero', 'Qué espero de ti', q.espero), ...seccion('para-que', 'Para qué', q.para_que), titulo('pregunta', 'La pregunta'), pregunta, ...fila] })
}

// Los botones de un ⏳ de un qdd que no los manda, los mismos del teléfono: el valor que entiende «qdd consola pregunta
// responder» y su etiqueta. Uno nuevo los trae en «opciones», según lo que pide.
const BOTONES_ESPERA = [
  ['hecho', 'Ya lo hice'],
  ['todavia_no', 'Todavía no'],
  ['ya_no_va', 'Ya no va'],
]

// responderEspera escribe la respuesta en el estado (qdd lo hace aunque no haya sesión) y, si qdd trae un mensaje, se lo
// envía a la IA como atender.
async function responderEspera($, q, valor) {
  if (ocupado) return
  ocupado = true
  confirmando = null
  const bin = await binario($)
  let r = null
  try {
    const salida = await $.process.run([bin, 'consola', 'pregunta', 'responder', q.pregunta, valor], { timeoutMs: TOPE_MS })
    r = salida.exitCode === 0 ? JSON.parse(salida.stdout || '{}') : null
    resultado = { titulo: q.donde, ok: false, texto: ((salida.stdout || '') + (salida.stderr || '')).trim() || 'sin salida', zona: 'pedidos' }
  } catch (err) {
    resultado = { titulo: q.donde, ok: false, texto: String(err?.message ?? err), zona: 'pedidos' }
  }
  if (r) {
    resultado = { titulo: q.donde, ok: true, texto: r.aplicado || 'respondida', zona: 'pedidos' }
    if (r.mensaje) $.prompt.submit({ text: r.mensaje }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  }
  ocupado = false
  $.ui.invalidate('ui.render')
}

// tuyasVisibles: la persona desplegó las tareas ocultas que la esperan (FND-296).
let tuyasVisibles = false
function verLasTuyas($) {
  tuyasVisibles = true
  $.ui.invalidate('ui.render')
}

// acciones: las herramientas del proyecto en una fila de botones (FND-090); el comando que corre cada una se ve al
// confirmarla. «Abrir carpeta» va arriba, junto a la carpeta, cada ✕ en la fila de su tarea y los pedidos en «Para ti».
// Solo los tipos que se dibujan aquí y con tecla: uno que este panel no conoce no sale como «undefined» (FND-092).
function acciones(Box, Text, Button, $, todas, ancho) {
  const conocidas = todas.filter((a) => (a.tipo === 'aprobar' && !a.turno) || a.tipo === 'comando')
  const todasTeclas = teclas(conocidas)
  const lista = conocidas.filter((a) => todasTeclas[a.id])
  if (lista.length === 0) return []
  const asignadas = teclas(lista)
  const botones = lista.map((a) => Button({ key: 'b-' + a.id, label: asignadas[a.id] + '  ' + a.etiqueta, hotkey: asignadas[a.id], onPress: () => pedir($, a) }))
  return [
    separador(Box, Text, 't-acciones', 'Acciones', undefined, '', ancho),
    Box({ key: 'botones', flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: botones }),
    ...enZona(Box, Text, Button, $, 'acciones'),
  ]
}

// pie: cómo se usa lo que no tiene tecla, en una línea atenuada.
function pie(Text) {
  return Text({ key: 'pie', dimColor: true, size: 'caption', wrap: 'wrap', children: ['nombre → ¿cómo vamos? · ⏳/❌ → la IA · foco: /tareas'] })
}

function sinEstado(Box, Text, motivo) {
  return Box({
    key: 'sin-estado',
    flexDirection: 'column',
    children: [
      Text({ dimColor: true, wrap: 'wrap', children: [motivo || 'No hay tareas en este proyecto.'] }),
      Text({ dimColor: true, wrap: 'wrap', children: ['Las etapas son las columnas del tablero: elige las tuyas.'] }),
    ],
  })
}

// ── Ninguna vista deja el panel en negro (FND-189) ──────────────────────────────────────────────────────────────────
// Un qdd anterior entregó "entradas": null y vistaBlueprints lanzó: el render entero falló y el panel quedó en negro.
// Cada vista se dibuja protegida: si lanza, se ve «✗ La vista X falló», se puede volver al tablero (o reintentar) y la
// falla queda una vez en 'qdd incidentes', con solo el mensaje y los nombres de las funciones del panel.
const caidas = new Set()

function dibujar($, Box, Text, Button, Input, Select, ancho) {
  const vista = config ? ['configuracion', 'Configuración'] : bps ? ['blueprints', 'Blueprints'] : proyectos ? ['proyectos', 'Proyectos'] : ['tareas', 'Tareas']
  const marco = () => (datos ? [cabecera(Box, Text, Button, $, datos.estado, datos.acciones || [])] : [])
  return protegida($, Box, Text, Button, vista, () => dibujarVista($, Box, Text, Button, Input, Select, ancho), marco)
}

// protegida dibuja la vista; si lanza, dibuja la falla debajo del marco (la cabecera con sus botones), si el marco se
// puede dibujar.
function protegida($, Box, Text, Button, [id, nombre], dibujarla, marco = () => []) {
  try {
    return dibujarla()
  } catch (err) {
    return vistaCaida($, Box, Text, Button, id, nombre, err, encima(marco))
  }
}

function encima(marco) {
  try {
    return marco()
  } catch {
    return []
  }
}

function vistaCaida($, Box, Text, Button, id, nombre, err, arriba) {
  const mensaje = String(err?.message ?? err).slice(0, 300)
  avisarCaida($, id, mensaje, err?.stack)
  const alTablero = id === 'configuracion' || id === 'blueprints' || id === 'proyectos'
  const volver = () => {
    if (alTablero) config = bps = proyectos = null
    $.ui.invalidate('ui.render')
  }
  return Box({
    flexDirection: 'column',
    children: [
      ...arriba,
      Text({ key: 'vista-caida', color: COLOR.falla, wrap: 'wrap', children: ['✗ La vista ' + nombre + ' falló: ' + mensaje] }),
      Text({ key: 'vista-caida-nota', dimColor: true, wrap: 'wrap', children: ['Quedó en qdd incidentes para arreglarla; el resto del panel sigue andando.'] }),
      Button({ key: 'vista-volver', label: alTablero ? '⏎ Volver al tablero' : '↻ Reintentar', plain: true, onPress: volver }),
    ],
  })
}

// avisarCaida deja la falla en 'qdd incidentes panel' una sola vez por vista y mensaje. De la pila van solo los nombres
// de las funciones: nada del proyecto.
function avisarCaida($, id, mensaje, pila) {
  const clave = id + '|' + mensaje
  if (caidas.has(clave)) return
  caidas.add(clave)
  const funciones = [...String(pila || '').matchAll(/at (?:async )?([\w$.]+) \(/g)].map((m) => m[1]).slice(0, 6)
  binario($)
    .then((bin) => $.process.run([bin, 'incidentes', 'panel', id, mensaje, ...funciones.flatMap((f) => ['--traza', f])], { timeoutMs: TOPE_MS }))
    .catch((err) => $.ui.log('qdd: no se registró la falla de la vista: ' + String(err?.message ?? err), { to: 'debug' }))
}

function dibujarVista($, Box, Text, Button, Input, Select, ancho) {
  if (!datos) return sinEstado(Box, Text, falla)
  const e = datos.estado
  const lista = datos.acciones || []
  if (config) return Box({ flexDirection: 'column', children: [cabecera(Box, Text, Button, $, e, lista), ...vistaConfig($, Box, Text, Button, Input, Select, ancho)] })
  if (bps) return Box({ flexDirection: 'column', children: [cabecera(Box, Text, Button, $, e, lista), ...vistaBlueprints($, Box, Text, Button, ancho)] })
  if (proyectos) return Box({ flexDirection: 'column', children: [cabecera(Box, Text, Button, $, e, lista), ...vistaProyectos($, Box, Text, Button, ancho)] })
  const cuerpo = e ? [tabla(Box, Text, Button, $, e, lista, ancho)] : [sinEstado(Box, Text, datos.motivo)]
  return Box({
    flexDirection: 'column',
    children: [
      cabecera(Box, Text, Button, $, e, lista),
      ...formularioFlujoNuevo($, Box, Text, Button, Input, PANE),
      ...cuerpo,
      ...paraTi(Box, Text, Button, $, lista, datos.esperas_persona || [], ancho, datos.otros || []),
      ...fallas(Box, Text, e?.fallas || [], ancho),
      ...acciones(Box, Text, Button, $, lista, ancho),
      Box({ marginTop: 1, children: [pie(Text)] }),
    ],
  })
}

// ── Atajo desde el chat (pedido del usuario, 2026-11-01) ─────────────────────────────────────────────────────────
// Sin mouse y en cualquier terminal: con el chat vacío, la tecla de lo que te espera (un pedido a, b, d…, una ficha
// 1…9) y Enter abren su confirmación en el panel con el foco en «s  Sí»; otro Enter aprueba y el teclado vuelve solo al
// chat. Solo se toma un mensaje que es exactamente esa tecla («a.» va a la IA). Para un solo paso, el terminal o el
// sistema puede mapear AltGr+letra (o lo que se quiera) a un carácter privado, U+E000 + la letra: el panel lo consume
// sin escribirlo. Probado en Claude Code 2.1.300: Alt+letra no llega a los mods y el texto descartado vuelve al chat
// después del hook, por eso el panel espera un instante antes de vaciarlo y tomar el foco.
const PRIVADO = 0xe000
const ESPERA_ATAJO_MS = 40

function atajoDe(texto) {
  if (!datos || !/^[a-z0-9]$/.test(texto)) return null
  const lista = datos.acciones || []
  const pedido = pedidos(lista).find((a) => a.tecla === texto && ejecutable(a))
  if (pedido) return pedido
  const fichas = lista.filter((a) => a.tipo === 'aprobar')
  const asignadas = teclas(fichas)
  return fichas.find((a) => asignadas[a.id] === texto) || null
}

// privadoDe: la letra de un carácter privado (U+E061 → «a»), o '' si no es uno.
function privadoDe(texto) {
  const cp = [...String(texto || '')].length === 1 ? texto.codePointAt(0) : 0
  if (cp < PRIVADO + 0x30 || cp > PRIVADO + 0x7a) return ''
  return String.fromCharCode(cp - PRIVADO)
}

function teclaDe(a) {
  if (a.tecla) return a.tecla
  return teclas((datos?.acciones || []).filter((x) => x.tipo === 'aprobar'))[a.id] || ''
}

// atajo deja la confirmación de a en el panel con el foco en «s  Sí». vaciar: tras un envío descartado, el chat
// todavía tiene la tecla y el motor no le da el foco al panel sobre un chat con texto.
async function atajo($, a, vaciar) {
  if (vaciar) await $.clock.sleep(ESPERA_ATAJO_MS)
  bps = null
  config = null
  proyectos = null
  pedir($, a)
  if (vaciar) await $.prompt.fill({ text: '', mode: 'replace' }).catch((err) => $.ui.log('no se vació el chat: ' + String(err?.message ?? err)))
  await $.ui.open({ id: PANE, title: TITULO, focus: true })
  if (confirmando?.id !== a.id) return
  const r = await $.ui.focus({ requestId: PANE, key: 'si' }).catch((err) => ({ deny: String(err?.message ?? err) }))
  if (r?.deny) $.ui.log('el panel no tomó el foco: ' + r.deny)
}

// ── Proyectos (RFC 0018) ──────────────────────────────────────────────────────────────────────────────────────
// Una fila por proyecto, con las mismas columnas, y el historial del que se elija. Las filas las calcula 'qdd consola
// proyectos --json': aquí solo se dibujan. Se lee al abrir la vista y con ↻; cerrada no gasta procesos. Es solo lectura
// y nada le escribe a la IA. null es «sin medir»: nunca se muestra un cero que no se midió.
let proyectos = null // null | { filas, aviso, falla, elegido }
const SIN_MEDIR = 'sin medir'
const SEPARA_PROY = '  '
const COL_PUNTAJE = 9
const COL_HACE = 11
const COL_FINDINGS = 9
const COL_ESPERAS = 11
const NOMBRE_MINIMO_PROY = 10
// El motor dibuja la tecla de un botón como «1: » antes de su texto: se reserva ese ancho, y una fila sin tecla deja el hueco.
const COL_TECLA_PROY = 3
const TECLAS_PROY = 9
const COLUMNAS_PROY_COMPLETAS = [COL_PUNTAJE, COL_HACE, COL_FINDINGS, COL_ESPERAS]
const COLUMNAS_PROY_ANGOSTAS = [COL_PUNTAJE, COL_ESPERAS]

async function abrirProyectos($) {
  proyectos = proyectos ? null : {}
  bps = null
  config = null
  if (proyectos) await leerProyectos($)
  $.ui.invalidate('ui.render')
}

async function leerProyectos($) {
  const bin = await binario($)
  try {
    const r = await $.process.run([bin, 'consola', 'proyectos', '--json'], { timeoutMs: TOPE_MS })
    const j = r.exitCode === 0 ? JSON.parse(r.stdout) : null
    if (!j) throw new Error(((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida')
    if (proyectos) proyectos = { ...proyectos, filas: j.proyectos || [], aviso: j.aviso || '', falla: '' }
  } catch (err) {
    if (proyectos) proyectos = { ...proyectos, falla: String(err?.message ?? err) }
  }
}

function elegirProyecto($, clave) {
  proyectos = { ...proyectos, elegido: proyectos.elegido === clave ? null : clave }
  $.ui.invalidate('ui.render')
}

function celdaProy(texto, n) {
  const corto = alAncho(texto, n)
  return corto + ' '.repeat(Math.max(0, n - anchoDe(corto)))
}

function medido(valor) {
  return valor === null || valor === undefined ? SIN_MEDIR : String(valor)
}

function esperasProy(f) {
  if (f.esperan === null || f.esperan === undefined || f.fallan === null || f.fallan === undefined) return SIN_MEDIR
  return '⏳ ' + f.esperan + ' ❌ ' + f.fallan
}

// filaProy une las celdas a su ancho. Lo angosto deja proyecto, puntaje y ⏳ y ❌: el resto se ve al elegir la fila.
function filaProy(conTecla, nombreFila, celdas, columnas, ancho) {
  const fijo = columnas.reduce((n, c) => n + c + SEPARA_PROY.length, COL_TECLA_PROY)
  const anchoNombre = Math.max(NOMBRE_MINIMO_PROY, ancho - fijo)
  return (conTecla ? '' : ' '.repeat(COL_TECLA_PROY)) + [celdaProy(nombreFila, anchoNombre), ...celdas.map((c, i) => celdaProy(c, columnas[i]))].join(SEPARA_PROY).trimEnd()
}

function vistaProyectos($, Box, Text, Button, ancho) {
  const titulo = separador(Box, Text, 't-proyectos', 'Proyectos', undefined, 'y cierra', ancho)
  if (proyectos.falla) return [titulo, Text({ key: 'proy-falla', color: COLOR.falla, wrap: 'wrap', children: ['✗ ' + proyectos.falla] })]
  if (!proyectos.filas) return [titulo, Text({ key: 'proy-leyendo', dimColor: true, children: ['leyendo…'] })]
  const aviso = proyectos.aviso ? [Text({ key: 'proy-aviso', color: COLOR.espera, wrap: 'wrap', children: ['⚠ ' + proyectos.aviso] })] : []
  if (proyectos.filas.length === 0) return [titulo, ...aviso, Text({ key: 'proy-vacio', dimColor: true, wrap: 'wrap', children: ['Todavía no hay proyectos registrados en este PC.'] })]
  const completas = ancho >= COLUMNAS_PROY_COMPLETAS.reduce((n, c) => n + c + SEPARA_PROY.length, COL_TECLA_PROY + NOMBRE_MINIMO_PROY)
  const columnas = completas ? COLUMNAS_PROY_COMPLETAS : COLUMNAS_PROY_ANGOSTAS
  const nombres = completas ? ['Puntaje', 'Hace', 'Findings', '⏳ y ❌'] : ['Puntaje', '⏳ y ❌']
  const cabeza = Text({ key: 'proy-cabeza', dimColor: true, size: 'caption', wrap: 'truncate-end', children: [filaProy(false, 'Proyecto', nombres, columnas, ancho)] })
  const filas = proyectos.filas.flatMap((f, i) => filaYDetalleProy($, Box, Text, Button, f, i, columnas, completas, ancho))
  return [titulo, ...aviso, Box({ key: 'proy-lista', flexDirection: 'column', marginTop: 1, children: [cabeza, ...filas] })]
}

// Cada fila lleva un número como tecla, porque sin ratón no se llega a ella: la flecha y Enter no mueven el foco en el
// panel. Las fichas usan los mismos números, pero sus botones no se dibujan mientras esta vista está abierta.
function filaYDetalleProy($, Box, Text, Button, f, i, columnas, completas, ancho) {
  const celdas = completas ? [medido(f.puntaje), f.hace || SIN_MEDIR, medido(f.findings_abiertos), esperasProy(f)] : [medido(f.puntaje), esperasProy(f)]
  const tecla = i < TECLAS_PROY ? String(i + 1) : ''
  // ⚑: las reglas de las IAs son de un qdd anterior (reglas_atrasadas); el detalle dice dónde.
  const nombre = (f.reglas_atrasadas || []).length ? '⚑ ' + f.nombre : f.nombre
  const texto = filaProy(Boolean(tecla), nombre, f.existe ? celdas : ['no existe'], columnas, ancho)
  const fila = Button({
    key: 'proy-' + f.clave,
    ...(tecla ? { hotkey: tecla } : {}),
    plain: true,
    onPress: () => elegirProyecto($, f.clave),
    children: [Text({ key: 'proy-texto-' + f.clave, dimColor: !f.existe, wrap: 'truncate-end', children: [texto] })],
  })
  if (proyectos.elegido !== f.clave) return [fila]
  return [fila, detalleProy(Box, Text, f)]
}

// detalleProy: el historial del proyecto elegido, lo más nuevo primero. Dos escalas no se comparan: se marca aparte.
function detalleProy(Box, Text, f) {
  const clave = 'proy-detalle-' + f.clave
  if (!f.existe) return Box({ key: clave, paddingLeft: 2, children: [Text({ dimColor: true, wrap: 'wrap', children: ['La carpeta ya no existe.'] })] })
  const titulo = (k, t) => Text({ key: k, dimColor: true, weight: 'semibold', size: 'caption', children: [t] })
  const abiertos = f.findings_abiertos === null || f.findings_abiertos === undefined ? 'findings ' + SIN_MEDIR : plural(f.findings_abiertos, 'finding abierto', 'findings abiertos')
  const puntajes = [...(f.puntajes || [])].reverse().map((p, i) => Text({ key: 'proy-p-' + i, wrap: 'wrap', children: [p.fecha + '  ' + p.puntaje + (p.otra_escala ? ' · otra escala, no se compara' : '')] }))
  const findings = [...(f.findings_por_fecha || [])].reverse().map((d, i) => Text({ key: 'proy-f-' + i, wrap: 'wrap', children: [d.fecha + '  ' + resumenFindings(d)] }))
  const sinFecha = f.findings_sin_fecha ? [Text({ key: 'proy-sin-fecha', dimColor: true, children: [f.findings_sin_fecha + ' sin fecha'] })] : []
  const sinFindings = f.findings_abiertos === null || f.findings_abiertos === undefined ? SIN_MEDIR : 'ninguno con fecha'
  const atrasadas = f.reglas_atrasadas || []
  const reglas = atrasadas.length ? [Text({ key: 'proy-reglas', color: COLOR.espera, wrap: 'wrap', children: ['Reglas para las IAs atrasadas en ' + atrasadas.join(', ') + ': qdd doctor --fix las renueva en ese proyecto (o qdd doctor --fix --todos en todos)'] })] : []
  return Box({
    key: clave,
    flexDirection: 'column',
    paddingLeft: 2,
    marginBottom: 1,
    children: [
      Text({ key: 'proy-resumen', dimColor: true, wrap: 'wrap', children: [f.nombre + ' · ' + (f.hace || 'puntaje ' + SIN_MEDIR) + ' · ' + abiertos] }),
      ...reglas,
      titulo('proy-t-puntajes', 'Puntajes por día'),
      ...(puntajes.length ? puntajes : [Text({ key: 'proy-puntajes-vacio', dimColor: true, children: [SIN_MEDIR] })]),
      titulo('proy-t-findings', 'Findings por fecha'),
      ...(findings.length || sinFecha.length ? findings : [Text({ key: 'proy-findings-vacio', dimColor: true, children: [sinFindings] })]),
      ...sinFecha,
    ],
  })
}

function resumenFindings(d) {
  const partes = [plural(d.abiertos, 'abierto', 'abiertos'), plural(d.cerrados, 'cerrado', 'cerrados')]
  if (d.sin_estado) partes.push(d.sin_estado + ' sin estado')
  return partes.join(' · ')
}

// ── Blueprints (pedido del usuario, 2026-11-01) ───────────────────────────────────────────────────────────────
// Los instalados y los disponibles, con sus cuentas, los da 'qdd consola blueprints --json' sin red ni IA. ↻ trae el
// catálogo; ⬆ Actualizar y ＋ Instalar son comandos de qdd que escriben el lockfile (con «s  Sí»); ✦ Aplicar es lo único
// que le escribe a la IA, con el mensaje que da qdd. Después de cada acción se relee y se dice cuántos cambiaron.
let bps = null // null | { inv, acciones, confirmando, resultado, falla }
const SIMBOLO_BP = { 'con-cambios': ['✦', COLOR.enCurso], 'solo-lock': ['⬆', COLOR.espera], 'sin-medir': ['?', undefined], 'al-dia': ['✓', COLOR.bien], disponible: ['＋', undefined] }
const ESTADO_BP = { 'con-cambios': 'cambia la receta', 'solo-lock': 'sin la IA', 'sin-medir': 'sin medir', 'al-dia': 'al día', disponible: 'disponible' }

async function abrirBlueprints($) {
  bps = bps ? null : {}
  config = null
  proyectos = null
  if (bps) await leerBlueprints($)
  $.ui.invalidate('ui.render')
}

async function leerBlueprints($) {
  const bin = await binario($)
  try {
    const r = await $.process.run([bin, 'consola', 'blueprints', '--json'], { timeoutMs: TOPE_MS })
    const j = r.exitCode === 0 ? JSON.parse(r.stdout) : null
    if (!j) throw new Error(((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida')
    const inv = j.inventario || {}
    if (bps) bps = { ...bps, inv: { ...inv, entradas: inv.entradas || [] }, acciones: j.acciones || [], falla: '' }
  } catch (err) {
    if (bps) bps = { ...bps, falla: String(err?.message ?? err) }
  }
}

function pedirBP($, a) {
  if (ocupado || !bps) return
  if (a.tipo === 'atender') return aplicarBP($, a)
  if (!a.confirmar) return correrBP($, a)
  bps = { ...bps, confirmando: a }
  $.ui.invalidate('ui.render')
}

// correrBP corre la acción con qdd, relee y compara: cuántas versiones nuevas trajo el catálogo, o cuántos blueprints
// se actualizaron o instalaron.
async function correrBP($, a) {
  const antes = bps.inv
  ocupado = true
  bps = { ...bps, confirmando: null, resultado: { ok: true, titulo: a.etiqueta, texto: 'ejecutando ' + a.detalle + '…' } }
  $.ui.invalidate('ui.render')
  const bin = await binario($)
  let r = null
  try {
    r = await $.process.run([bin, 'consola', 'accion', a.id, ...(a.confirmar ? ['--confirmado'] : [])], { timeoutMs: TOPE_ACCION_MS })
  } catch (err) {
    r = { exitCode: 1, stdout: '', stderr: String(err?.message ?? err) }
  }
  await leerBlueprints($)
  const salida = ((r.stdout || '') + (r.stderr || '')).trim().split('\n').slice(-LINEAS_RESULTADO).join('\n')
  const ok = r.exitCode === 0
  const resumen = ok ? cambiosBP(antes, bps?.inv, a.id === PREFIJO_BP + 'sync') : ''
  if (bps) bps = { ...bps, resultado: { ok, titulo: a.etiqueta, resumen, texto: salida || 'sin salida' } }
  ocupado = false
  $.ui.invalidate('ui.render')
}

async function aplicarBP($, a) {
  ocupado = true
  bps = { ...bps, confirmando: null }
  const bin = await binario($)
  let texto = ''
  let resultado = { ok: false, titulo: a.etiqueta, texto: 'sin salida' }
  try {
    const r = await $.process.run([bin, 'consola', 'accion', a.id], { timeoutMs: TOPE_MS })
    texto = r.exitCode === 0 ? (r.stdout || '').trim() : ''
    resultado = { ok: false, titulo: a.etiqueta, texto: ((r.stdout || '') + (r.stderr || '')).trim() || 'sin salida' }
  } catch (err) {
    resultado = { ok: false, titulo: a.etiqueta, texto: String(err?.message ?? err) }
  }
  if (texto) {
    resultado = { ok: true, titulo: a.etiqueta, texto: '→ enviado a la IA' }
    $.prompt.submit({ text: texto }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  }
  if (bps) bps = { ...bps, resultado }
  ocupado = false
  $.ui.invalidate('ui.render')
}

const PREFIJO_BP = 'blueprint:'

// cambiosBP: tras ↻, cuántas versiones nuevas hay y qué se puede tomar; tras actualizar o instalar, cuántos cambiaron.
function cambiosBP(antes, despues, esSync) {
  if (!despues) return ''
  const previas = new Map((antes?.entradas || []).map((e) => [e.id, e]))
  if (esSync) {
    const nuevas = despues.entradas.filter((e) => e.publicada && previas.get(e.id)?.publicada !== e.publicada).length
    return [plural(nuevas, 'versión nueva', 'versiones nuevas'), despues.sin_ia + (despues.sin_ia === 1 ? ' se actualiza' : ' se actualizan') + ' sin la IA', plural(despues.con_ia, 'cambia la receta', 'cambian la receta')].join(' · ')
  }
  const actualizados = despues.entradas.filter((e) => e.instalada && previas.get(e.id)?.instalada && previas.get(e.id).instalada !== e.instalada).length
  const instalados = despues.entradas.filter((e) => e.instalada && !previas.get(e.id)?.instalada).length
  return [plural(actualizados, 'actualizado', 'actualizados'), plural(instalados, 'instalado', 'instalados')].join(' · ')
}

function plural(n, uno, varios) {
  return n + ' ' + (n === 1 ? uno : varios)
}

function vistaBlueprints($, Box, Text, Button, ancho) {
  const titulo = separador(Box, Text, 't-blueprints', 'Blueprints', undefined, 'p cierra', ancho)
  if (!bps.inv && !bps.falla) return [titulo, Text({ key: 'bp-leyendo', dimColor: true, children: ['leyendo…'] })]
  if (!bps.inv) return [titulo, Text({ key: 'bp-falla', color: COLOR.falla, wrap: 'wrap', children: ['✗ ' + bps.falla] })]
  const inv = bps.inv
  const acciones = bps.acciones || []
  const deEntrada = (id) => acciones.filter((a) => a.id.endsWith(':' + id) && a.id !== PREFIJO_BP + 'sync')
  const cuentas = [plural(inv.instalados, 'instalado', 'instalados'), inv.sin_ia + ' sin IA', inv.con_ia + ' con IA', plural(inv.disponibles, 'disponible', 'disponibles')].join(' · ')
  const generales = acciones.filter((a) => a.id === PREFIJO_BP + 'sync' || a.id === PREFIJO_BP + 'actualizar-sin-ia')
  const teclaGeneral = { [PREFIJO_BP + 'sync']: 'r', [PREFIJO_BP + 'actualizar-sin-ia']: 'u' }
  const botones = generales.map((a) => (bps.confirmando?.id === a.id ? confirmarBP($, Box, Text, Button) : Button({ key: 'bp-' + a.id, label: teclaGeneral[a.id] + '  ' + a.etiqueta, hotkey: teclaGeneral[a.id], plain: true, onPress: () => pedirBP($, a) })))
  const problemas = (inv.problemas || []).map((p, i) => Text({ key: 'bp-problema-' + i, color: COLOR.espera, wrap: 'wrap', children: ['⚠ ' + p] }))
  const grupos = [
    ['Para actualizar', inv.entradas.filter((e) => e.estado === 'con-cambios' || e.estado === 'solo-lock')],
    ['Instalados', inv.entradas.filter((e) => e.estado === 'al-dia' || e.estado === 'sin-medir')],
    ['Disponibles', inv.entradas.filter((e) => e.estado === 'disponible')],
  ].filter(([, es]) => es.length > 0)
  const cuerpo = grupos.flatMap(([nombre, es]) => [
    Text({ key: 'bp-g-' + nombre, dimColor: true, weight: 'semibold', size: 'caption', children: [nombre] }),
    ...es.map((e) => filaBP($, Box, Text, Button, e, deEntrada(e.id))),
  ])
  return [
    titulo,
    Text({ key: 'bp-cuentas', wrap: 'wrap', children: [cuentas] }),
    ...problemas,
    Box({ key: 'bp-generales', flexDirection: 'column', marginTop: 1, children: [Box({ flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: botones })] }),
    ...resultadoBP(Box, Text),
    Box({ key: 'bp-lista', flexDirection: 'column', marginTop: 1, rowGap: 1, children: cuerpo }),
  ]
}

// filaBP: el símbolo y el nombre, las versiones y el estado; debajo, por qué cambió la receta y sus botones.
function filaBP($, Box, Text, Button, e, acciones) {
  const [simbolo, color] = SIMBOLO_BP[e.estado] || ['·', undefined]
  const versiones = e.instalada && e.publicada && e.instalada !== e.publicada ? e.instalada + ' → ' + e.publicada : e.instalada || e.publicada || ''
  const confirma = acciones.find((a) => bps.confirmando?.id === a.id)
  const botones = confirma
    ? [confirmarBP($, Box, Text, Button)]
    : [Box({ flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, children: acciones.map((a) => Button({ key: 'bp-' + a.id, label: a.etiqueta.replace(/ «[^»]*»/, ''), plain: true, onPress: () => pedirBP($, a) })) })]
  return Box({
    key: 'bp-' + e.id,
    flexDirection: 'column',
    children: [
      Box({
        flexDirection: 'row',
        columnGap: 1,
        children: [
          Text({ color, dimColor: !color, children: [simbolo] }),
          Text({ weight: 'bold', wrap: 'truncate-end', children: [e.nombre || e.id] }),
          Text({ dimColor: true, wrap: 'truncate-end', children: [versiones + ' · ' + (ESTADO_BP[e.estado] || e.estado)] }),
        ],
      }),
      ...(e.razones?.length ? [Text({ dimColor: true, size: 'caption', wrap: 'wrap', children: ['  ' + e.razones.join(' · ')] })] : []),
      ...(acciones.length ? [Box({ paddingLeft: 2, children: botones })] : []),
    ],
  })
}

function confirmarBP($, Box, Text, Button) {
  const a = bps.confirmando
  return Box({
    key: 'bp-confirmar',
    flexDirection: 'column',
    borderStyle: 'single',
    borderColor: COLOR.espera,
    paddingX: 1,
    children: [
      Text({ color: COLOR.espera, dimColor: true, size: 'caption', children: ['Escribe en el proyecto'] }),
      Text({ color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: ['¿' + a.etiqueta + '?'] }),
      Text({ mono: true, wrap: 'wrap', children: ['Ejecutará: ' + a.detalle] }),
      Box({
        flexDirection: 'row',
        columnGap: 2,
        marginTop: 1,
        children: [
          Button({ key: 'bp-si', label: 's  Sí', hotkey: 's', variant: 'primary', onPress: () => correrBP($, a) }),
          Button({
            key: 'bp-no',
            label: 'n  No',
            hotkey: 'n',
            onPress: () => {
              bps = { ...bps, confirmando: null }
              $.ui.invalidate('ui.render')
            },
          }),
        ],
      }),
    ],
  })
}

function resultadoBP(Box, Text) {
  const r = bps.resultado
  if (!r) return []
  const tinte = r.ok ? COLOR.bien : COLOR.falla
  return [
    Box({
      key: 'bp-resultado',
      flexDirection: 'column',
      borderStyle: 'single',
      borderColor: tinte,
      borderDimColor: true,
      paddingX: 1,
      marginTop: 1,
      children: [
        Text({ color: tinte, weight: 'semibold', wrap: 'wrap', children: [(r.ok ? '✓ ' : '✗ ') + r.titulo] }),
        ...(r.resumen ? [Text({ key: 'bp-resumen', wrap: 'wrap', children: [r.resumen] })] : []),
        Text({ dimColor: true, size: 'caption', wrap: 'wrap', children: [r.texto] }),
      ],
    }),
  ]
}

// ── Herramientas del proyecto (RFC 0011) ──────────────────────────────────────────────────────────────────────────
// Cada herramienta guardada (.qdd/herramientas/<id>.yaml) es su propio panel, 'qdd-herr-<id>', con su nombre como
// pestaña. Sus acciones son botones; cada una abre sus campos y ▶ Correr, que pide 'qdd herramienta correr' (sin shell:
// cada campo llega como un argumento). La salida va debajo: completa al terminar (una-vez) o mientras corre, hasta
// ■ Detener (en-vivo). Usarla no le pide nada a la IA. Config, en el panel de tareas, las lista para abrirlas o
// quitarlas y guía para agregar una: la IA arma su definición una vez, con el mensaje que da qdd, y QDD la valida, la
// prueba y la guarda. La lógica vive en la CLI; el panel solo dibuja y pide.
const PANE_HERRAMIENTA = 'qdd-herr-'
const TOPE_HERRAMIENTA_MS = 600000
const LINEAS_SALIDA = 2000
// BYTES_SALIDA: una salida sin saltos de línea (una barra de progreso) también tiene tope, y menor a los 100.000 caracteres
// que Claude Code dibuja de un texto: de ahí para abajo se cortaría justo lo último. REFRESCO_SALIDA_MS: una herramienta
// ruidosa no redibuja por cada trozo.
const BYTES_SALIDA = 64 * 1024
const REFRESCO_SALIDA_MS = 100
const CADA_LECTURAS = 5 // las herramientas se releen cada 5 lecturas del panel (10 s)
let herramientas = []
let firmaHerramientas = ''
let lecturas = 0
let herramientasEnPanel = false // el JSON del panel las trae: no hace falta «herramienta listar»
let config = null // null | { vista: 'lista' | 'agregar' | 'ia', candidatos, elegido, quitando, guardada, aviso }
const sesionesHerr = {} // id → { accion, valores, confirmando, aviso, corrida, salida, fin }

function sesionHerr(id) {
  if (!sesionesHerr[id]) sesionesHerr[id] = { accion: '', valores: {}, confirmando: false, aviso: '', corrida: null, salida: '', fin: null }
  return sesionesHerr[id]
}

// leerHerramientas pide el listado a qdd. Una que apareció mientras la IA la configuraba cierra el paso 5 y queda como
// pestaña; una que ya no está cierra su pestaña. Un qdd sin 'herramienta' deja la lista vacía.
async function leerHerramientas($) {
  const bin = await binario($)
  let lista = herramientas
  try {
    const r = await $.process.run([bin, 'herramienta', 'listar', '--json'], { timeoutMs: TOPE_MS })
    lista = r.exitCode === 0 ? JSON.parse(r.stdout).herramientas || [] : []
  } catch {
    lista = []
  }
  await aplicarHerramientas($, lista)
}

async function aplicarHerramientas($, lista) {
  const huella = JSON.stringify(lista)
  if (huella === firmaHerramientas) return
  firmaHerramientas = huella
  const antes = herramientas
  herramientas = lista
  const nuevas = lista.filter((h) => !antes.some((x) => x.id === h.id))
  if (config?.vista === 'ia' && nuevas.length > 0) {
    const guardada = nuevas.find((h) => h.comando.join(' ') === config.elegido) || nuevas[0]
    config = { vista: 'lista', guardada: guardada.nombre }
    await abrirHerramienta($, guardada)
  }
  for (const h of antes) {
    if (lista.some((x) => x.id === h.id)) continue
    delete sesionesHerr[h.id]
    await $.ui.close({ id: PANE_HERRAMIENTA + h.id }).catch(() => {})
  }
  $.ui.invalidate('ui.render')
}

async function abrirHerramienta($, h) {
  await $.ui.open({ id: PANE_HERRAMIENTA + h.id, title: h.nombre })
}

async function abrirHerramientas($) {
  for (const h of herramientas) await abrirHerramienta($, h)
}

function valorDe(s, c) {
  const v = s.valores[c.id]
  return v === undefined || v === '' ? c.por_defecto || '' : v
}

function elegirAccion($, id, accion) {
  const s = sesionHerr(id)
  if (s.corrida) return
  s.accion = accion
  s.valores = {}
  s.confirmando = false
  s.aviso = ''
  $.ui.invalidate('ui.render')
}

// correrHerramienta: lo requerido primero; lo que pide confirmar, después del «s  Sí». Solo van los campos con valor:
// qdd pone los por_defecto y vuelve a validar todo.
async function correrHerramienta($, id, confirmado) {
  const h = herramientas.find((x) => x.id === id)
  const s = sesionHerr(id)
  const a = h?.acciones.find((x) => x.id === s.accion)
  if (!a || s.corrida || h.aviso) return
  const falta = (a.campos || []).find((c) => c.requerido && !valorDe(s, c))
  s.aviso = falta ? 'falta «' + (falta.nombre || falta.id) + '»' : ''
  s.confirmando = !falta && a.confirmar && !confirmado
  $.ui.invalidate('ui.render')
  if (falta || s.confirmando) return
  const valores = (a.campos || []).filter((c) => (s.valores[c.id] ?? '') !== '').map((c) => c.id + '=' + s.valores[c.id])
  const argv = [await binario($), 'herramienta', 'correr', h.id, a.id, ...valores, ...(a.confirmar ? ['--si'] : [])]
  const corrida = { nombre: a.nombre, enVivo: a.modo === 'en-vivo', detenida: false, stream: null }
  s.corrida = corrida
  s.salida = ''
  s.fin = null
  $.ui.invalidate('ui.render')
  if (corrida.enVivo) {
    void enVivo($, s, corrida, argv)
    return
  }
  let fin = { ok: false }
  try {
    const r = await $.process.run(argv, { timeoutMs: TOPE_HERRAMIENTA_MS })
    s.salida = recortar((r.stdout || '') + (r.stderr || ''))
    fin = { ok: r.exitCode === 0, codigo: r.exitCode }
  } catch (err) {
    s.salida = String(err?.message ?? err)
  }
  terminar($, s, corrida, fin)
}

// enVivo lee la salida mientras corre; ■ Detener corta el proceso (qdd detiene la herramienta y lo que lanzó).
async function enVivo($, s, corrida, argv) {
  let fin = { ok: false }
  try {
    const stream = $.process.spawn({ argv })
    corrida.stream = stream
    for await (const { text } of stream) {
      if (corrida.detenida) break
      s.salida = recortar(s.salida + text)
      refrescarSalida($, corrida)
    }
    if (!corrida.detenida) {
      const r = await stream.result
      fin = { ok: r.code === 0, codigo: r.code }
    }
  } catch (err) {
    if (!corrida.detenida) s.salida = recortar(s.salida + String(err?.message ?? err))
  }
  terminar($, s, corrida, fin)
}

// refrescarSalida dibuja el primer trozo en el acto y, después, lo que llegue como mucho cada REFRESCO_SALIDA_MS.
function refrescarSalida($, corrida) {
  if (corrida.refrescando) {
    corrida.porDibujar = true
    return
  }
  corrida.refrescando = true
  $.ui.invalidate('ui.render')
  $.clock
    .sleep(REFRESCO_SALIDA_MS)
    .then(() => {
      corrida.refrescando = false
      if (!corrida.porDibujar) return
      corrida.porDibujar = false
      refrescarSalida($, corrida)
    })
    .catch((err) => $.ui.log('no se refrescó la salida: ' + String(err?.message ?? err)))
}

function detener($, s) {
  const corrida = s.corrida
  if (!corrida?.enVivo) return
  corrida.detenida = true
  corrida.stream?.return(undefined).catch(() => {})
  terminar($, s, corrida, { detenida: true })
}

// terminar cierra la corrida, salvo que ya la haya cerrado ■ o que otra la haya reemplazado.
function terminar($, s, corrida, fin) {
  if (s.corrida !== corrida) return
  s.corrida = null
  s.fin = { ...fin, nombre: corrida.nombre }
  $.ui.invalidate('ui.render')
}

// recortar deja lo último, hasta BYTES_SALIDA y LINEAS_SALIDA líneas: la salida no se guarda en disco.
function recortar(texto) {
  const acotado = texto.length > BYTES_SALIDA ? texto.slice(-BYTES_SALIDA) : texto
  const lineas = acotado.split('\n')
  return lineas.length > LINEAS_SALIDA ? lineas.slice(-LINEAS_SALIDA).join('\n') : acotado
}

function campoDe($, Input, Select, s, c) {
  const etiqueta = (c.nombre || c.id) + (c.requerido ? ' *' : '')
  const guardar = (v) => {
    s.valores[c.id] = v
    $.ui.invalidate('ui.render')
  }
  if (c.tipo === 'opcion' || c.tipo === 'si-no') {
    const opciones = c.tipo === 'si-no' ? [{ value: 'no', label: 'no' }, { value: 'si', label: 'sí' }] : c.opciones.map((o) => ({ value: o, label: o }))
    const vacia = c.tipo === 'opcion' && !c.por_defecto ? [{ value: '', label: '—' }] : []
    return Select({ key: 'h-campo-' + c.id, label: etiqueta, options: [...vacia, ...opciones], value: valorDe(s, c) || (c.tipo === 'si-no' ? 'no' : ''), onSelect: guardar })
  }
  return Input({ key: 'h-campo-' + c.id, label: etiqueta, placeholder: c.tipo === 'numero' ? 'un número' : c.por_defecto || '', value: s.valores[c.id] ?? '', submitLabel: 'listo', onInput: guardar, onSubmit: guardar })
}

// formulario: los campos de la acción elegida, ▶ Correr o su «¿Seguro?», y lo que falta.
function formulario($, Box, Text, Button, Input, Select, h, s, a) {
  const campos = (a.campos || []).map((c) => campoDe($, Input, Select, s, c))
  const aviso = s.aviso ? [Text({ key: 'h-aviso', color: COLOR.espera, wrap: 'wrap', children: [s.aviso] })] : []
  const no = () => {
    s.confirmando = false
    $.ui.invalidate('ui.render')
  }
  const confirmar = Box({
    key: 'h-confirmar',
    flexDirection: 'column',
    borderStyle: 'single',
    borderColor: COLOR.espera,
    paddingX: 1,
    children: [
      Text({ color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: ['¿Seguro? ' + a.nombre] }),
      Box({
        flexDirection: 'row',
        columnGap: 2,
        children: [
          Button({ key: 'h-si', label: 's  Sí', hotkey: 's', variant: 'primary', onPress: () => correrHerramienta($, h.id, true) }),
          Button({ key: 'h-no', label: 'n  No', hotkey: 'n', onPress: no }),
        ],
      }),
    ],
  })
  const boton = h.aviso || s.corrida ? [] : [Button({ key: 'h-correr', label: 'r  ▶ Correr', hotkey: 'r', variant: 'primary', onPress: () => correrHerramienta($, h.id, false) })]
  return [Box({ key: 'h-form', flexDirection: 'column', rowGap: 1, marginTop: 1, children: [...campos, ...aviso, ...(s.confirmando ? [confirmar] : boton)] })]
}

// salidaDe: la corrida en curso o la última, con su salida debajo.
function salidaDe($, Box, Text, Button, s) {
  if (!s.corrida && !s.fin) return []
  const cabeza = s.corrida
    ? Text({ key: 'h-estado', dimColor: true, children: ['⟳ ' + s.corrida.nombre + ' · corriendo…'] })
    : s.fin.detenida
      ? Text({ key: 'h-estado', dimColor: true, children: ['■ ' + s.fin.nombre + ' · detenida'] })
      : Text({ key: 'h-estado', color: s.fin.ok ? COLOR.bien : COLOR.falla, weight: 'semibold', children: [(s.fin.ok ? '✓ ' : '✗ ') + s.fin.nombre + (s.fin.ok || s.fin.codigo === undefined ? '' : ' · salió con ' + s.fin.codigo)] })
  const detenerla = s.corrida?.enVivo ? [Button({ key: 'h-detener', label: 'd  ■ Detener', hotkey: 'd', onPress: () => detener($, s) })] : []
  const texto = s.salida.replace(/\n+$/, '')
  return [
    Box({ key: 'h-cabeza-salida', flexDirection: 'row', justifyContent: 'space-between', columnGap: 2, marginTop: 1, children: [cabeza, ...detenerla] }),
    ...(texto ? [Box({ key: 'h-salida', borderStyle: 'single', borderDimColor: true, paddingX: 1, children: [Text({ key: 'h-salida-texto', mono: true, wrap: 'wrap', children: [texto] })] })] : []),
  ]
}

function dibujarHerramienta($, Box, Text, Button, Input, Select, id) {
  const h = herramientas.find((x) => x.id === id)
  if (!h) return Text({ dimColor: true, wrap: 'wrap', children: ['Esta herramienta ya no está en el proyecto. Config, en el panel de tareas, lista las que hay.'] })
  const s = sesionHerr(id)
  const a = h.acciones.find((x) => x.id === s.accion)
  const botones = h.acciones.map((x, i) =>
    Button({ key: 'h-accion-' + x.id, label: (i < 9 ? i + 1 + '  ' : '') + x.nombre, ...(i < 9 ? { hotkey: String(i + 1) } : {}), variant: x.id === s.accion ? 'primary' : undefined, onPress: () => elegirAccion($, id, x.id) }),
  )
  return Box({
    flexDirection: 'column',
    children: [
      Text({ key: 'h-nombre', weight: 'bold', size: 'title', children: [h.nombre] }),
      ...(h.descripcion ? [Text({ key: 'h-desc', dimColor: true, wrap: 'wrap', children: [h.descripcion] })] : []),
      ...(h.aviso ? [Text({ key: 'h-falta', color: COLOR.espera, wrap: 'wrap', children: ['⚠ ' + h.aviso] })] : []),
      Box({ key: 'h-acciones', flexDirection: 'row', flexWrap: 'wrap', columnGap: 2, marginTop: 1, children: botones }),
      ...(a ? formulario($, Box, Text, Button, Input, Select, h, s, a) : [Text({ key: 'h-elige', dimColor: true, size: 'caption', children: ['Elige una acción.'] })]),
      ...salidaDe($, Box, Text, Button, s),
      Box({ marginTop: 1, children: [Text({ key: 'h-pie', dimColor: true, italic: true, size: 'caption', wrap: 'wrap', children: ['corre en el proyecto, sin IA · ' + h.comando.join(' ')] })] }),
    ],
  })
}

// Config (en el panel de tareas): las herramientas del proyecto y el paso a paso para agregar una.
async function abrirConfig($) {
  config = config ? null : { vista: 'lista' }
  bps = null
  proyectos = null
  baulDeConfig = { ...baulDeConfig, form: null, quitando: '', aviso: '', hecho: '' }
  if (config) await Promise.all([leerHerramientas($), leerBaul($)])
  $.ui.invalidate('ui.render')
}

async function agregar($) {
  const bin = await binario($)
  let candidatos = []
  try {
    const r = await $.process.run([bin, 'herramienta', 'candidatos', '--json'], { timeoutMs: TOPE_MS })
    candidatos = r.exitCode === 0 ? JSON.parse(r.stdout) || [] : []
  } catch {
    candidatos = []
  }
  config = { vista: 'agregar', candidatos: candidatos.filter((c) => !c.agregada) }
  $.ui.invalidate('ui.render')
}

// partir lee lo que la persona escribió como argumentos: separados por espacios, con comillas para juntar.
function partir(texto) {
  return (String(texto).match(/"[^"]*"|'[^']*'|\S+/g) || []).map((p) => p.replace(/^(["'])(.*)\1$/, '$2'))
}

// elegir pide a qdd el mensaje para la IA (paso 2) y se lo envía: la IA lee su ayuda, propone sus acciones a la
// persona y la guarda con qdd. El panel sigue el listado hasta que aparece (paso 5).
async function elegir($, argv) {
  if (argv.length === 0) return
  const bin = await binario($)
  let texto = ''
  let aviso = ''
  try {
    const r = await $.process.run([bin, 'herramienta', 'configurar', ...argv], { timeoutMs: TOPE_MS })
    texto = r.exitCode === 0 ? (r.stdout || '').trim() : ''
    aviso = r.exitCode === 0 ? '' : (r.stderr || '').trim() || 'esta versión de qdd no trae «qdd herramienta»: actualiza qdd'
  } catch (err) {
    aviso = String(err?.message ?? err)
  }
  config = { vista: texto ? 'ia' : 'agregar', candidatos: config?.candidatos || [], elegido: argv.join(' '), aviso }
  if (texto) $.prompt.submit({ text: texto }).catch((err) => $.ui.log('no se envió a la IA: ' + String(err?.message ?? err)))
  $.ui.invalidate('ui.render')
}

async function quitar($, h) {
  const bin = await binario($)
  let aviso = ''
  try {
    const r = await $.process.run([bin, 'herramienta', 'quitar', h.id, '--si'], { timeoutMs: TOPE_MS })
    aviso = r.exitCode === 0 ? '' : ((r.stdout || '') + (r.stderr || '')).trim()
  } catch (err) {
    aviso = String(err?.message ?? err)
  }
  config = { vista: 'lista', aviso }
  await leerHerramientas($)
  $.ui.invalidate('ui.render')
}

function filaHerramienta($, Box, Text, Button, h) {
  return Box({
    key: 'h-fila-' + h.id,
    flexDirection: 'row',
    justifyContent: 'space-between',
    columnGap: 2,
    children: [
      Box({
        flexDirection: 'column',
        flexShrink: 1,
        children: [
          Text({ key: 'h-n-' + h.id, color: h.aviso ? COLOR.espera : undefined, weight: 'semibold', wrap: 'truncate-end', children: [h.nombre] }),
          Text({ key: 'h-d-' + h.id, dimColor: true, size: 'caption', wrap: 'truncate-end', children: [h.aviso ? '⚠ ' + h.aviso : h.acciones.length + (h.acciones.length === 1 ? ' acción' : ' acciones') + ' · ' + h.comando.join(' ')] }),
        ],
      }),
      Box({
        flexDirection: 'row',
        flexShrink: 0,
        columnGap: 2,
        children: [
          Button({ key: 'h-abrir-' + h.id, label: 'Abrir', plain: true, onPress: () => $.ui.open({ id: PANE_HERRAMIENTA + h.id, title: h.nombre, focus: true }) }),
          Button({
            key: 'h-quitar-' + h.id,
            label: 'Quitar',
            plain: true,
            onPress: () => {
              config = { vista: 'lista', quitando: h.id }
              $.ui.invalidate('ui.render')
            },
          }),
        ],
      }),
    ],
  })
}

function confirmarQuitar($, Box, Text, Button, h) {
  return Box({
    key: 'h-confirmar-quitar',
    flexDirection: 'column',
    borderStyle: 'single',
    borderColor: COLOR.espera,
    paddingX: 1,
    children: [
      Text({ color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: ['¿Quitar «' + h.nombre + '»?'] }),
      Text({ dimColor: true, wrap: 'wrap', children: ['Borra ' + h.archivo + ' y cierra su pestaña.'] }),
      Box({
        flexDirection: 'row',
        columnGap: 2,
        marginTop: 1,
        children: [
          Button({ key: 'h-si', label: 's  Sí', hotkey: 's', variant: 'primary', onPress: () => quitar($, h) }),
          Button({
            key: 'h-no',
            label: 'n  No',
            hotkey: 'n',
            onPress: () => {
              config = { vista: 'lista' }
              $.ui.invalidate('ui.render')
            },
          }),
        ],
      }),
    ],
  })
}

const PASOS = ['La IA lee su ayuda y propone sus acciones', 'Las aceptas o pides cambios, en la conversación', 'QDD la valida y corre su prueba de humo', 'Queda guardada como pestaña']

function vistaConfig($, Box, Text, Button, Input, Select, ancho) {
  const cancelar = Button({
    key: 'h-cancelar',
    label: 'Cancelar',
    plain: true,
    onPress: () => {
      config = { vista: 'lista' }
      $.ui.invalidate('ui.render')
    },
  })
  const aviso = config.aviso ? [Text({ key: 'h-config-aviso', color: COLOR.falla, wrap: 'wrap', children: [config.aviso] })] : []
  let cuerpo = []
  if (config.vista === 'lista') {
    const filas = herramientas.map((h) => (config.quitando === h.id ? confirmarQuitar($, Box, Text, Button, h) : filaHerramienta($, Box, Text, Button, h)))
    cuerpo = [
      ...(config.guardada ? [Text({ key: 'h-guardada', color: COLOR.bien, wrap: 'wrap', children: ['✓ ' + config.guardada + ' quedó guardada: ya es una pestaña'] })] : []),
      ...(filas.length ? filas : [Text({ key: 'h-vacio', dimColor: true, wrap: 'wrap', children: ['No hay herramientas. Agrega un ejecutable del proyecto (un simulador, un visor de logs, un migrador) y queda como pestaña.'] })]),
      Box({ key: 'h-agregar-fila', children: [Button({ key: 'h-agregar', label: '+ Agregar herramienta', variant: 'primary', onPress: () => agregar($) })] }),
    ]
  }
  if (config.vista === 'agregar') {
    const cands = (config.candidatos || []).map((c, i) => Button({ key: 'h-cand-' + i, label: c.comando.join(' ') + ' · ' + c.origen, plain: true, onPress: () => elegir($, c.comando) }))
    cuerpo = [
      Text({ key: 'h-paso-1', weight: 'semibold', wrap: 'wrap', children: ['1 · Elige un ejecutable del proyecto o escribe su ruta'] }),
      ...(cands.length ? [Box({ key: 'h-cands', flexDirection: 'column', children: cands })] : [Text({ key: 'h-sin-cands', dimColor: true, wrap: 'wrap', children: ['No encontré ejecutables en bin/, scripts/, cmd/*, target/release, package.json ni el Makefile.'] })]),
      Input({ key: 'h-ruta', label: 'Ruta', placeholder: './bin/mi-herramienta --flag', submitLabel: 'agregar', onSubmit: (v) => elegir($, partir(v)) }),
      cancelar,
    ]
  }
  if (config.vista === 'ia') {
    cuerpo = [
      Text({ key: 'h-paso-1', color: COLOR.bien, wrap: 'truncate-end', children: ['✓ 1 · ' + config.elegido] }),
      ...PASOS.map((p, i) => Text({ key: 'h-paso-' + (i + 2), dimColor: i > 0, color: i === 0 ? COLOR.espera : undefined, wrap: 'wrap', children: [(i === 0 ? '⟳ ' : '· ') + (i + 2) + ' · ' + p] })),
      cancelar,
    ]
  }
  // El baúl va primero (pedido de la persona, 2026-11-20: «en config debería estar el vault»): debajo de las
  // herramientas no se veía.
  return [
    ...(config.vista === 'lista' ? vistaBaul($, Box, Text, Button, Input, Select, ancho) : []),
    separador(Box, Text, 't-config', 'Herramientas del proyecto', undefined, 'k cierra', ancho),
    Box({ key: 'h-config', flexDirection: 'column', rowGap: 1, children: [...aviso, ...cuerpo] }),
  ]
}

// ── Baúl de accesos en Config (pedido de la persona, 2026-11-09: «el baúl de contraseñas se debe poder administrar
// desde config en el panel de la derecha: agregar, quitar, modificar»). El panel nunca ve un valor: la persona copia el
// token y «Pegar del portapapeles» le pide a qdd que lo lea, lo vacíe, lo pruebe con su API y lo guarde (eligió esa
// opción). Quitar pide «¿Seguro?» y corre con --si.
// El formulario pregunta lo que la persona sabe del acceso, no cómo lo guarda qdd (pedido de la persona, 2026-11-20:
// «correo … sitio seleccionable y si es otro que me pida la url, usuario o id de cuenta, pass o token, descripción
// opcional»). El nombre se arma solo (sitio-cuenta) y, con Dónde y la variable, queda en «Más opciones». Agregar nunca
// pisa otro acceso (--nuevo); modificar guarda los datos sin pedir el token (qdd baul editar) y cambia el nombre con
// qdd baul renombrar.
let baulDeConfig = { lista: null, falla: '', form: null, quitando: '', aviso: '', hecho: '', ocupado: false }
const LUGARES_BAUL = [{ value: 'llavero', label: 'llavero del sistema' }, { value: '1password', label: '1Password' }]
// AMBIENTES_BAUL y SITIOS_BAUL: los de un qdd anterior a «ambientes» y «sitios» en baul --json.
const AMBIENTES_BAUL = ['dev', 'qa', 'prod', 'global']
// CREDENCIALES_BAUL: las de un qdd anterior a «credenciales» en baul --json (contraste con estándares, 2026-11-26).
const CREDENCIALES_BAUL = ['token', 'password', 'ssh-key', 'oauth-client', 'certificate']
const SITIOS_BAUL = [
  { tipo: 'cloudflare', etiqueta: 'Cloudflare', host: 'cloudflare.com' },
  { tipo: 'github', etiqueta: 'GitHub', host: 'github.com' },
  { tipo: 'supabase', etiqueta: 'Supabase', host: 'supabase.com' },
  { tipo: 'resend', etiqueta: 'Resend', host: 'resend.com' },
  { tipo: 'aws-sso', etiqueta: 'AWS (perfil de SSO)', host: 'aws.amazon.com' },
]
const NOMBRE_BAUL = /^[a-z0-9][a-z0-9_-]{0,39}$/

async function leerBaul($) {
  const bin = await binario($)
  try {
    const r = await $.process.run([bin, 'baul', '--json'], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0) {
      baulDeConfig = { ...baulDeConfig, lista: null, falla: 'Esta versión de qdd no administra el baúl desde el panel: actualiza qdd.' }
      return
    }
    const d = JSON.parse(r.stdout)
    const lista = { tokens: d.tokens || [], tipos: d.tipos || [], ambientes: d.ambientes || AMBIENTES_BAUL, credenciales: d.credenciales || CREDENCIALES_BAUL, sitios: d.sitios || SITIOS_BAUL, portapapeles: Boolean(d.portapapeles) }
    baulDeConfig = { ...baulDeConfig, lista, falla: '' }
  } catch (err) {
    baulDeConfig = { ...baulDeConfig, lista: null, falla: 'No pude leer el baúl: ' + String(err?.message ?? err) }
  }
}

// correrBaul corre un subcomando del baúl y muestra su salida: ✓ en verde, el resto como aviso. Devuelve si salió bien.
async function correrBaul($, argv, despues = {}) {
  if (baulDeConfig.ocupado) return false
  baulDeConfig = { ...baulDeConfig, ocupado: true, aviso: '', hecho: '' }
  $.ui.invalidate('ui.render')
  const bin = await binario($)
  let aviso = ''
  let hecho = ''
  try {
    const r = await $.process.run([bin, 'baul', ...argv], { timeoutMs: TOPE_ACCION_MS })
    const lineas = ((r.stdout || '') + (r.stderr || '')).trim().split('\n').filter(Boolean)
    hecho = r.exitCode === 0 ? lineas.join('\n') || '✓ listo' : ''
    aviso = r.exitCode === 0 ? '' : lineas.join('\n') || 'qdd baul salió con ' + r.exitCode
  } catch (err) {
    aviso = String(err?.message ?? err)
  }
  baulDeConfig = { ...baulDeConfig, ...(aviso ? {} : despues), ocupado: false, aviso, hecho }
  await leerBaul($)
  $.ui.invalidate('ui.render')
  return !aviso
}

function cambiarBaul($, cambio) {
  baulDeConfig = { ...baulDeConfig, ...cambio }
  $.ui.invalidate('ui.render')
}

const hostDeUrl = (u) => String(u || '').trim().replace(/^[a-z]+:\/\//i, '').split(/[/?#]/)[0].toLowerCase()

// sitioDe: la etiqueta del sitio de un acceso (Cloudflare, o el host de la URL de uno «otro»).
function sitioDe(t, sitios) {
  const s = sitios.find((x) => x.tipo === t.tipo)
  if (s) return s.etiqueta
  return hostDeUrl(t.url) || t.tipo
}

const slug = (s) => slugDeGrupo(s || '')

// nombreSugerido: sitio-cuenta, con el ambiente si no es global. Si la cuenta es un ID largo (el de una cuenta de
// Cloudflare, un UUID), o no hay, va la parte del correo antes de la @: «cloudflare-02d7f74f…» no se lee.
const pareceId = (s) => /^[0-9a-f-]{16,}$/i.test(String(s || ''))

function nombreSugerido(f) {
  const host = hostDeUrl(f.url).split('.')
  const sitio = f.tipo === 'otro' ? host[Math.max(0, host.length - 2)] : f.tipo === 'aws-sso' ? 'aws' : f.tipo
  const usuario = String(f.correo || '').split('@')[0]
  const quien = f.cuenta && !(pareceId(f.cuenta) && usuario) ? f.cuenta : usuario
  const ambiente = f.ambiente && f.ambiente !== 'global' ? f.ambiente : ''
  return [sitio, quien, ambiente].map((x) => slug(x)).filter(Boolean).join('-').slice(0, 40).replace(/-+$/, '')
}

const nombreDelForm = (f) => (f.nombreEditado ? f.nombre : f.modo === 'modificar' ? f.original : nombreSugerido(f))

// faltaEnForm: lo que el formulario necesita antes de correr qdd ('' si nada).
function faltaEnForm(f) {
  const nombre = nombreDelForm(f)
  if (f.tipo === 'otro' && !hostDeUrl(f.url)) return 'falta la URL del sitio'
  if (f.modo === 'agregar' && !f.cuenta && !f.correo) return 'falta el usuario o el correo de la cuenta'
  if (f.modo === 'agregar' && !f.ambiente) return 'falta el ambiente: elige global solo si sirve en todos'
  if (f.vence && !/^\d{4}-\d{2}-\d{2}$/.test(String(f.vence).trim())) return 'la fecha de vencimiento va como AAAA-MM-DD (2027-01-31)'
  if (!NOMBRE_BAUL.test(nombre)) return 'el nombre «' + nombre + '» no vale: usa minúsculas, números, - y _ (en Más opciones)'
  if (f.modo === 'agregar' && baulDeConfig.lista.tokens.some((t) => t.nombre === nombre)) return 'ya tienes un acceso llamado «' + nombre + '»: para cambiar su token usa Modificar, o dale otro nombre en Más opciones'
  return ''
}

// datosDelForm: los flags de lo que la persona escribió. En modificar van todos, también vacíos, para que borrar un
// dato lo borre.
function datosDelForm(f) {
  const campos = [['correo', f.correo], ['cuenta', f.cuenta], ['descripcion', f.descripcion], ['ambiente', f.ambiente], ['vence', f.vence], ['credencial', f.credencial], ...(f.tipo === 'otro' ? [['url', f.url]] : [])]
  const datos = campos.filter(([, v]) => f.modo === 'modificar' || v).flatMap(([k, v]) => ['--' + k, String(v || '').trim()])
  return [...datos, ...listaDelForm(f, 'enlace', f.enlaces), ...listaDelForm(f, 'etiqueta', f.etiquetas)]
}

// listaDelForm: enlaces y etiquetas se escriben separados por espacios o comas y van como un flag cada uno. En
// modificar, una lista vaciada va como --etiqueta "" para que se borre.
function listaDelForm(f, flag, texto) {
  const valores = String(texto || '').split(/[\s,]+/).filter(Boolean)
  if (!valores.length) return f.modo === 'modificar' ? ['--' + flag, ''] : []
  return valores.flatMap((v) => ['--' + flag, v])
}

// renombrarSiCambio corre qdd baul renombrar si el nombre cambió. Devuelve si se puede seguir.
async function renombrarSiCambio($, f) {
  const nombre = nombreDelForm(f)
  if (f.modo !== 'modificar' || nombre === f.original) return true
  const hecho = await correrBaul($, ['renombrar', f.original, nombre])
  if (hecho && baulDeConfig.form) baulDeConfig.form = { ...baulDeConfig.form, original: nombre, nombreEditado: false }
  return hecho
}

async function pegarDelPortapapeles($) {
  const f = baulDeConfig.form
  const falta = faltaEnForm(f)
  if (falta) return cambiarBaul($, { aviso: '⚠ ' + falta, hecho: '' })
  if (!(await renombrarSiCambio($, f))) return
  const argv = ['guardar', nombreDelForm(baulDeConfig.form), '--tipo', f.tipo, '--en', f.en, '--portapapeles', ...(f.modo === 'agregar' ? ['--nuevo'] : []), ...(f.tipo === 'otro' && f.variable ? ['--variable', f.variable] : []), ...datosSinVacios(f)]
  return correrBaul($, argv, { form: null })
}

// datosSinVacios: guardar conserva lo que no se dice, así que no lleva los vacíos (borrar un dato es «Guardar cambios»).
const datosSinVacios = (f) => datosDelForm({ ...f, modo: 'agregar' })

// guardarCambios guarda los datos sin pedir el token: renombra si cambió el nombre y corre qdd baul editar.
async function guardarCambios($) {
  const f = baulDeConfig.form
  const falta = faltaEnForm(f)
  if (falta) return cambiarBaul($, { aviso: '⚠ ' + falta, hecho: '' })
  if (f.tipo !== f.tipoOriginal || f.en !== f.enOriginal) return cambiarBaul($, { aviso: '⚠ cambiar el sitio o dónde se guarda pide el token de nuevo: cópialo y usa «📋 Pegar token nuevo»', hecho: '' })
  if (!(await renombrarSiCambio($, f))) return
  return correrBaul($, ['editar', nombreDelForm(baulDeConfig.form), ...datosDelForm(f)], { form: null })
}

function formAgregar() {
  return { modo: 'agregar', paso: 'tipo', vistos: [], aviso: '', correo: '', tipo: 'cloudflare', url: '', cuenta: '', descripcion: '', ambiente: '', vence: '', credencial: '', enlaces: '', etiquetas: '', nombre: '', nombreEditado: false, en: 'llavero', variable: '', mas: false }
}

// formModificar abre en el resumen: todo respondido, y un clic en una respuesta vuelve a su pregunta. La URL cuenta
// como respondida solo en uno «otro»: si cambia a otro sitio, el asistente la pide.
function formModificar(t) {
  return {
    modo: 'modificar',
    paso: 'fin',
    vistos: ['tipo', ...(t.tipo === 'otro' ? ['url'] : []), 'correo', 'cuenta', 'descripcion', 'ambiente'],
    aviso: '',
    original: t.nombre,
    nombre: t.nombre,
    nombreEditado: false,
    correo: t.correo || '',
    tipo: t.tipo,
    tipoOriginal: t.tipo,
    url: t.url || '',
    cuenta: t.cuenta || '',
    descripcion: t.descripcion || '',
    ambiente: t.ambiente || '',
    credencial: t.credencial || '',
    enlaces: (t.enlaces || []).join(' '),
    etiquetas: (t.etiquetas || []).join(' '),
    vence: fechaCorta(t.vence_declarado),
    en: t.donde,
    enOriginal: t.donde,
    variable: t.variable || '',
    mas: false,
  }
}

function vistaBaul($, Box, Text, Button, Input, Select, ancho) {
  const b = baulDeConfig
  const titulo = separador(Box, Text, 't-baul', '🔑 Baúl de accesos', undefined, b.lista ? b.lista.tokens.length + (b.lista.tokens.length === 1 ? ' acceso' : ' accesos') : '', ancho)
  if (!b.lista) return [titulo, Text({ key: 'b-falla', color: COLOR.espera, wrap: 'wrap', children: [b.falla || 'Leyendo el baúl…'] })]
  const resultado = [
    ...(b.ocupado ? [Text({ key: 'b-ocupado', color: COLOR.enCurso, children: ['⟳ qdd está en eso…'] })] : []),
    ...(b.hecho ? [Text({ key: 'b-hecho', color: COLOR.bien, wrap: 'wrap', children: [b.hecho] })] : []),
    ...(b.aviso ? [Text({ key: 'b-aviso', color: COLOR.falla, wrap: 'wrap', children: [b.aviso] })] : []),
    ...(b.pista ? [Text({ key: 'b-pista-foco', color: COLOR.espera, wrap: 'wrap', children: [b.pista] })] : []),
  ]
  if (b.form) return [titulo, Box({ key: 'b-cuerpo', flexDirection: 'column', rowGap: 1, children: [...resultado, ...formularioBaul($, { Box, Text, Button, Input, Select }, b)] })]
  const filas = b.lista.tokens.map((t) => (b.quitando === t.nombre ? confirmarQuitarToken($, Box, Text, Button, t) : filaToken($, Box, Text, Button, t, b.lista.sitios)))
  const vacio = Text({ key: 'b-vacio', dimColor: true, wrap: 'wrap', children: ['El baúl está vacío. Guarda aquí los tokens y contraseñas que usa la IA (Cloudflare, GitHub, Supabase…): nunca los pegues en el chat.'] })
  const agregar = Box({ key: 'b-agregar-fila', children: [Button({ key: 'b-agregar', label: '+ Agregar acceso', variant: 'primary', onPress: () => abrirFormBaul($, formAgregar()) })] })
  return [titulo, Box({ key: 'b-cuerpo', flexDirection: 'column', rowGap: 1, children: [...resultado, ...(filas.length ? filas : [vacio]), agregar] })]
}

const fechaCorta = (iso) => (iso ? String(iso).slice(0, 10) : '')

function detalleDeToken(t, sitios) {
  const ambiente = t.ambiente && t.ambiente !== 'global' ? t.ambiente : ''
  const vence = t.vence || t.vence_declarado
  const partes = [sitioDe(t, sitios), pareceId(t.cuenta) ? String(t.cuenta).slice(0, 8) + '…' : t.cuenta, t.correo, ambiente, t.descripcion, t.credencial, ...(t.etiquetas || []).map((e) => '#' + e), t.direccion, t.donde, vence ? 'vence ' + fechaCorta(vence) : '', t.usado ? 'usado ' + fechaCorta(t.usado) : 'sin usar']
  return partes.filter(Boolean).join(' · ')
}

// filaToken: el nombre con sus botones, y los datos en la línea de abajo, a todo el ancho (al lado de los botones el
// correo se cortaba, 2026-11-20).
function filaToken($, Box, Text, Button, t, sitios) {
  const color = t.rechazado ? COLOR.falla : COLOR.secundario
  const detalle = t.rechazado ? 'RECHAZADO por su API: modifícalo con un token vigente · ' + sitioDe(t, sitios) : detalleDeToken(t, sitios)
  return Box({
    key: 'b-fila-' + t.nombre,
    flexDirection: 'column',
    children: [
      Box({
        flexDirection: 'row',
        justifyContent: 'space-between',
        columnGap: 2,
        children: [
          Text({ key: 'b-n-' + t.nombre, weight: 'bold', color: t.rechazado ? COLOR.falla : COLOR.texto, wrap: 'truncate-end', children: [t.nombre] }),
          Box({
            flexDirection: 'row',
            flexShrink: 0,
            columnGap: 2,
            children: [
              Button({ key: 'b-verificar-' + t.nombre, label: 'Verificar', plain: true, dimColor: true, onPress: () => correrBaul($, ['verificar', t.nombre]) }),
              Button({ key: 'b-modificar-' + t.nombre, label: 'Modificar', plain: true, onPress: () => abrirFormBaul($, formModificar(t)) }),
              Button({ key: 'b-quitar-' + t.nombre, label: 'Quitar', plain: true, onPress: () => cambiarBaul($, { quitando: t.nombre, aviso: '', hecho: '' }) }),
            ],
          }),
        ],
      }),
      Text({ key: 'b-d-' + t.nombre, color, size: 'caption', wrap: 'wrap', children: [detalle] }),
    ],
  })
}

function confirmarQuitarToken($, Box, Text, Button, t) {
  return Box({
    key: 'b-confirmar-quitar',
    flexDirection: 'column',
    borderStyle: 'single',
    borderColor: COLOR.espera,
    paddingX: 1,
    children: [
      Text({ color: COLOR.espera, weight: 'bold', wrap: 'wrap', children: ['¿Quitar «' + t.nombre + '» del baúl?'] }),
      Text({ dimColor: true, wrap: 'wrap', children: ['Borra su valor del ' + (t.donde === '1password' ? '1Password' : 'llavero') + ' y los permisos que tenga. No se puede deshacer.'] }),
      Box({
        flexDirection: 'row',
        columnGap: 2,
        marginTop: 1,
        children: [
          Button({ key: 'b-si', label: 's  Sí', hotkey: 's', variant: 'primary', onPress: () => correrBaul($, ['quitar', t.nombre, '--si'], { quitando: '' }) }),
          Button({ key: 'b-no', label: 'n  No', hotkey: 'n', onPress: () => cambiarBaul($, { quitando: '' }) }),
        ],
      }),
    ],
  })
}

// Las preguntas de agregar, en el orden que pidió la persona (2026-11-20): el sitio primero, porque las demás lo nombran.
const CORREO_BAUL = /^[^@\s]+@[^@\s]+\.[^@\s]+$/
const sitioDelForm = (f) => (f.tipo === 'otro' ? hostDeUrl(f.url) || 'el sitio' : sitioDe(f, baulDeConfig.lista?.sitios || SITIOS_BAUL))

function pasosBaul() {
  const sitios = baulDeConfig.lista?.sitios || SITIOS_BAUL
  const ambientes = baulDeConfig.lista?.ambientes || AMBIENTES_BAUL
  const credenciales = baulDeConfig.lista?.credenciales || CREDENCIALES_BAUL
  return [
    {
      id: 'tipo',
      etiqueta: 'Sitio',
      tipo: 'opciones',
      pregunta: '¿De qué sitio es el acceso?',
      opciones: () => [...sitios.map((s) => ({ value: s.tipo, label: s.etiqueta })), { value: 'otro', label: 'Otro sitio…' }],
      ayuda: 'Si no está en la lista, elige «Otro sitio…» y te pide su dirección.',
    },
    {
      id: 'url',
      etiqueta: 'URL',
      tipo: 'texto',
      visible: (f) => f.tipo === 'otro',
      pregunta: '¿Cuál es la dirección del sitio?',
      ejemplo: 'app.sendgrid.com',
      valida: (v) => (hostDeUrl(v) ? '' : 'Falta la dirección del sitio: escribe su dominio, como app.sendgrid.com.'),
    },
    {
      id: 'correo',
      etiqueta: 'Correo',
      tipo: 'texto',
      pregunta: (f) => '¿Con qué correo entras a ' + sitioDelForm(f) + '?',
      ejemplo: 'yo@empresa.cl',
      ayuda: 'Si la cuenta no tiene correo, déjalo vacío y presiona Enter.',
      valida: (v) => (!v || CORREO_BAUL.test(v) ? '' : '«' + v + '» no parece un correo: revísalo o déjalo vacío.'),
    },
    {
      id: 'cuenta',
      etiqueta: 'Cuenta',
      tipo: 'texto',
      pregunta: (f) => (f.tipo === 'cloudflare' ? '¿Cuál es el ID de cuenta de Cloudflare?' : '¿Cuál es tu usuario o ID de cuenta en ' + sitioDelForm(f) + '?'),
      ejemplo: (f) => (f.tipo === 'cloudflare' ? '32 letras y números: 02d7f74f…' : 'mi-usuario'),
      ayuda: (f) =>
        f.tipo === 'cloudflare'
          ? 'Son 32 caracteres: está en Account Home, en el menú «⋯» de la cuenta, o en el comando de prueba que muestra Cloudflare al crear el token. qdd prueba el token con él (un token de cuenta lo necesita).'
          : 'Con el sitio y esto se arma el nombre del acceso.',
      valida: (v, f) => (v || f.correo || f.modo === 'modificar' ? '' : 'Falta el usuario o el correo: escribe al menos uno.'),
    },
    { id: 'descripcion', etiqueta: 'Descripción', tipo: 'texto', pregunta: '¿Para qué es? (opcional)', ejemplo: 'DNS de los proyectos', ayuda: 'Vacío y Enter para saltarla.' },
    // Sin ambiente marcado (contraste con estándares, 2026-11-26): un token de producción no queda «global» sin querer.
    {
      id: 'ambiente',
      etiqueta: 'Ambiente',
      tipo: 'opciones',
      pregunta: '¿En qué ambiente se usa?',
      opciones: () => ambientes.map((a) => ({ value: a, label: a === 'global' ? 'global (todos)' : a })),
      ayuda: 'Elige global solo si de verdad sirve en todos.',
    },
    // Más opciones: fuera del recorrido, se abren con un clic desde el final.
    {
      id: 'nombre',
      etiqueta: 'Nombre',
      tipo: 'texto',
      aparte: true,
      valor: nombreDelForm,
      pregunta: '¿Con qué nombre lo guardo?',
      ejemplo: 'cloudflare-dns',
      ayuda: 'Minúsculas, números, - y _. Es el que usa la IA para pedirlo.',
      valida: (v) => (NOMBRE_BAUL.test(v) ? '' : '«' + v + '» no vale: usa minúsculas, números, - y _ (hasta 40).'),
    },
    { id: 'en', etiqueta: 'Dónde', tipo: 'opciones', aparte: true, pregunta: '¿Dónde se guarda el valor?', opciones: () => LUGARES_BAUL },
    {
      id: 'vence',
      etiqueta: 'Vence el',
      tipo: 'texto',
      aparte: true,
      pregunta: '¿Cuándo vence? (opcional)',
      ejemplo: 'AAAA-MM-DD',
      ayuda: 'Si el sitio no lo informa: qdd doctor te avisa dos semanas antes. Vacío y Enter lo borra.',
      valida: (v) => (!v || /^\d{4}-\d{2}-\d{2}$/.test(v) ? '' : 'La fecha va como AAAA-MM-DD (2027-01-31).'),
    },
    { id: 'credencial', etiqueta: 'Credencial', tipo: 'opciones', aparte: true, pregunta: '¿Qué es?', opciones: () => credenciales.map((c) => ({ value: c, label: c })) },
    { id: 'enlaces', etiqueta: 'Enlaces', tipo: 'texto', aparte: true, pregunta: '¿Otras direcciones del acceso? (opcional)', ejemplo: 'dash.cloudflare.com/profile/api-tokens', ayuda: 'Como la de rotar el token. Varias, separadas por espacios; vacío y Enter las borra.' },
    { id: 'etiquetas', etiqueta: 'Etiquetas', tipo: 'texto', aparte: true, pregunta: '¿Etiquetas? (opcional)', ejemplo: 'equipo-a env:prod', ayuda: 'Separadas por espacios; vacío y Enter las borra.' },
    { id: 'variable', etiqueta: 'Variable', tipo: 'texto', aparte: true, visible: (f) => f.tipo === 'otro', pregunta: '¿En qué variable de entorno va?', ejemplo: 'SENDGRID_TOKEN', ayuda: 'Vacío: sale del sitio.' },
    { id: 'fin', tipo: 'fin' },
  ]
}

// avanzarBaul deja el asistente en su nuevo paso y le da las teclas a ese campo: sin eso, tras Enter lo que se escribe
// se iría al chat.
function avanzarBaul($, form) {
  const antes = baulDeConfig.form?.paso
  cambiarBaul($, { form, pista: '' })
  if (form.paso === antes) return
  enfocarBaul($, claveDelPaso(form))
}

// abrirFormBaul: el botón que se pulsó desaparece, así que sin esto Enter no le llega a la primera pregunta.
function abrirFormBaul($, form) {
  cambiarBaul($, { form, aviso: '', hecho: '', pista: '' })
  enfocarBaul($, claveDelPaso(form))
}

function claveDelPaso(form) {
  if (form.paso !== 'fin') return 'b-' + form.paso
  if (!baulDeConfig.lista.portapapeles) return 'b-mas'
  return form.modo === 'agregar' ? 'b-pegar' : 'b-guardar'
}

async function enfocarBaul($, key) {
  const s = { pista: '' }
  await enfocarCampo($, PANE, s, key)
  if (s.pista) cambiarBaul($, { pista: s.pista })
}

function formularioBaul($, c, b) {
  const pasos = pasosBaul()
  const f = b.form
  return asistente.dibujar(c, f, pasos, {
    prefijo: 'b-',
    titulo: f.modo === 'agregar' ? 'Agregar un acceso' : 'Modificar «' + f.original + '»',
    conAvance: f.modo === 'agregar',
    volverAlFin: f.modo === 'modificar',
    colores: { titulo: COLOR.texto, pregunta: COLOR.texto, secundario: COLOR.secundario, falla: COLOR.falla },
    fin: finBaul($, c, b),
    onCambio: (id, v) => cambiarBaul($, { form: { ...baulDeConfig.form, [id]: v } }),
    onResponder: (id, v) => avanzarBaul($, asistente.responder(pasos, { ...baulDeConfig.form, ...(id === 'nombre' ? { nombreEditado: true } : {}) }, id, v)),
    onIr: (id) => avanzarBaul($, asistente.irA(baulDeConfig.form, id)),
    onAtras: () => avanzarBaul($, f.modo === 'modificar' ? asistente.irA(baulDeConfig.form, 'fin') : asistente.atras(pasos, baulDeConfig.form)),
    onCancelar: () => cambiarBaul($, { form: null, aviso: '', pista: '' }),
  })
}

// finBaul: el último paso. Dice con qué nombre y dónde queda, y cómo entra el token (por el portapapeles: nunca se
// escribe aquí). Más opciones muestra lo que casi nunca se cambia como filas que abren su pregunta.
function finBaul($, c, b) {
  const { Box, Text, Button } = c
  const f = b.form
  const nombre = nombreDelForm(f)
  const donde = f.en === '1password' ? '1Password' : 'llavero del sistema'
  const queda = Text({ key: 'b-nombre-auto', color: COLOR.secundario, wrap: 'wrap', children: [(f.modo === 'agregar' ? 'Se guarda como «' : 'Queda como «') + (nombre || '…') + '» en el ' + donde + '.'] })
  const mas = f.mas ? [asistente.filasAparte(c, f, pasosBaul(), { prefijo: 'b-', onIr: (id) => avanzarBaul($, asistente.irA(baulDeConfig.form, id)) })] : []
  const masOpciones = Button({ key: 'b-mas', label: f.mas ? 'Menos opciones' : 'Más opciones (nombre, dónde, vence, etiquetas…)', plain: true, dimColor: true, onPress: () => cambiarBaul($, { form: { ...f, mas: !f.mas } }) })
  const guardar = f.modo === 'modificar' ? [Button({ key: 'b-guardar', label: 'Guardar cambios', variant: 'primary', onPress: () => guardarCambios($) })] : []
  const acciones = (botones) => Box({ key: 'b-acciones', flexDirection: 'column', rowGap: 1, children: [...botones, masOpciones, ...mas] })
  if (!b.lista.portapapeles) {
    const comando = 'qdd baul guardar ' + (nombre || '<nombre>') + ' --tipo ' + f.tipo + (f.en === 'llavero' ? '' : ' --en ' + f.en) + ' ' + datosSinVacios(f).map((v) => (/\s/.test(v) ? '"' + v + '"' : v)).join(' ')
    return [queda, Text({ key: 'b-sin-portapapeles', color: COLOR.espera, wrap: 'wrap', children: ['Este sistema no puede leer el portapapeles (instala wl-clipboard o xclip). Guárdalo en tu terminal: ' + comando.trim()] }), acciones(guardar)]
  }
  const secreto = f.tipo === 'aws-sso' ? 'el nombre del perfil de aws sso' : 'el token o la contraseña de ' + sitioDelForm(f)
  const nuevoSecreto = f.tipo === 'aws-sso' ? 'el nombre del perfil de aws sso' : 'el nuevo token o contraseña de ' + sitioDelForm(f)
  const estilo = f.modo === 'agregar' ? { variant: 'primary' } : { plain: true }
  const pegar = Button({ key: 'b-pegar', label: f.modo === 'agregar' ? '📋 Pegar token y guardar' : '📋 Pegar token nuevo', ...estilo, onPress: () => pegarDelPortapapeles($) })
  const pista =
    f.modo === 'agregar'
      ? 'Copia ' + secreto + ' y presiona «📋 Pegar token y guardar». qdd lo lee, vacía el portapapeles, lo prueba y lo guarda: nunca se ve aquí ni pasa por el chat.'
      : '«Guardar cambios» no pide el token. Para cambiarlo, copia ' + nuevoSecreto + ' y presiona «📋 Pegar token nuevo».'
  return [queda, Text({ key: 'b-pista', color: COLOR.texto, wrap: 'wrap', children: [pista] }), acciones([...guardar, pegar])]
}

// COMANDO_QDD: qdd en posición de comando (al inicio o tras ; & | ( ` o un salto de línea), con asignaciones VAR=…
// delante, con o sin ruta (./qdd, $S/qdd, ~/.local/bin/qdd, .\qdd.exe, C:\tools\qdd.exe), con la ruta entre comillas si
// lleva espacios (& "C:\Program Files\qdd.exe") y con o sin sufijo (qdd-rc10, qdd.exe). Una carpeta o un archivo llamado
// qdd en los argumentos no cuenta (FND-106, FND-146).
const COMANDO_QDD = /(?:^|[;&|(\n`])\s*(?:\w+=\S*\s+)*(?:(["'])(?:[^"'\n]*[/\\])?qdd(?:[-.][\w.-]*)?\1|(?:\S*[/\\])?qdd(?:[-.][\w.-]*)?)(?=\s|$)/

// HERRAMIENTAS_SHELL: las que corren un comando; en Windows Claude Code también tiene PowerShell (FND-146).
const HERRAMIENTAS_SHELL = new Set(['Bash', 'PowerShell'])

// cambiaElPanel: una tool MCP de qdd o un comando de shell que corre qdd.
function cambiaElPanel(e) {
  if (/__qdd_/.test(String(e.tool || ''))) return true
  return HERRAMIENTAS_SHELL.has(e.tool) && COMANDO_QDD.test(String(e.command || ''))
}

// cicloConContexto marca el ciclo y devuelve lo que el panel espera de la persona ('' si nada cambió). Un qdd anterior
// a --contexto igual marca el ciclo.
async function cicloConContexto($, bin, modo) {
  try {
    const mia = await sesionPropia($)
    const r = await $.process.run([bin, 'consola', 'ciclo', '--modo', modo, '--contexto', ...(mia ? ['--sesion', mia] : [])], { timeoutMs: TOPE_MS })
    if (r.exitCode === 0) return (r.stdout || '').trim()
    if (/unknown flag/.test(r.stderr || '')) await $.process.run([bin, 'consola', 'ciclo', '--modo', modo], { timeoutMs: TOPE_MS })
  } catch (err) {
    $.ui.log('no se marcó el ciclo: ' + String(err?.message ?? err))
  }
  return ''
}

// contextoDelMensaje marca el ciclo sin que el mensaje espere más que PRESUPUESTO_MS. Lo que qdd entregue después no se
// pierde: qdd ya lo dio por dicho, así que viaja con el mensaje siguiente, antes que lo nuevo.
async function contextoDelMensaje($, modo) {
  const atrasado = contextoAtrasado
  contextoAtrasado = ''
  let seFue = false
  const ciclo = binario($)
    .then((bin) => cicloConContexto($, bin, modo))
    .then((texto) => {
      if (!seFue) return texto
      contextoAtrasado = [contextoAtrasado, texto].filter(Boolean).join('\n')
      return ''
    })
  const tope = $.clock.sleep(PRESUPUESTO_MS).then(() => {
    seFue = true
    return ''
  })
  const texto = await Promise.race([ciclo, tope])
  return [atrasado, texto].filter(Boolean)
}

// leerSinSolapar deja una sola lectura a la vez: lo que llegue mientras tanto pide una más, no una por herramienta.
async function leerSinSolapar($) {
  if (releyendo) {
    releerOtra = true
    return
  }
  releyendo = true
  try {
    await leer($)
  } finally {
    releyendo = false
  }
  if (!releerOtra) return
  releerOtra = false
  await leerSinSolapar($)
}

// releerSinEsperar vuelve a leer sin que nadie espere (CCC-C31, MEJ-015).
function releerSinEsperar($) {
  leerSinSolapar($).catch((err) => $.ui.log('no se releyó el panel: ' + String(err?.message ?? err)))
}

// leerDelReloj: si la lectura anterior sigue en curso, este tic no suma otra; un equipo lento no acumula procesos (MEJ-014).
async function leerDelReloj($) {
  if (enFlujo) return avisar($)
  if (releyendo) return
  await leerSinSolapar($)
}

function hayQueMostrar() {
  if (!datos) return false
  const frentes = datos.estado ? datos.estado.frentes.length : 0
  const fichas = (datos.acciones || []).filter((a) => a.tipo === 'aprobar' || (a.tipo === 'pedido' && ejecutable(a))).length
  return frentes + fichas > 0
}

// ── Preguntas desde el teléfono (RFC 0013 §«Preguntas desde el teléfono») ─────────────────────────────────────────
// Lo que Claude Code le pregunta a la persona en esta sesión (AskUserQuestion o un permiso de herramienta) también se
// responde desde QDD Móvil. El panel lo registra con «qdd consola pregunta registrar» (sin QDD Móvil activado, qdd no
// registra nada) y espera la respuesta de un teléfono con «qdd consola pregunta esperar» mientras el diálogo de la
// terminal sigue abierto: Claude Code corre el hook PermissionRequest al lado del diálogo y gana quien responde
// primero. Si gana el teléfono, el hook decide: AskUserQuestion con sus answers; un permiso, permitir una vez o negar
// (nunca «siempre» ni reglas). Si gana la terminal, la llamada de la herramienta termina y el panel la cierra «en el
// PC». Solo en la conversación principal de una sesión interactiva: en un subagente o sin terminal Claude Code puede
// esperar al hook antes de mostrar el diálogo, y la terminal quedaría sin preguntar. En una sesión de fondo, la
// AskUserQuestion de la conversación principal igual se registra, para responder en el PC (MEJ-155, respaldoSinPermiso).
const ESPERA_PREGUNTA_S = 10
const PREGUNTAR = 'AskUserQuestion'
const RESERVADAS = new Set(['tool', 'tool_use_id', 'agentId', 'requestMeta', 'consent'])
let interactiva = false
let huboPreguntas = false // esta carga registró alguna (al cerrar la sesión, qdd vence las que queden)
const llamadas = new Map() // tool_use_id → { tool, entrada }: las herramientas en curso de la conversación principal
const preguntasVivas = new Map() // id → { llamada, candidatas, cerrada, aplicada }

// estable: el JSON de un valor con las claves ordenadas, para reconocer la misma entrada.
function estable(v) {
  if (Array.isArray(v)) return '[' + v.map(estable).join(',') + ']'
  if (v && typeof v === 'object') return '{' + Object.keys(v).sort().map((k) => JSON.stringify(k) + ':' + estable(v[k])).join(',') + '}'
  return JSON.stringify(v)
}

function entradaDe(e) {
  const out = {}
  for (const [k, v] of Object.entries(e)) if (!RESERVADAS.has(k)) out[k] = v
  return out
}

// llamadaDe: la herramienta en curso que pide este permiso (la de la misma entrada, sin otra pregunta viva); si no, las
// de esa herramienta quedan como candidatas.
function llamadaDe(tool, entrada) {
  const usadas = new Set([...preguntasVivas.values()].map((v) => v.llamada))
  const libres = [...llamadas].filter(([id, l]) => l.tool === tool && !usadas.has(id))
  const clave = estable(entrada)
  const misma = libres.find(([, l]) => estable(l.entrada) === clave)
  if (misma) return { llamada: misma[0], candidatas: new Set() }
  return { llamada: '', candidatas: new Set(libres.map(([id]) => id)) }
}

// registrarPregunta devuelve su id en qdd ('' si no quedó, con el motivo) y si QDD Móvil también la responde (un qdd
// anterior a «telefono» registraba solo con QDD Móvil).
async function registrarPregunta($, bin, mia, e, responderEn = '') {
  try {
    const nueva = { sesion: mia, herramienta: e.tool_name, entrada: e.tool_input, ...(responderEn ? { responder_en: responderEn } : {}) }
    const r = await $.process.run([bin, 'consola', 'pregunta', 'registrar'], { stdin: JSON.stringify(nueva), timeoutMs: TOPE_MS })
    if (r.exitCode !== 0) return { id: '', motivo: ((r.stdout || '') + (r.stderr || '')).trim() }
    const d = JSON.parse(r.stdout)
    return { id: String(d.id || ''), motivo: String(d.motivo || ''), telefono: d.telefono !== false }
  } catch (err) {
    return { id: '', motivo: String(err?.message ?? err) }
  }
}

// MEJ-057 (FND-205): lo que la terminal pregunta y qdd no registró (cola tomada, qdd anterior sin QDD Móvil) igual se
// cuenta en «▶ Para ti», como «en la terminal», hasta que termina su herramienta o la sesión.
const sinRegistrar = new Map() // id local → { id, tipo, origen, etiqueta, llamada, candidatas }
let localesSinRegistrar = 0

function etiquetaLocal(e) {
  const q = e.tool_input?.questions?.[0]
  if (e.tool_name === PREGUNTAR && q) return '❓ ' + (q.header ? q.header + ' · ' : '') + q.question
  const detalle = e.tool_input?.command || e.tool_input?.description || e.tool_input?.file_path || e.tool_input?.url || ''
  return '🔐 ' + e.tool_name + (detalle ? ': ' + String(detalle).split('\n')[0] : '')
}

function anotarSinRegistrar($, e, motivo) {
  const id = 'local:' + ++localesSinRegistrar
  sinRegistrar.set(id, { id, tipo: 'pregunta', origen: 'ia', etiqueta: etiquetaLocal(e), ...llamadaDe(e.tool_name, e.tool_input) })
  $.ui.log('qdd no registró la pregunta; «Para ti» la cuenta igual: ' + motivo, { to: 'debug' })
  $.ui.invalidate('ui.render')
  return id
}

// Que una pregunta no vuelva a dejar la consola entrampada (después de FND-165): un diálogo de la terminal que sigue
// abierto a los AVISO_DIALOGO_MS avisa una vez en el escritorio, con el proyecto y la pregunta. La terminal puede estar
// tapada o la persona lejos; «▶ Para ti» y el teléfono ya la muestran, pero nadie la miraba.
const AVISO_DIALOGO_MS = 60_000
const MAX_AVISO_DIALOGO = 140
let proyectoDeSesion = '' // la carpeta de session.start, para que el aviso diga de qué proyecto es

async function avisarSiSigueAbierto($, e, sigue) {
  await $.clock.sleep(AVISO_DIALOGO_MS)
  if (!sigue()) return
  let texto = etiquetaLocal(e)
  if (texto.length > MAX_AVISO_DIALOGO) texto = texto.slice(0, MAX_AVISO_DIALOGO - 1) + '…'
  const titulo = proyectoDeSesion ? 'qdd · ' + proyectoDeSesion : 'qdd'
  await $.ui.notify('⏳ La terminal te espera hace 1 min: ' + texto, { title: titulo })
}

function vigilarDialogo($, e, sigue) {
  avisarSiSigueAbierto($, e, sigue).catch((err) => $.ui.log('no se avisó del diálogo abierto: ' + String(err?.message ?? err)))
}

function soltarSinRegistrar($, llamada) {
  const antes = sinRegistrar.size
  for (const [id, q] of sinRegistrar) {
    // Una sin llamada reconocible no se puede atar a su herramienta: sale cuando termina la siguiente, no queda fantasma.
    const atada = q.llamada || q.candidatas.size
    if (llamada && atada && q.llamada !== llamada && !q.candidatas.has(llamada)) continue
    sinRegistrar.delete(id)
  }
  if (sinRegistrar.size !== antes) $.ui.invalidate('ui.render')
}

// esperarTelefono pide a qdd, de a ESPERA_PREGUNTA_S, la respuesta de un teléfono; null si la terminal ganó, venció o
// Claude Code dejó de esperar al hook.
async function esperarTelefono($, bin, id, viva, signal) {
  while (!viva.cerrada && !signal?.aborted) {
    let r
    try {
      r = await $.process.run([bin, 'consola', 'pregunta', 'esperar', id, '--segundos', String(ESPERA_PREGUNTA_S)], { timeoutMs: (ESPERA_PREGUNTA_S + 5) * 1000 })
    } catch (err) {
      $.ui.log('qdd: dejó de esperar la respuesta del teléfono: ' + String(err?.message ?? err), { to: 'debug' })
      return null
    }
    if (viva.cerrada || r.exitCode !== 0) return null
    let p = null
    try {
      p = JSON.parse(r.stdout)
    } catch {
      return null
    }
    if (p.estado === 'pendiente') continue
    if (p.estado !== 'respondida' || p.respondida_en !== 'telefono') return null
    return p
  }
  return null
}

// decisionDe: lo que el teléfono respondió, como lo decide un hook PermissionRequest. Un permiso solo se permite una
// vez (sin updatedPermissions) o se niega.
function decisionDe(e, p) {
  const donde = p.lugar || 'el teléfono'
  if (e.tool_name === PREGUNTAR && p.answers) return { behavior: 'allow', updatedInput: { ...e.tool_input, answers: p.answers } }
  if (e.tool_name !== PREGUNTAR && p.decision === 'permitir') return { behavior: 'allow' }
  const app = donde === 'el panel' ? '' : ' (QDD Móvil)'
  return { behavior: 'deny', message: 'La persona lo negó desde ' + donde + app + '.' }
}

// MEJ-094 (REP-510): Claude Code no garantiza el hook PermissionRequest para AskUserQuestion (anthropics/claude-code
// #15400, #59908; en Windows los hooks corren con otras reglas). Sin él la pregunta no salía en ninguna parte y la
// sesión estuvo 3 horas esperando. Si a los SIN_PERMISO_MS de la llamada no llegó, la registra igual con responder_en
// «pc» (acordado con qdd-movile): sale en «Para ti» y en el teléfono, suena el push, y solo se responde en la terminal.
// Si qdd no la registra, «Para ti» la cuenta igual (como MEJ-057). El escritorio avisa al minuto.
const SIN_PERMISO_MS = 5000
// MEJ-155 (qdd-movile, 2026-12-25): lo que el respaldo registra vence a los 60 s sin latido (LatidoPregunta en qdd), y
// una sesión de fondo esperó 3,5 h sin que nadie lo supiera. Mientras la herramienta sigue abierta, late cada
// LATIDO_PREGUNTA_MS con «pregunta esperar --segundos 0», que no espera nada: solo dice que la sesión la sigue esperando.
const LATIDO_PREGUNTA_MS = 20_000

// MEJ-104 (REP-822): con 2 o más preguntas Claude Code cierra el diálogo con «Review your answers / Submit answers», y en
// Windows quedó ahí con la persona lejos. Una por llamada: sin esa pantalla, con botones en «▶ Para ti» y el teléfono.
const VARIAS_PREGUNTAS = 'QDD: una pregunta por llamada. Con varias juntas, Claude Code espera «Submit answers» en el PC y el teléfono no puede terminarla. Haz la primera ahora y las demás después, cada una con su opción recomendada.'
const permisosPedidos = new Set() // tool + entrada de lo que pasó por PermissionRequest

function clavePermiso(tool, entrada) {
  return tool + ' ' + estable(entrada)
}

// MEJ-155: también en una sesión de fondo (isInteractive false): ahí Claude Code no la muestra en ninguna terminal, y
// el respaldo es lo único que la lleva a «Para ti», al teléfono y al modo goal (que queda en pausa esperándola).
async function respaldoSinPermiso($, e, idLlamada) {
  if (e.tool !== PREGUNTAR) return
  const entrada = entradaDe(e)
  await $.clock.sleep(SIN_PERMISO_MS)
  const clave = clavePermiso(e.tool, entrada)
  if (!llamadas.has(idLlamada) || permisosPedidos.has(clave)) return
  const pregunta = { tool_name: e.tool, tool_input: entrada }
  const { id, motivo } = await registrarPregunta($, await binario($), await sesionPropia($), pregunta, 'pc')
  if (!llamadas.has(idLlamada) || permisosPedidos.has(clave)) return cerrarRespaldo($, id)
  if (!id) {
    const local = anotarSinRegistrar($, pregunta, 'Claude Code no pidió el permiso de la pregunta (sin PermissionRequest); qdd tampoco la registró: ' + motivo)
    sinRegistrar.get(local).respaldo = clave
    vigilarDialogo($, pregunta, () => sinRegistrar.has(local))
    return
  }
  huboPreguntas = true
  const viva = { llamada: idLlamada, candidatas: new Set(), cerrada: false, aplicada: false, respaldo: clave }
  preguntasVivas.set(id, viva)
  vigilarDialogo($, pregunta, () => !viva.cerrada)
  latirMientrasEspere($, id, viva).catch((err) => $.ui.log('qdd: dejó de latir la pregunta: ' + String(err?.message ?? err), { to: 'debug' }))
  releerSinEsperar($)
}

// latirMientrasEspere: la pregunta del respaldo sigue viva en qdd mientras su herramienta está abierta (la cierran el
// fin de la herramienta, el permiso que llega tarde o el fin de la sesión). Latir una que qdd ya cerró no cambia nada.
async function latirMientrasEspere($, id, viva) {
  const bin = await binario($)
  while (!viva.cerrada) {
    await $.clock.sleep(LATIDO_PREGUNTA_MS)
    if (viva.cerrada) return
    await $.process.run([bin, 'consola', 'pregunta', 'esperar', id, '--segundos', '0'], { timeoutMs: TOPE_MS }).catch(() => null)
  }
}

// cerrarRespaldo: lo que el respaldo registró ya no va (la herramienta terminó o llegó el permiso): queda «en el PC».
async function cerrarRespaldo($, id) {
  if (!id) return
  await $.process.run([await binario($), 'consola', 'pregunta', 'cerrar', id], { timeoutMs: TOPE_MS }).catch((err) => $.ui.log('qdd: no se cerró la pregunta: ' + String(err?.message ?? err), { to: 'debug' }))
}

async function preguntarAlTelefono($, e, next) {
  // MEJ-155: sin terminal nada espera al teléfono (Claude Code podría esperar al hook antes de mostrar el diálogo) ni
  // cuenta como permiso pedido: el respaldo la registra para responder en el PC.
  if (!interactiva) return next(e)
  const clave = clavePermiso(e.tool_name, e.tool_input)
  permisosPedidos.add(clave)
  // Llegó tarde: lo que el respaldo anotó o registró lo reemplaza esta, que sí puede llevar la respuesta del teléfono.
  for (const [id, q] of sinRegistrar) if (q.respaldo === clave) sinRegistrar.delete(id)
  for (const [id, v] of preguntasVivas) {
    if (v.respaldo !== clave) continue
    preguntasVivas.delete(id)
    v.cerrada = true
    await cerrarRespaldo($, id)
  }
  const r = await next(e)
  if (r?.decision || e.agent_id) return r
  const bin = await binario($)
  const { id, motivo, telefono } = await registrarPregunta($, bin, await sesionPropia($), e)
  if (!id) {
    const local = anotarSinRegistrar($, e, motivo)
    vigilarDialogo($, e, () => sinRegistrar.has(local))
    return r
  }
  huboPreguntas = true
  const viva = { ...llamadaDe(e.tool_name, e.tool_input), cerrada: false, aplicada: false }
  preguntasVivas.set(id, viva)
  vigilarDialogo($, e, () => !viva.cerrada && !viva.aplicada)
  if (viva.llamada && telefono) {
    try {
      $.ui.notice(viva.llamada, '📱 También se puede responder desde QDD Móvil')
    } catch {}
  }
  const p = await esperarTelefono($, bin, id, viva, next.signal)
  if (!p || viva.cerrada) return r
  viva.aplicada = true
  preguntasVivas.delete(id)
  return { ...(r || {}), decision: decisionDe(e, p) }
}

// cerrarPreguntasDe: terminó la herramienta que preguntaba sin que el teléfono decidiera: la respondió la terminal.
async function cerrarPreguntasDe($, llamada) {
  soltarSinRegistrar($, llamada)
  const vivas = [...preguntasVivas].filter(([, v]) => v.llamada === llamada || v.candidatas.has(llamada))
  if (vivas.length === 0) return
  for (const [id, v] of vivas) {
    preguntasVivas.delete(id)
    v.cerrada = true
  }
  const bin = await binario($)
  for (const [id] of vivas) {
    await $.process.run([bin, 'consola', 'pregunta', 'cerrar', id], { timeoutMs: TOPE_MS }).catch((err) => $.ui.log('qdd: no se cerró la pregunta: ' + String(err?.message ?? err), { to: 'debug' }))
  }
}

// vencerPreguntas: la sesión se cierra; lo que esperaba al teléfono ya no se puede responder.
async function vencerPreguntas($) {
  soltarSinRegistrar($, '')
  for (const v of preguntasVivas.values()) v.cerrada = true
  preguntasVivas.clear()
  if (!huboPreguntas) return
  const mia = await sesionPropia($)
  if (!mia) return
  const bin = await binario($)
  await $.process.run([bin, 'consola', 'pregunta', 'vencer', '--sesion', mia], { timeoutMs: 2000 }).catch(() => {})
}

// ── Instrucciones desde el teléfono (RFC 0013 §«Ejecutar desde el teléfono», solo Pro) ──────────────────────────────
// Con Pro, la persona puede mandar desde QDD Móvil una instrucción para la IA del proyecto. Cada TELEFONO_MS, la
// sesión interactiva late con «qdd consola telefono latir» (así el teléfono sabe que hay una sesión abierta) y recibe
// lo que le toca, una sola vez aunque haya varias sesiones abiertas: qdd lo decide con la cola bloqueada. Lo envía a
// la IA como un mensaje de la persona que dice que viene de su teléfono; el mensaje empieza con 📱, así que nunca se
// lee como un comando de shell («!») ni de Claude Code («/»), y se notifica en el escritorio. Sin QDD Móvil activado,
// late cada TELEFONO_PAUSA latidos; con un qdd anterior a «consola telefono», deja de latir.
const TELEFONO_MS = 5000
const TELEFONO_PAUSA = 12
// El latido toma instrucciones: cortarlo después de tomarlas las pierde. Tras horas sin uso qdd puede tardar en arrancar.
const TOPE_LATIR_MS = 15000
// enFlujo: qdd late dentro de 'consola seguir' y entrega por ahí (MEJ-020), así que no hace falta un proceso cada 5 s.
// sinChat (MEJ-155): este proceso no tiene chat donde darle un mensaje a la IA ($.prompt.submit no existe en él).
const telefono = { soportado: true, latio: false, saltar: 0, latiendo: false, enFlujo: false, sinChat: false }

async function latirTelefono($) {
  if (!interactiva || !telefono.soportado || telefono.latiendo || telefono.enFlujo || telefono.sinChat) return
  if (telefono.saltar > 0) {
    telefono.saltar -= 1
    return
  }
  const mia = await sesionPropia($)
  if (!mia) return
  telefono.latiendo = true
  try {
    await recibirDelTelefono($, mia)
  } finally {
    telefono.latiendo = false
  }
}

async function recibirDelTelefono($, mia) {
  const bin = await binario($)
  let r
  try {
    r = await $.process.run([bin, 'consola', 'telefono', 'latir', '--sesion', mia, '--confirma'], { timeoutMs: TOPE_LATIR_MS })
  } catch (err) {
    $.ui.log('qdd: no latió para el teléfono: ' + String(err?.message ?? err), { to: 'debug' })
    return
  }
  if (r.exitCode !== 0 && /unknown command|unknown flag/.test(r.stderr || '')) telefono.soportado = false
  if (r.exitCode !== 0) return
  let l = null
  try {
    l = JSON.parse(r.stdout)
  } catch {
    return
  }
  if (!l.activo) {
    telefono.saltar = TELEFONO_PAUSA - 1
    return
  }
  telefono.latio = true
  for (const x of l.entregar || []) await entregarDelTelefono($, bin, mia, x)
}

async function entregarDelFlujo($, entregas) {
  const bin = await binario($)
  const mia = await sesionPropia($)
  for (const x of entregas) await entregarDelTelefono($, bin, mia, x)
}

// motivoDeRechazo: por qué Claude Code no aceptó el mensaje, o vacío si lo aceptó. Rechazarlo no siempre lanza un error:
// puede responder { drop } (FND-138).
async function motivoDeRechazo($, mensaje) {
  try {
    const r = await $.prompt.submit({ text: mensaje })
    return r?.drop ? String(r.drop) : ''
  } catch (err) {
    return String(err?.message ?? err)
  }
}

// entregarDelTelefono le da la instrucción a la IA y le dice a qdd cómo fue: solo así queda entregada y el teléfono lo ve.
async function entregarDelTelefono($, bin, mia, x) {
  if (!x?.mensaje || !String(x.mensaje).startsWith('📱')) {
    await $.process.run([bin, 'consola', 'telefono', 'fallo', x?.solicitud, '--sesion', mia, '--motivo', 'mensaje sin la marca del teléfono'], { timeoutMs: TOPE_MS }).catch(() => {})
    return
  }
  const motivo = await motivoDeRechazo($, x.mensaje)
  if (SIN_CHAT.test(motivo)) return devolverSinChat($, bin, mia, x, motivo)
  if (motivo) {
    $.ui.log('no se envió a la IA la instrucción del teléfono: ' + motivo)
    await $.process.run([bin, 'consola', 'telefono', 'fallo', x.solicitud, '--sesion', mia, '--motivo', motivo], { timeoutMs: TOPE_MS }).catch(() => {})
    return
  }
  await $.process.run([bin, 'consola', 'telefono', 'entregada', x.solicitud, '--sesion', mia], { timeoutMs: TOPE_LATIR_MS }).catch((err) => $.ui.log('qdd: no se confirmó la entrega: ' + String(err?.message ?? err), { to: 'debug' }))
  $.ui.notify('📱 Instrucción desde ' + (x.nombre || 'el teléfono'), { title: 'qdd' }).catch((err) => $.ui.log('no se notificó: ' + String(err?.message ?? err)))
}

// MEJ-155 (qdd-movile, 2026-12-25): un mensaje del teléfono lo tomó un proceso sin chat y quedó en falla por
// $.prompt.submit. Ese proceso lo devuelve (vuelve a esperar, con el motivo a la vista del teléfono, y qdd no se lo da
// de nuevo), deja de latir para el teléfono y deja de contar como sesión abierta. Un qdd sin «devolver» lo deja con falla.
const SIN_CHAT = /not available in this mode|no session is bound/
const MOTIVO_SIN_CHAT = 'La sesión que lo tomó es de fondo (no tiene chat); espera a una consola abierta del proyecto.'

async function devolverSinChat($, bin, mia, x, motivo) {
  telefono.sinChat = true
  $.ui.log('qdd: este proceso no tiene chat; devuelve la instrucción del teléfono: ' + motivo, { to: 'debug' })
  const r = await $.process.run([bin, 'consola', 'telefono', 'devolver', x.solicitud, '--sesion', mia, '--motivo', MOTIVO_SIN_CHAT], { timeoutMs: TOPE_MS }).catch(() => null)
  if (!r || r.exitCode !== 0) await $.process.run([bin, 'consola', 'telefono', 'fallo', x.solicitud, '--sesion', mia, '--motivo', motivo], { timeoutMs: TOPE_MS }).catch(() => {})
  await $.process.run([bin, 'consola', 'telefono', 'latir', '--sesion', mia, '--fin'], { timeoutMs: TOPE_MS }).catch(() => {})
}

// cerrarTelefono: la sesión se cierra; deja de contar como abierta en el acto.
async function cerrarTelefono($) {
  if (!telefono.latio) return
  const mia = await sesionPropia($)
  if (!mia) return
  const bin = await binario($)
  await $.process.run([bin, 'consola', 'telefono', 'latir', '--sesion', mia, '--fin'], { timeoutMs: 2000 }).catch(() => {})
}

// ── Cola de mejoras (pkg/mejoras) ──────────────────────────────────────────────────────────────────────────────────
// Mientras hay una sesión interactiva, cada MEJORAS_MS pide «qdd mejoras ciclo --si-toca»: qdd decide si pasaron sus
// 10 min y, si el ciclo entregó tareas del objetivo mejora-continua, devuelve el mensaje para la IA, que empieza con 🔁
// (nunca se lee como «!» ni «/»). Con un qdd sin «mejoras», deja de pedirlo. El botón «Ciclo de mejoras» del panel lo
// fuerza sin esperar.
const MEJORAS_MS = 60000
const mejoras = { soportado: true, corriendo: false, toca: null } // toca: lo que dijo el panel; null, no lo dice

async function cicloMejoras($) {
  if (!interactiva || !mejoras.soportado || mejoras.corriendo || mejoras.toca === false) return
  mejoras.corriendo = true
  try {
    await pedirCicloMejoras($)
  } finally {
    mejoras.corriendo = false
  }
}

async function pedirCicloMejoras($) {
  const bin = await binario($)
  let r
  try {
    r = await $.process.run([bin, 'mejoras', 'ciclo', '--si-toca', '--json'], { timeoutMs: TOPE_MS })
  } catch (err) {
    $.ui.log('qdd: el ciclo de mejoras no corrió: ' + String(err?.message ?? err), { to: 'debug' })
    return
  }
  if (r.exitCode !== 0 && /unknown command|unknown flag/.test(r.stderr || '')) mejoras.soportado = false
  if (r.exitCode !== 0 || !String(r.stdout || '').trim()) return
  let c = null
  try {
    c = JSON.parse(r.stdout)
  } catch {
    return
  }
  if (!c?.mensaje || !String(c.mensaje).startsWith('🔁')) return
  try {
    await aLaIASolo($, c.mensaje)
  } catch (err) {
    $.ui.log('no se envió a la IA el aviso de la cola de mejoras: ' + String(err?.message ?? err))
    return
  }
  $.ui.notify('🔁 Mejoras nuevas para trabajar: ' + (c.tareas || []).join(', '), { title: 'qdd' }).catch((err) => $.ui.log('no se notificó: ' + String(err?.message ?? err)))
}

// Esperas que se responden solas (pedido de la persona, 2026-11-08): en el mismo latido de la cola de mejoras, el panel
// pide «qdd estado verificar --si-toca» y qdd decide qué ⏳ toca revisar (cada 10 min). Un qdd sin el comando deja de
// intentarlo. Lo cumplido ya queda en el estado, que el panel vuelve a leer.
const verificacion = { soportada: true, corriendo: false }

async function verificarEsperas($) {
  if (!interactiva || !verificacion.soportada || verificacion.corriendo) return
  verificacion.corriendo = true
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'estado', 'verificar', '--si-toca', '--json'], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0 && /unknown command|unknown flag/.test(r.stderr || '')) verificacion.soportada = false
  } catch (err) {
    $.ui.log('qdd: no se verificaron las esperas: ' + String(err?.message ?? err), { to: 'debug' })
  } finally {
    verificacion.corriendo = false
  }
}

// ── Flujo para conversar (RFC 0025, fase 3) ─────────────────────────────────────────────────────────────────────────
// Cada PROPUESTAS_MS pide «qdd flujo propuestas ciclo --si-toca»: qdd sale enseguida si el proyecto no tiene
// invitaciones vivas ni nada por avisar. Si las hay, lee lo que propusieron los invitados y deja cada propuesta como un
// pedido 📝 de la persona, que el panel muestra al releer. Un qdd sin el comando deja de intentarlo.
const PROPUESTAS_MS = 15000
const propuestas = { soportado: true, corriendo: false }

async function cicloPropuestas($) {
  if (!interactiva || !propuestas.soportado || propuestas.corriendo) return
  propuestas.corriendo = true
  try {
    const bin = await binario($)
    const r = await $.process.run([bin, 'flujo', 'propuestas', 'ciclo', '--si-toca', '--json'], { timeoutMs: TOPE_MS })
    if (r.exitCode !== 0 && /unknown command|unknown flag/.test(r.stderr || '')) propuestas.soportado = false
  } catch (err) {
    $.ui.log('qdd: el ciclo de propuestas no corrió: ' + String(err?.message ?? err), { to: 'debug' })
  } finally {
    propuestas.corriendo = false
  }
}

// ── Modo goal (RFC 0015) ─────────────────────────────────────────────────────────────────────────────────────────────
// Con el modo activo, cada GOAL_MS la sesión interactiva pide «qdd goal ciclo» y le dice cuánto lleva en silencio y si
// está haciendo algo. Todo lo decide qdd, sin modelos: qué elegir, cuándo recordar y cuándo detenerse. Si devuelve un
// mensaje, la IA lo recibe (empieza con 🎯: nunca se lee como «!» ni «/»); si devuelve un aviso, le llega a la persona.
// Solo la persona lo activa: el botón del panel pasa por su confirmación y es lo único que limpia CLAUDECODE. Una IA que
// lo intenta por una herramienta de shell recibe una negativa aquí y, si lo esquiva, un rechazo de qdd (FND-146).
const GOAL_MS = 5000
const ACCION_GOAL = 'goal-activar'
// Puertas (ficha puertas): un comando de la IA que nombra un commit o una publicación pasa antes por 'qdd puertas
// revisar', que decide sin modelo. Solo su 2 lo rechaza, con el mensaje de qdd; si falla o tarda más de 2 s, el
// comando pasa (una puerta nunca bloquea por una falla propia). Lo demás no gasta un proceso.
const NOMBRA_PUERTA = /\bgit\b[^\n]*\b(commit|push)\b|\bgh\s+(pr\s+merge|release\s+create)\b|\bpublish\b/
const TOPE_PUERTAS_MS = 2000
let carpetaDeSesion = ''

// Puerta ficha (etapa 2): antes de editar, qdd recibe el archivo y las rutas cuyo contexto ya pidió esta sesión (por
// qdd_project_context o 'qdd modules context'), que el panel recuerda mientras vive.
const HERRAMIENTAS_EDICION = new Set(['Edit', 'Write', 'MultiEdit', 'NotebookEdit'])
const PIDE_CONTEXTO = /\bqdd\S*\s+modules\s+context\b([^;&|\n]*)/g
const MAX_LEIDAS = 200
const leidas = []

function anotarLeidas(e) {
  if (e.tool === 'mcp__qdd__qdd_project_context') sumarLeidas(String(e.paths || '').split(/[,\n]/))
  if (!HERRAMIENTAS_SHELL.has(e.tool)) return
  for (const m of String(e.command || '').matchAll(PIDE_CONTEXTO)) sumarLeidas(m[1].trim().split(/\s+/).filter((p) => !p.startsWith('-')))
}

function sumarLeidas(rutas) {
  for (const ruta of rutas.map((p) => p.trim().replace(/^(['"])(.*)\1$/, '$2')).filter(Boolean)) {
    if (!leidas.includes(ruta)) leidas.push(ruta)
  }
  leidas.splice(0, Math.max(0, leidas.length - MAX_LEIDAS))
}

function preguntaDePuertas(e) {
  const comando = String(e.command || '')
  if (HERRAMIENTAS_SHELL.has(e.tool) && NOMBRA_PUERTA.test(comando)) return ['--', comando]
  const archivo = String(e.file_path || e.notebook_path || '')
  if (!HERRAMIENTAS_EDICION.has(e.tool) || !archivo) return null
  return ['--editar', archivo, ...leidas.flatMap((l) => ['--leida', l])]
}

// carpetaDelComando es donde va a correr: Claude Code quita del comando el «cd» a la carpeta actual y la sesión pudo
// arrancar en otro checkout (FND-318). Una edición sigue con la de arranque, a la que son relativas las rutas leídas.
async function carpetaDelComando($, e) {
  if (e.cwd) return String(e.cwd)
  if (!HERRAMIENTAS_SHELL.has(e.tool)) return carpetaDeSesion || '.'
  try {
    return String((await $.session.cwd()) || carpetaDeSesion || '.')
  } catch {
    return carpetaDeSesion || '.'
  }
}

async function rechazoDePuertas($, e) {
  anotarLeidas(e)
  const pregunta = preguntaDePuertas(e)
  if (!pregunta) return { deny: '', aviso: '' }
  const args = [await binario($), 'puertas', 'revisar', '--dir', await carpetaDelComando($, e), '--sesion', await sesionPropia($), ...pregunta]
  const revision = $.process.run(args, { timeoutMs: TOPE_PUERTAS_MS }).catch(() => null)
  const r = await Promise.race([revision, $.clock.sleep(TOPE_PUERTAS_MS).then(() => null)])
  if (r?.exitCode === 2) return { deny: String(r.stdout || '').trim(), aviso: '' }
  const aviso = avisoDePuertas(r)
  if (aviso) $.ui.log(aviso)
  return { deny: '', aviso }
}

// avisoDePuertas (FND-414): una puerta que deja pasar sin decidir lo dice. Si qdd no respondió, lo dice el panel; si
// respondió con 0, el aviso es lo que qdd escribió por la salida de error con su marca.
const MARCA_PUERTA = 'Puerta de QDD:'
const SIN_RESPUESTA = MARCA_PUERTA + ' la puerta no respondió a tiempo y dejó pasar el comando. Corre qdd audit para comprobar lo commiteado.'

function avisoDePuertas(r) {
  if (!r) return SIN_RESPUESTA
  if (r.exitCode !== 0) return ''
  return String(r.stderr || '').split('\n').filter((l) => l.startsWith(MARCA_PUERTA)).join('\n')
}

// conAviso le deja a la IA, junto al resultado del comando, lo que la puerta avisó.
function conAviso(r, aviso) {
  if (!aviso || !r || r.deny) return r
  return { ...r, context: [...(r.context || []), aviso] }
}

const ACTIVA_GOAL = /\bqdd(?:[-.][\w.-]*)?["']?\s+(goal\s+activar|consola\s+accion\s+goal-activar)\b/
const MOTIVOS_GOAL = {
  sin_consola: 'sin una sesión abierta',
  sin_avance: '3 recordatorios sin avance',
  sin_limite: 'sin límite de uso',
  espera_persona: 'espera tu respuesta',
  todo_espera: 'todo espera a la persona',
}
const goal = { soportado: true, corriendo: false, silencioMs: 0, enTurno: false }

function hubo() {
  goal.silencioMs = 0
}

function entornoDe(a) {
  return a.id === ACCION_GOAL ? { env: { CLAUDECODE: '' } } : {}
}

function textoGoal(g) {
  if (g.estado === 'pausado') return 'en pausa: ' + (MOTIVOS_GOAL[g.motivo] || g.motivo)
  if (g.estado === 'terminado') return 'terminado'
  return g.recordatorios > 0 ? 'trabajando · ' + g.recordatorios + ' recordatorios sin avance' : 'trabajando'
}

// filasGoal: en qué está y lo último que eligió, para que nada pase sin que la persona lo pueda ver.
function filasGoal(Text) {
  const g = datos?.goal
  if (!g?.activo) return []
  return [
    Text({ key: 'goal', color: g.estado === 'pausado' ? COLOR.espera : undefined, weight: 'bold', wrap: 'truncate-end', children: ['🎯 Modo goal · ' + textoGoal(g)] }),
    ...(g.elegidas || []).slice(0, 3).map((x, i) => Text({ key: 'goal-' + i, dimColor: true, size: 'caption', wrap: 'truncate-end', children: ['  ✓ ' + x.etiqueta + ' → ' + x.eleccion] })),
  ]
}

async function ocupada($) {
  if (goal.enTurno || llamadas.size > 0) return true
  try {
    return (await $.agent.list()).some((a) => a.status === 'running')
  } catch {
    return false
  }
}

async function cicloGoal($) {
  goal.silencioMs += GOAL_MS
  if (!interactiva || !goal.soportado || goal.corriendo) return
  if (!datos?.goal?.activo || datos.goal.estado === 'terminado') return
  goal.corriendo = true
  try {
    await pedirCicloGoal($)
  } finally {
    goal.corriendo = false
  }
}

async function pedirCicloGoal($) {
  const bin = await binario($)
  const mia = await sesionPropia($)
  const argv = [bin, 'goal', 'ciclo', '--json', '--silencio', String(goal.silencioMs / 1000), ...((await ocupada($)) ? ['--ocupada'] : []), ...(mia ? ['--sesion', mia] : [])]
  let r
  try {
    r = await $.process.run(argv, { timeoutMs: TOPE_ACCION_MS })
  } catch (err) {
    $.ui.log('qdd: el modo goal no corrió: ' + String(err?.message ?? err), { to: 'debug' })
    return
  }
  if (r.exitCode !== 0 && /unknown command|unknown flag/.test(r.stderr || '')) goal.soportado = false
  if (r.exitCode !== 0) return
  let c = null
  try {
    c = JSON.parse(r.stdout)
  } catch {
    return
  }
  if (c?.aviso) $.ui.notify(String(c.aviso), { title: 'qdd' }).catch((err) => $.ui.log('no se notificó: ' + String(err?.message ?? err)))
  if (c?.aviso || c?.elegidas?.length) await leer($)
  if (!c?.mensaje || !String(c.mensaje).startsWith('🎯')) return
  hubo()
  try {
    await aLaIASolo($, c.mensaje)
  } catch (err) {
    $.ui.log('no se le recordó a la IA el modo goal: ' + String(err?.message ?? err))
  }
}

// primeraLectura es lo que abre la sesión. Primero el panel, que es lo que se ve; 'iniciado' marca que los pedidos que ya
// existían se vieron, y lo siguiente que llegue vuelve a abrirlo.
async function primeraLectura($) {
  await leer($)
  // Se abre solo si hay tareas, fichas por aprobar o comandos pedidos; después, cada pedido nuevo lo vuelve a abrir.
  if (hayQueMostrar()) await $.ui.open({ id: PANE, title: TITULO })
  iniciado = true
  if (interactiva) abrirFlujo($)
  if (!herramientasEnPanel) await leerHerramientas($)
  // Cada herramienta guardada es una pestaña, sin quitarle el foco a la conversación (RFC 0011).
  await abrirHerramientas($)
  if (interactiva) await latirTelefono($)
}

// ── Lo que necesita a la persona (MEJ-026, issue #150) ──────────────────────────────────────────────────────────────
// Desde el teléfono no se ve el chat. Al terminar un turno de la conversación principal, qdd recibe el último mensaje de
// la IA y las herramientas que llamó; si le dejó a la persona una pregunta o un comando solo en el chat, dice qué falta
// y el turno vuelve a la IA una vez para que lo deje en el panel. El panel no decide nada: solo anota y pasa el turno.
// Sin terminal (claude -p) no hay persona mirando, y el final del turno no espera a qdd más que PRESUPUESTO_MS.
let turnoHerramientas = [] // { tool, entrada? }: la entrada solo de las que pueden dejar algo en el panel

function anotarHerramienta(e) {
  if (e.agentId) return
  const conEntrada = cambiaElPanel(e) || e.tool === PREGUNTAR
  turnoHerramientas.push({ tool: e.tool, ...(conEntrada ? { entrada: entradaDe(e) } : {}) })
}

async function queFalta($, e) {
  const bin = await binario($)
  const turno = { mensaje: String(e.last_assistant_message || ''), herramientas: turnoHerramientas, ya_devuelto: e.stop_hook_active === true }
  const r = await $.process.run([bin, 'consola', 'fin-de-turno'], { stdin: JSON.stringify(turno), timeoutMs: TOPE_MS })
  if (r.exitCode !== 0) return ''
  return String(JSON.parse(r.stdout).devolver || '')
}

async function faltaAlTerminar($, e) {
  const falta = queFalta($, e).catch((err) => {
    $.ui.log('no se revisó el final del turno: ' + String(err?.message ?? err))
    return ''
  })
  return Promise.race([falta, $.clock.sleep(PRESUPUESTO_MS).then(() => '')])
}

export function register(on) {
  on('session.start', async ($, e, next) => {
    interactiva = e.isInteractive === true
    proyectoDeSesion = String(e.cwd || '').replace(/[\\/]+$/, '').split(/[\\/]/).pop() || ''
    carpetaDeSesion = String(e.cwd || '')
    if (interactiva) {
      $.clock.every(TELEFONO_MS, async () => {
        await latirTelefono($)
      })
      $.clock.every(MEJORAS_MS, async () => {
        await cicloMejoras($)
        await verificarEsperas($)
      })
      $.clock.every(PROPUESTAS_MS, async () => {
        await cicloPropuestas($)
      })
      $.clock.every(GOAL_MS, async () => {
        await cicloGoal($)
      })
      $.clock.every(INTERVALO_MS, async () => {
        await leerDelReloj($)
        await revisarFoto($)
        abrirFlujo($)
        await latirEnVuelo($)
        lecturas += 1
        if (lecturas % CADA_LECTURAS === 0 && !herramientasEnPanel) await leerHerramientas($)
      })
      $.clock.every(LATIDO_MS, async () => {
        latir($)
      })
    }
    try {
      await $.command.register({ name: 'tareas', description: 'Abre el panel de tareas (/tareas cerrar lo cierra)', immediate: true })
    } catch (err) {
      $.ui.log('no se registró /tareas: ' + String(err?.message ?? err))
    }
    const lectura = primeraLectura($).catch((err) => $.ui.log('no se leyó el panel al abrir: ' + String(err?.message ?? err)))
    await Promise.race([lectura, $.clock.sleep(PRESUPUESTO_MS)])
    return next(e)
  })

  on('command.run', { command: 'tareas' }, async ($, e) => {
    if ((e.args || '').trim() === 'cerrar') {
      await $.ui.close({ id: PANE })
      return {}
    }
    await leer($)
    await $.ui.open({ id: PANE, title: TITULO, focus: true })
    await leerHerramientas($)
    await abrirHerramientas($)
    return {}
  })

  // Pulsos de vida (§3.13): cada herramienta del agente y cada subagente laten la tarea en curso. next(e) va primero
  // y sin esperar al pulso.
  // Una tool de qdd o un comando qdd cambian lo que el panel muestra: se relee en el acto, sin esperar a la próxima
  // lectura (sincronía panel–chat, 2026-11-01), y sin que la IA espere a esa lectura.
  // Cada herramienta de la conversación principal queda en curso hasta que termina: si preguntó algo (un permiso) y el
  // teléfono no decidió, la respondió la terminal.
  on('tool.call', async ($, e, next) => {
    pulsar($, 'agente')
    hubo()
    anotarHerramienta(e)
    if (HERRAMIENTAS_SHELL.has(e.tool) && ACTIVA_GOAL.test(String(e.command || ''))) return { deny: 'El modo goal lo activa solo la persona, desde el panel o el teléfono.' }
    if (e.tool === PREGUNTAR && e.questions?.length > 1) return { deny: VARIAS_PREGUNTAS }
    const puerta = await rechazoDePuertas($, e)
    if (puerta.deny) return { deny: puerta.deny }
    const seguir = !e.agentId && e.tool_use_id
    if (seguir) llamadas.set(e.tool_use_id, { tool: e.tool, entrada: entradaDe(e) })
    if (seguir) respaldoSinPermiso($, e, e.tool_use_id).catch((err) => $.ui.log('no se vigiló la pregunta: ' + String(err?.message ?? err)))
    enVuelo += 1
    try {
      if (!cambiaElPanel(e)) return conAviso(await next(e), puerta.aviso)
      const r = await next(e)
      releerSinEsperar($)
      return conAviso(r, puerta.aviso)
    } finally {
      enVuelo -= 1
      if (seguir) {
        llamadas.delete(e.tool_use_id)
        permisosPedidos.delete(clavePermiso(e.tool, entradaDe(e)))
        cerrarPreguntasDe($, e.tool_use_id).catch((err) => $.ui.log('no se cerró la pregunta: ' + String(err?.message ?? err)))
      }
    }
  })

  // Preguntas desde el teléfono: corre al lado del diálogo de la terminal; gana quien responde primero.
  on('classic.PermissionRequest', async ($, e, next) => preguntarAlTelefono($, e, next))

  on('session.end', async ($, e, next) => {
    await vencerPreguntas($)
    await cerrarTelefono($)
    return next(e)
  })

  on('agent.spawn', async ($, e, next) => {
    pulsar($, 'subagente')
    return next(e)
  })

  // El silencio del modo goal: un turno de la conversación principal cuenta como actividad mientras dura.
  on('turn.start', async ($, e, next) => {
    if (!e.agentId) goal.enTurno = true
    if (!e.agentId) turnoHerramientas = []
    hubo()
    return next(e)
  })

  on('turn.complete', async ($, e, next) => {
    hubo()
    if (e.agentId) return next(e)
    goal.enTurno = false
    soltarAvisos($).catch((err) => $.ui.log('no se enviaron los avisos guardados: ' + String(err?.message ?? err)))
    return next(e)
  })

  // Lo que la IA le deja a la persona solo en el chat vuelve a la IA una vez (MEJ-026).
  on('classic.Stop', async ($, e, next) => {
    const r = await next(e)
    if (!interactiva || e.agent_id || e.stop_hook_active || r?.block) return r
    const falta = await faltaAlTerminar($, e)
    if (!falta) return r
    return { ...(r || {}), block: falta }
  })

  // Un ciclo por mensaje (§3.9): lo que ya se vio (el resultado y los pedidos hechos) sale del tablero, y qdd anota el
  // modo de permisos de la IA para decirle cuándo pedir autorización. Con --contexto, qdd dice además qué espera el
  // panel de la persona (solo si cambió) y va a la IA con el mensaje: si ella lo resolvió en el chat, la IA lo refleja.
  on('classic.UserPromptSubmit', async ($, e, next) => {
    resultado = null
    $.ui.invalidate('ui.render')
    if (fueAutomatico(e.prompt)) return next(e)
    const contexto = await contextoDelMensaje($, String(e.permission_mode || ''))
    lleveDelChat($)
    const r = await next(e)
    if (contexto.length === 0) return r
    return { ...(r || {}), additionalContext: [...((r && r.additionalContext) || []), ...contexto] }
  })

  // Atajo desde el chat: la tecla de lo que te espera y Enter lo abren en el panel, sin enviarle nada a la IA.
  on('prompt.submit', async ($, e, next) => {
    hubo()
    if (e.command || e.isMeta) return next(e)
    const a = atajoDe(String(e.text || '').trim())
    if (!a) return next(e)
    atajo($, a, true).catch((err) => $.ui.log('atajo: ' + String(err?.message ?? err)))
    return { drop: '▶ ' + teclaDe(a) + ' · ' + a.etiqueta + ': Enter confirma en el panel, n cancela' }
  })

  // Mientras se escribe la tecla, el chat dice qué abre Enter; un carácter privado lo abre en el acto sin escribirse.
  on('prompt.edit', async ($, e, next) => {
    hubo()
    const privado = privadoDe(e.inputText)
    if (privado) {
      const a = atajoDe(privado)
      if (a) atajo($, a, false).catch((err) => $.ui.log('atajo: ' + String(err?.message ?? err)))
      return { text: e.text, cursor: e.cursor }
    }
    const r = await next(e)
    const a = atajoDe(String(r.text || '').trim())
    if (!a) return r
    const fin = r.text.length
    return { ...r, decorations: [...(r.decorations ?? []), { start: fin, end: fin, virtualText: '  ↵ ' + a.etiqueta, dimColor: true }] }
  })

  // El reproductor terminó: se vuelve a dibujar lo de siempre (o se quita lo que se iba).
  on('ui.message', async ($, e, next) => {
    const fin = e.data && typeof e.data === 'object' ? e.data.fin : undefined
    if (typeof fin !== 'string') return next(e)
    animaciones.delete(fin)
    fantasmas.delete(fin)
    $.ui.invalidate('ui.render')
    return {}
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => banda($, e, next))

  on('ui.render', { component: 'Pane' }, async ($, e, next) => {
    const { Box, Text, Button, Input, Select, Client: cliente } = $.ui.resolve(e)
    Client = CON_CLIENT.has(e.surface) ? cliente || null : null
    pantalla.columnas = e.viewport?.columns || pantalla.columnas
    pantalla.completa = e.viewport?.isFullscreen === true && e.props.placement === 'dock'
    const ancho = e.props.bodyColumns || 40
    if (e.requestId === PANE_FLUJOS) return protegida($, Box, Text, Button, ['flujos', 'Flujos'], () => vistaFlujos($, Box, Text, Button, Input, Select, ancho))
    if (String(e.requestId).startsWith(PANE_FLUJO)) return protegida($, Box, Text, Button, ['flujo', 'Flujo'], () => dibujarFlujo($, Box, Text, Button, Input, Select, e.requestId.slice(PANE_FLUJO.length), ancho))
    if (String(e.requestId).startsWith(PANE_HERRAMIENTA)) return protegida($, Box, Text, Button, ['herramienta', 'Herramienta'], () => dibujarHerramienta($, Box, Text, Button, Input, Select, e.requestId.slice(PANE_HERRAMIENTA.length)))
    if (e.requestId !== PANE) return next(e)
    return dibujar($, Box, Text, Button, Input, Select, e.props.bodyColumns || 40)
  })
}
