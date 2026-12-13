'use strict';
/* Correos Internos (Go) - interfaz gráfica.
   Toda la comunicación pasa por /gui/api (cmd/gui/main.go), que reutiliza el
   cliente Go existente. El token de sesión nunca llega al navegador.
   El contenido de los correos se inserta siempre con textContent (sin innerHTML). */

const MSG_SIN_CONEXION = 'No se pudo conectar con el servidor. Intente nuevamente en unos minutos o avise al área de sistemas.';

const estado = {
  vista: 'cargando', usuario: '', rol: '',
  entrada: [], salida: [],
  busqueda: '', abierto: null, origen: 'bandeja',
  borrador: { para: '', asunto: '', cuerpo: '' },
};

/* ---------- utilidades DOM ---------- */
const ICONOS = {
  mail: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 7 9 6 9-6"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 4-6 8-6s8 2 8 6"/>',
  lock: '<rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
  eye: '<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>',
  eyeoff: '<path d="M3 3l18 18"/><path d="M10.6 5.1A10 10 0 0 1 12 5c6 0 10 7 10 7a17 17 0 0 1-3.2 3.9M6.6 6.6A17 17 0 0 0 2 12s4 7 10 7a9.700 9.700 0 0 0 4.200-1"/>',
  login: '<path d="M4 12h12"/><path d="m12 7 5 5-5 5"/><path d="M20 4v16"/>',
  shield: '<path d="M12 3 4 6v6c0 5 3.500 8 8 9 4.500-1 8-4 8-9V6z"/><path d="m9 12 2 2 4-4"/>',
  inbox: '<path d="M3 13l3-8h12l3 8"/><path d="M3 13v6h18v-6h-5a4 4 0 0 1-8 0z"/>',
  send: '<path d="M21 3 10 14"/><path d="M21 3l-7 18-4-7-7-4z"/>',
  pen: '<path d="M4 20l1-4L17 4l3 3L8 19z"/><path d="m14 7 3 3"/>',
  trash: '<path d="M4 7h16"/><path d="M9 7V4h6v3"/><path d="M6 7l1 13h10l1-13"/><path d="M10 11v6M14 11v6"/>',
  star: '<path d="m12 3 2.700 5.600 6.100.9-4.400 4.300 1 6.100L12 17l-5.400 2.900 1-6.100L3.200 9.500l6.100-.9z"/>',
  back: '<path d="M20 12H5"/><path d="m11 6-6 6 6 6"/>',
  reply: '<path d="M10 8 4 13l6 5"/><path d="M4 13h9a7 7 0 0 1 7 7"/>',
  replyall: '<path d="M7 8 2 13l5 5"/><path d="M12 8 7 13l5 5"/><path d="M7 13h6a7 7 0 0 1 7 7"/>',
  forward: '<path d="m14 8 6 5-6 5"/><path d="M20 13h-9a7 7 0 0 0-7 7"/>',
  search: '<circle cx="11" cy="11" r="6"/><path d="m20 20-4.500-4.500"/>',
  refresh: '<path d="M20 11a8 8 0 0 0-14-4L4 9"/><path d="M4 4v5h5"/><path d="M4 13a8 8 0 0 0 14 4l2-2"/><path d="M20 20v-5h-5"/>',
  logout: '<path d="M9 4H5v16h4"/><path d="M16 8l4 4-4 4"/><path d="M20 12H9"/>',
  clipboard: '<rect x="6" y="4" width="12" height="17" rx="2"/><path d="M9 4h6v3H9z"/><path d="M9 12h6M9 16h4"/>',
};
function ico(nombre) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('class', 'ico');
  s.setAttribute('aria-hidden', 'true');
  s.innerHTML = ICONOS[nombre] || ''; // constante interna, nunca datos del usuario
  return s;
}
function h(tag, attrs, ...hijos) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v === false || v == null) continue;
    if (k === 'class') el.className = v;
    else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'text') el.textContent = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  for (const c of hijos.flat()) {
    if (c == null || c === false) continue;
    el.append(c.nodeType ? c : document.createTextNode(String(c)));
  }
  return el;
}
const $app = document.getElementById('app');
function montar(nodo, titulo) {
  $app.replaceChildren(nodo);
  const t = $app.querySelector('[data-foco]');
  if (t) { t.setAttribute('tabindex', '-1'); t.focus({ preventScroll: true }); }
  document.title = (titulo ? titulo + ' - ' : '') + 'Correos Internos (Go)';
}
const ETIQUETA = { ok: '[OK] ', error: '[ERROR] ', info: '[INFO] ' };
const etiquetar = (tipo, texto) => (ETIQUETA[tipo] || '') + texto;
function mensajeForm(el, tipo, texto) { el.hidden = false; el.className = 'mensaje-form ' + tipo; el.textContent = etiquetar(tipo, texto); }
let temporizadorAviso;
function aviso(texto, tipo) {
  const el = document.getElementById('aviso');
  el.textContent = etiquetar(tipo, texto);
  el.className = 'aviso ' + (tipo || '');
  el.hidden = false;
  clearTimeout(temporizadorAviso);
  temporizadorAviso = setTimeout(() => { el.hidden = true; }, 5000);
}
function confirmar(titulo, texto, botonOk) {
  return new Promise(resolve => {
    const d = h('dialog', { 'aria-labelledby': 'dlg-t' },
      h('h3', { id: 'dlg-t', text: titulo }), h('p', { text: texto }),
      h('div', { class: 'barra-botones' },
        h('button', { class: 'btn btn-sec', type: 'button', text: 'Cancelar', onclick: () => d.close('no') }),
        h('button', { class: 'btn btn-primario', type: 'button', text: botonOk, onclick: () => d.close('si') })));
    d.addEventListener('close', () => { d.remove(); resolve(d.returnValue === 'si'); });
    document.body.append(d);
    d.showModal();
  });
}

/* ---------- datos locales (favoritos / papelera de la sesión) ---------- */
const claveFav = () => 'favoritos:' + estado.usuario;
const clavePap = () => 'papelera:' + estado.usuario;
function leerLS(almacen, clave) { try { return JSON.parse(almacen.getItem(clave)) || []; } catch (e) { return []; } }
function guardarLS(almacen, clave, v) { try { almacen.setItem(clave, JSON.stringify(v)); } catch (e) { /* sin almacenamiento */ } }
const esFavorito = id => leerLS(sessionStorage, claveFav()).includes(id);
function alternarFavorito(id) {
  const f = leerLS(sessionStorage, claveFav());
  const i = f.indexOf(id);
  if (i >= 0) f.splice(i, 1); else f.push(id);
  guardarLS(sessionStorage, claveFav(), f);
}
const papelera = () => leerLS(sessionStorage, clavePap());

/* ---------- formato ---------- */
const iniciales = u => (u || '?').split(/[._\-\s]+/).filter(Boolean).slice(0, 2).map(p => p[0].toUpperCase()).join('') || '?';
const dosDig = n => String(n).padStart(2, '0');
function hora(iso, largo) {
  const d = new Date(iso); if (isNaN(d)) return '';
  const hoy = new Date(), ayer = new Date(); ayer.setDate(hoy.getDate() - 1);
  const mismo = (a, b) => a.toDateString() === b.toDateString();
  const hm = dosDig(d.getHours()) + ':' + dosDig(d.getMinutes());
  if (mismo(d, hoy)) return largo ? 'Hoy, ' + hm : hm;
  if (mismo(d, ayer)) return largo ? 'Ayer, ' + hm : 'Ayer';
  const opciones = { day: 'numeric', month: 'short' };
  if (d.getFullYear() !== hoy.getFullYear()) opciones.year = 'numeric'; // sin año sería ambiguo
  const corto = d.toLocaleDateString('es', opciones).replace('.', '');
  return largo ? corto + ', ' + hm : corto;
}
// Fecha y hora completas (marca de tiempo del correo, RF-SW-02.2 / 02.3).
function fechaCompleta(iso) {
  const d = new Date(iso); if (isNaN(d)) return '';
  return d.toLocaleString('es', { day: 'numeric', month: 'long', year: 'numeric', hour: '2-digit', minute: '2-digit' });
}
const porFecha = (a, b) => new Date(b.fecha_envio) - new Date(a.fecha_envio);
const noLeidos = () => estado.entrada.filter(c => !c.leido).length;
const textoNoLeidos = () => { const n = noLeidos(); return n === 0 ? 'No tienes correos sin leer' : n === 1 ? 'Tienes 1 correo no leído' : `Tienes ${n} correos no leídos`; };

/* ---------- comunicación ---------- */
async function post(ruta, datos) {
  try {
    const r = await fetch(ruta, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(datos || {}) });
    return await r.json();
  } catch (e) {
    return { exito: false, codigo: 503, mensaje: MSG_SIN_CONEXION, autenticado: !!estado.usuario, usuario: estado.usuario, rol_activo: estado.rol };
  }
}
// Mensajes accionables y sin códigos técnicos internos ([C-04], [ERROR 401], etc.).
function mensajeAmable(res) {
  if (res.codigo === 503) {
    const t = res.mensaje || '';
    if (/fastapi|autenticaci/i.test(t)) return 'No se pudo conectar con el servicio de autenticación. Intente nuevamente en unos minutos o avise al área de sistemas.';
    if (/servidor go/i.test(t)) return 'No se pudo conectar con el servidor de correo. Intente nuevamente en unos minutos o avise al área de sistemas.';
    return MSG_SIN_CONEXION;
  }
  let m = (res.mensaje || 'No se pudo completar la acción.').replace(/^\s*\[(C-\d+|ERROR[^\]]*)\]\s*/i, '').replace(/^\d{3}:\s*/, '').replace(/\s*\(\d{3}\s[^)]*\)/g, '');
  const sinPunto = m.replace(/[.\s]+$/, '');
  if (res.codigo === 401 && /inactividad/i.test(m)) m = 'Su sesión se cerró por inactividad. Inicie sesión nuevamente.';
  else if (res.codigo === 401 && /token|sesi[oó]n/i.test(m)) m = 'Su sesión expiró o se abrió en otro equipo. Inicie sesión nuevamente.';
  else if (res.codigo === 401) m = sinPunto + '. Verifique su usuario y contraseña.';
  else if (res.codigo === 404) m = sinPunto + '. Verifique el nombre de usuario e inténtelo de nuevo.';
  else if (res.codigo === 400) m = sinPunto + '. Revise los datos e inténtelo de nuevo.';
  else if (res.codigo === 403 && /rol|supervisor|colaborador|exclusiv/i.test(m)) m = sinPunto + '. Si necesita este acceso, avise al área de sistemas.';
  return m;
}
async function api(accion, datos) {
  const estabaAutenticado = !!estado.usuario;
  const res = await post('/gui/api', Object.assign({ accion }, datos || {}));
  if (accion !== 'login' && estabaAutenticado && res.autenticado === false && res.codigo !== 503 && res.codigo !== 400) {
    // La sesión terminó (inactividad C-02, token vencido o reemplazado).
    reiniciarSesionLocal();
    mostrarLogin(mensajeAmable(res), 'error');
    return null;
  }
  return res;
}
function reiniciarSesionLocal() {
  clearTimeout(temporizadorInactividad);
  try { sessionStorage.removeItem(clavePap()); sessionStorage.removeItem(claveFav()); } catch (e) { /* nada */ }
  Object.assign(estado, { usuario: '', rol: '', entrada: [], salida: [], busqueda: '', abierto: null, borrador: { para: '', asunto: '', cuerpo: '' } });
}

/* ---------- login (las cuentas las gestiona el servicio de autenticación) ---------- */
function ilustracion() {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('viewBox', '0 0 280 240'); s.setAttribute('role', 'img'); s.setAttribute('aria-label', 'Ilustración de un sobre de correo');
  s.innerHTML = '<path d="M30 190c30-60 40-80 70-120" stroke="#6B9080" stroke-width="3" fill="none"/>' +
    '<ellipse cx="62" cy="150" rx="26" ry="11" transform="rotate(-50 62 150)" fill="#A4C3B2"/>' +
    '<ellipse cx="86" cy="110" rx="22" ry="9" transform="rotate(-60 86 110)" fill="#6B9080" opacity=".8"/>' +
    '<ellipse cx="40" cy="185" rx="20" ry="8" transform="rotate(-20 40 185)" fill="#6B9080" opacity=".8"/>' +
    '<rect x="70" y="80" width="170" height="115" rx="12" fill="#6B9080"/>' +
    '<rect x="92" y="52" width="125" height="85" rx="8" fill="#F6FFF8" transform="rotate(-6 150 95)"/>' +
    '<path d="M110 80h80M110 95h80M110 110h55" stroke="#A4C3B2" stroke-width="5" stroke-linecap="round" transform="rotate(-6 150 95)"/>' +
    '<path d="M70 92l85 62 85-62v90a12 12 0 0 1-12 12H82a12 12 0 0 1-12-12z" fill="#A4C3B2"/>' +
    '<path d="M70 92l85 62 85-62" stroke="#4F7A68" stroke-width="3" fill="none" stroke-linejoin="round"/>';
  return s;
}
function campoClave(id, etiqueta) {
  const entrada = h('input', { id, type: 'password', autocomplete: 'off', required: true });
  const ver = h('button', { class: 'btn-icono', type: 'button', 'aria-label': 'Mostrar contraseña', 'aria-pressed': 'false' }, ico('eye'));
  ver.addEventListener('click', () => {
    const mostrar = entrada.type === 'password';
    entrada.type = mostrar ? 'text' : 'password';
    ver.setAttribute('aria-pressed', String(mostrar));
    ver.setAttribute('aria-label', mostrar ? 'Ocultar contraseña' : 'Mostrar contraseña');
    ver.replaceChildren(ico(mostrar ? 'eyeoff' : 'eye'));
  });
  return h('div', { class: 'campo' }, h('label', { for: id, text: etiqueta }), h('div', { class: 'entrada' }, ico('lock'), entrada, ver));
}
function mostrarLogin(mensajeInicial, tipo) {
  estado.vista = 'login';
  const msg = h('div', { id: 'msg-login', role: 'alert', hidden: !mensajeInicial, class: 'mensaje-form ' + (tipo || 'error'), text: mensajeInicial ? etiquetar(tipo || 'error', mensajeInicial) : '' });
  const usuario = h('input', { id: 'usuario', type: 'text', autocomplete: 'off', required: true, placeholder: 'Ej.: alejandro.lopez97' });
  const boton = h('button', { class: 'btn btn-primario', type: 'submit' }, ico('login'), 'Iniciar sesión');
  const form = h('form', { class: 'form-login', novalidate: true, 'aria-labelledby': 'tit-login',
    onsubmit: async ev => {
      ev.preventDefault();
      const u = usuario.value.trim(), p = form.querySelector('#clave').value;
      if (!u || !p) { mensajeForm(msg, 'error', 'Complete su usuario y su contraseña para continuar.'); return; }
      boton.disabled = true; msg.hidden = true;
      const res = await post('/gui/api', { accion: 'login', usuario: u, password: p });
      boton.disabled = false;
      if (!res.exito) { mensajeForm(msg, 'error', mensajeAmable(res)); form.querySelector('#clave').value = ''; return; }
      Object.assign(estado, { usuario: res.usuario, rol: res.rol_activo });
      await entrarAlSistema();
    } },
    h('div', { class: 'logo-app', 'aria-hidden': 'true' }, ico('mail')),
    h('h1', { id: 'tit-login', 'data-foco': true, text: 'Correos Internos (Go)' }),
    h('p', { class: 'subtitulo', text: 'Sistema de Gestión de Correos Internos' }),
    h('p', { class: 'invitacion', text: 'Inicia sesión para continuar' }),
    msg,
    h('div', { class: 'campo' }, h('label', { for: 'usuario', text: 'Usuario' }), h('div', { class: 'entrada' }, ico('user'), usuario)),
    campoClave('clave', 'Contraseña'),
    boton,
    h('div', { class: 'nota-seguridad' }, ico('shield'), 'Inicio de sesión protegido y verificado'),
    h('p', { class: 'pie-login' }, '¿No tiene cuenta? ', h('button', { class: 'enlace', type: 'button', onclick: () => mostrarRegistro() }, 'Crear una cuenta')),
    h('p', { class: 'pie-login ayuda-campo', text: '¿Problemas para ingresar? Comuníquese con el área de sistemas.' }));
  montar(h('main', { class: 'pantalla-login', id: 'principal', tabindex: '-1' }, h('div', { class: 'tarjeta-login' }, h('div', { class: 'ilustracion' }, ilustracion()), form)), 'Iniciar sesión');
}
/* ---------- registro de usuario (opción [2] del cliente de consola; lo valida FastAPI, C-01) ---------- */
function mostrarRegistro() {
  estado.vista = 'registro';
  const msg = h('div', { id: 'msg-registro', role: 'alert', hidden: true, class: 'mensaje-form error' });
  const usuario = h('input', { id: 'usuario-nuevo', type: 'text', autocomplete: 'off', required: true, placeholder: 'Ej.: alejandro.lopez97', 'aria-describedby': 'ayuda-usuario-nuevo' });
  const rol = h('select', { id: 'rol-nuevo' },
    h('option', { value: 'operativo', text: 'Operativo' }),
    h('option', { value: 'administrativo', text: 'Administrativo' }),
    h('option', { value: 'supervisor', text: 'Supervisor (solo auditoría)' }));
  const boton = h('button', { class: 'btn btn-primario', type: 'submit' }, ico('user'), 'Crear cuenta');
  const form = h('form', { class: 'form-login', novalidate: true, 'aria-labelledby': 'tit-registro',
    onsubmit: async ev => {
      ev.preventDefault();
      const u = usuario.value.trim(), c1 = form.querySelector('#clave-nueva'), c2 = form.querySelector('#clave-confirmar');
      if (!u || !c1.value) { mensajeForm(msg, 'error', 'Complete el usuario y la contraseña para crear la cuenta.'); return; }
      if (c1.value !== c2.value) { mensajeForm(msg, 'error', 'Las contraseñas no coinciden. Escríbalas de nuevo.'); c2.value = ''; return; }
      boton.disabled = true; msg.hidden = true;
      const res = await post('/gui/registrar', { usuario: u, password: c1.value, rol: rol.value });
      boton.disabled = false;
      if (!res.exito) { mensajeForm(msg, 'error', mensajeAmable(res)); c1.value = ''; c2.value = ''; return; }
      mostrarLogin('Cuenta «' + u + '» creada con el rol ' + rol.value + '. Ya puede iniciar sesión.', 'ok');
    } },
    h('div', { class: 'logo-app', 'aria-hidden': 'true' }, ico('user')),
    h('h1', { id: 'tit-registro', 'data-foco': true, text: 'Crear una cuenta' }),
    h('p', { class: 'subtitulo', text: 'Correos Internos (Go)' }),
    msg,
    h('div', { class: 'campo' }, h('label', { for: 'usuario-nuevo', text: 'Usuario nuevo' }), h('div', { class: 'entrada' }, ico('user'), usuario)),
    h('p', { id: 'ayuda-usuario-nuevo', class: 'ayuda-campo', text: 'Formato: nombre.apellido seguido de los dos últimos dígitos de su cédula (por ejemplo, alejandro.lopez97).' }),
    campoClave('clave-nueva', 'Contraseña'),
    campoClave('clave-confirmar', 'Repita la contraseña'),
    h('p', { class: 'ayuda-campo', text: 'La contraseña debe tener al menos 10 caracteres, con mayúsculas, minúsculas, un número y un símbolo, y no puede incluir su usuario ni «123456».' }),
    h('div', { class: 'campo' }, h('label', { for: 'rol-nuevo', text: 'Rol' }), h('div', { class: 'entrada' }, rol)),
    boton,
    h('p', { class: 'pie-login' }, h('button', { class: 'enlace', type: 'button', onclick: () => mostrarLogin() }, 'Volver a iniciar sesión')));
  montar(h('main', { class: 'pantalla-login', id: 'principal', tabindex: '-1' }, h('div', { class: 'tarjeta-login' }, h('div', { class: 'ilustracion' }, ilustracion()), form)), 'Crear una cuenta');
}
/* ---------- estructura principal ---------- */
async function entrarAlSistema() {
  ultimoAviso = 0; actividadUsuario(); // arranca el control de inactividad (C-02)
  if (estado.rol === 'supervisor') { irA('auditoria'); return; }
  await cargarEntrada();
  irA('bandeja');
}
async function cargarEntrada() {
  const res = await api('entrada');
  if (!res) return false;
  if (!res.exito) { aviso(mensajeAmable(res), 'error'); return false; }
  estado.entrada = (res.correos || []).sort(porFecha);
  return true;
}
async function cargarSalida() {
  const res = await api('salida');
  if (!res) return false;
  if (!res.exito) { aviso(mensajeAmable(res), 'error'); return false; }
  estado.salida = (res.correos || []).sort(porFecha);
  return true;
}
function itemMenu(vista, icono, texto, extra) {
  const activo = estado.vista === vista || (vista === 'bandeja' && estado.vista === 'leer' && estado.origen === 'bandeja') ||
    (vista === 'enviados' && estado.vista === 'leer' && estado.origen === 'enviados');
  return h('button', { class: 'item-menu', type: 'button', 'aria-current': activo ? 'page' : false, onclick: () => irA(vista) },
    ico(icono), texto, extra);
}
function armazon(titulo, subtitulo, acciones, cuerpo, iconoTitulo) {
  const esSup = estado.rol === 'supervisor';
  const menu = esSup
    ? [itemMenu('auditoria', 'clipboard', 'Auditoría')]
    : [itemMenu('bandeja', 'inbox', 'Bandeja de entrada', noLeidos() ? h('span', { class: 'insignia', 'aria-label': noLeidos() + ' sin leer', text: noLeidos() }) : null),
       itemMenu('enviados', 'send', 'Enviados'), itemMenu('redactar', 'pen', 'Redactar'), itemMenu('papelera', 'trash', 'Papelera')];
  const lateral = h('aside', { class: 'lateral' },
    h('div', { class: 'marca' }, ico('mail'), 'Correos Internos (Go)'),
    h('nav', { 'aria-label': 'Menú principal' }, menu),
    h('div', { class: 'espacio' }),
    h('div', { class: 'perfil' }, h('div', { class: 'avatar', 'aria-hidden': 'true', text: iniciales(estado.usuario) }),
      h('div', {}, h('b', { text: estado.usuario }), h('small', {}, h('span', { class: 'punto-ok', 'aria-hidden': 'true' }), 'Usuario autenticado', ' · ', estado.rol))),
    h('button', { class: 'item-menu', type: 'button', onclick: cerrarSesion }, ico('logout'), 'Cerrar sesión'));
  const encabezado = titulo ? h('header', { class: 'encabezado' },
    iconoTitulo ? h('span', { class: 'icono-titulo' }, ico(iconoTitulo)) : null,
    h('div', {}, h('h2', { 'data-foco': true, text: titulo }), subtitulo ? h('small', { text: subtitulo }) : null),
    h('div', { class: 'acciones' }, acciones)) : null;
  return h('div', { class: 'shell' }, lateral, h('main', { class: 'contenido', id: 'principal', tabindex: '-1' },
    h('h1', { class: 'solo-lectores', text: 'Correos Internos (Go)' }), encabezado, cuerpo));
}
async function irA(vista) {
  estado.vista = vista;
  if (vista === 'bandeja') { await cargarEntrada(); if (estado.vista !== 'bandeja') return; return vistaLista('bandeja'); }
  if (vista === 'enviados') { await cargarSalida(); if (estado.vista !== 'enviados') return; return vistaLista('enviados'); }
  if (vista === 'papelera') return vistaLista('papelera');
  if (vista === 'redactar') return vistaRedactar();
  if (vista === 'auditoria') return vistaAuditoria();
}
async function cerrarSesion() {
  await post('/gui/salir');
  reiniciarSesionLocal();
  mostrarLogin('Sesión cerrada correctamente.', 'info');
}

/* ---------- listas ---------- */
function vistaLista(tipo) {
  const datos = tipo === 'bandeja' ? estado.entrada : tipo === 'enviados' ? estado.salida : papelera().sort(porFecha);
  const titulos = { bandeja: 'Bandeja de entrada', enviados: 'Enviados', papelera: 'Papelera' };
  const iconos = { bandeja: 'inbox', enviados: 'send', papelera: 'trash' };
  const subs = { bandeja: textoNoLeidos(), enviados: datos.length === 1 ? '1 correo enviado' : datos.length + ' correos enviados',
    papelera: 'Correos eliminados durante esta sesión' };
  const lista = h('ul', { class: 'lista', 'aria-label': titulos[tipo] });
  const pintar = () => {
    const q = estado.busqueda.trim().toLowerCase();
    const vis = datos.filter(c => !q || [c.id, c.remitente, c.destinatario, c.asunto, c.cuerpo].join(' ').toLowerCase().includes(q));
    lista.replaceChildren();
    if (!vis.length) {
      lista.append(h('li', { class: 'vacio' }, ico(iconos[tipo]), h('p', { text: q ? 'No se encontraron correos con esa búsqueda.' :
        tipo === 'bandeja' ? 'No tiene mensajes en la bandeja.' : tipo === 'enviados' ? 'Aún no ha enviado mensajes.' : 'La papelera está vacía.' })));
      return;
    }
    vis.forEach(c => lista.append(filaCorreo(c, tipo)));
  };
  const buscador = h('div', { class: 'entrada buscador' }, ico('search'),
    h('input', { type: 'search', 'aria-label': 'Buscar correo por texto o por ID', placeholder: 'Buscar texto o ID...', value: estado.busqueda,
      oninput: ev => { estado.busqueda = ev.target.value; pintar(); } }));
  const acciones = [buscador];
  if (tipo !== 'papelera') acciones.push(h('button', { class: 'btn btn-sec', type: 'button', onclick: () => irA(tipo) }, ico('refresh'), 'Actualizar'));
  const cuerpo = h('div', { class: 'cuerpo' },
    tipo === 'papelera' ? h('p', { class: 'ayuda-campo', text: 'Aquí se muestran los correos que eliminó en esta sesión. El sistema los marca como eliminados y ya no aparecen en sus bandejas.' }) : null,
    lista);
  pintar();
  montar(armazon(titulos[tipo], subs[tipo], acciones, cuerpo, iconos[tipo]), titulos[tipo]);
  const q = buscador.querySelector('input');
  if (estado.busqueda) q.setSelectionRange(q.value.length, q.value.length);
}
function filaCorreo(c, tipo) {
  const mio = c.remitente === estado.usuario;
  const quien = tipo === 'enviados' || (tipo === 'papelera' && mio) ? c.destinatario : c.remitente;
  const sinLeer = tipo === 'bandeja' && !c.leido;
  const fav = esFavorito(c.id);
  const abrir = h('button', { class: 'abrir', type: 'button', onclick: () => abrirCorreo(c, tipo) },
    h('span', { class: 'asunto', text: c.asunto || '(sin asunto)' }),
    h('span', { class: 'vista-previa', text: c.id + ' · ' + (c.cuerpo || '').replace(/\s+/g, ' ').slice(0, 80) }));
  const estrella = h('button', { class: 'btn-icono estrella' + (fav ? ' activa' : ''), type: 'button', 'aria-pressed': String(fav), 'aria-label': fav ? 'Quitar de favoritos' : 'Marcar como favorito',
    onclick: ev => { alternarFavorito(c.id); const a = esFavorito(c.id); ev.currentTarget.classList.toggle('activa', a); ev.currentTarget.setAttribute('aria-pressed', String(a));
      ev.currentTarget.setAttribute('aria-label', a ? 'Quitar de favoritos' : 'Marcar como favorito'); } }, ico('star'));
  const borrar = tipo === 'papelera' ? h('span') : h('button', { class: 'btn-icono btn-papelera', type: 'button', 'aria-label': 'Eliminar correo', onclick: () => eliminar(c, tipo) }, ico('trash'));
  return h('li', { class: 'fila' + (sinLeer ? ' no-leido' : '') },
    tipo === 'bandeja' ? h('span', { class: 'estado-lectura' + (sinLeer ? ' nuevo' : ''), text: sinLeer ? '[NO LEÍDO]' : '[LEÍDO]' }) : h('span'),
    h('div', { class: 'avatar', 'aria-hidden': 'true', text: iniciales(quien) }),
    h('span', { class: 'remitente', text: (tipo === 'enviados' ? 'Para: ' : '') + quien }),
    abrir, h('time', { class: 'hora', datetime: c.fecha_envio, title: fechaCompleta(c.fecha_envio), text: hora(c.fecha_envio) }), estrella, borrar);
}

/* ---------- lectura ---------- */
async function abrirCorreo(c, origen) {
  if (origen === 'papelera') { estado.abierto = c; estado.origen = 'papelera'; estado.vista = 'leer'; return vistaLeer(); }
  const res = await api('leer', { id_correo: c.id });
  if (!res) return;
  if (!res.exito || !res.correo) { aviso(mensajeAmable(res), 'error'); return; }
  const idx = estado.entrada.findIndex(x => x.id === c.id);
  if (idx >= 0) estado.entrada[idx].leido = true;
  estado.abierto = res.correo; estado.origen = origen; estado.vista = 'leer';
  vistaLeer();
}
function vistaLeer() {
  const c = estado.abierto, enPap = estado.origen === 'papelera';
  const mio = c.remitente === estado.usuario;
  const fav = esFavorito(c.id);
  const volver = { bandeja: ['bandeja', 'Volver a la bandeja'], enviados: ['enviados', 'Volver a enviados'], papelera: ['papelera', 'Volver a la papelera'] }[estado.origen];
  const otro = mio ? c.destinatario : c.remitente;
  const estrella = h('button', { class: 'btn-icono estrella' + (fav ? ' activa' : ''), type: 'button', 'aria-pressed': String(fav), 'aria-label': fav ? 'Quitar de favoritos' : 'Marcar como favorito',
    onclick: ev => { alternarFavorito(c.id); const a = esFavorito(c.id); ev.currentTarget.classList.toggle('activa', a); ev.currentTarget.setAttribute('aria-pressed', String(a)); } }, ico('star'));
  const botones = enPap ? null : h('div', { class: 'fila-acciones' },
    h('button', { class: 'btn btn-sec', type: 'button', onclick: () => responder(c) }, ico('reply'), 'Responder'),
    h('button', { class: 'btn btn-sec', type: 'button', onclick: () => reenviar(c) }, ico('forward'), 'Reenviar'),
    h('button', { class: 'btn btn-sec', type: 'button', onclick: () => eliminar(c, estado.origen) }, ico('trash'), 'Eliminar'));
  const cuerpo = h('div', {},
    h('div', { class: 'volver' }, h('button', { class: 'btn btn-sec', type: 'button', onclick: () => irA(volver[0]) }, ico('back'), volver[1])),
    h('div', { class: 'cuerpo' }, h('article', { class: 'tarjeta' },
      h('div', { class: 'cabecera-correo' }, h('div', { class: 'avatar', 'aria-hidden': 'true', text: iniciales(otro) }),
        h('div', { class: 'meta' }, h('b', { text: c.remitente }), h('small', { text: (mio ? 'para ' + c.destinatario : 'para mí') + ' · ID ' + c.id })),
        h('small', {}, h('time', { datetime: c.fecha_envio, text: fechaCompleta(c.fecha_envio) })), estrella),
      h('h2', { class: 'asunto-grande', 'data-foco': true, text: c.asunto || '(sin asunto)' }),
      h('p', { class: 'texto-correo', text: c.cuerpo }), botones)));
  montar(armazon(null, null, null, cuerpo), c.asunto);
}
function responder(c) {
  const otro = c.remitente === estado.usuario ? c.destinatario : c.remitente;
  const asunto = /^re:/i.test(c.asunto) ? c.asunto : 'Re: ' + c.asunto;
  estado.borrador = { para: otro, asunto, cuerpo: '\n\n--- ' + c.remitente + ' escribió ---\n' + c.cuerpo };
  irA('redactar');
}
function reenviar(c) {
  const asunto = /^(fwd|rv):/i.test(c.asunto) ? c.asunto : 'Fwd: ' + c.asunto;
  estado.borrador = { para: '', asunto, cuerpo: '\n\n--- Mensaje reenviado de ' + c.remitente + ' ---\n' + c.cuerpo };
  irA('redactar');
}
async function eliminar(c, origen) {
  const ok = await confirmar('¿Eliminar este correo?', 'El sistema marca el correo como eliminado (eliminación lógica) y deja de mostrarse en las bandejas, también para la otra persona. Aquí lo verá en la papelera de esta sesión.', 'Eliminar');
  if (!ok) return;
  const res = await api('eliminar', { id_correo: c.id });
  if (!res) return;
  if (!res.exito) { aviso(mensajeAmable(res), 'error'); return; }
  const p = papelera(); p.push(c); guardarLS(sessionStorage, clavePap(), p);
  estado.entrada = estado.entrada.filter(x => x.id !== c.id);
  estado.salida = estado.salida.filter(x => x.id !== c.id);
  aviso('Correo movido a la papelera.', 'ok');
  irA(origen === 'enviados' ? 'enviados' : 'bandeja');
}

/* ---------- redactar ---------- */
function vistaRedactar() {
  const b = estado.borrador;
  const msg = h('div', { role: 'alert', hidden: true, class: 'mensaje-form error' });
  const asunto = h('input', { id: 'asunto', type: 'text', value: b.asunto, oninput: e => { b.asunto = e.target.value; } });
  const cuerpoTxt = h('textarea', { id: 'texto', 'aria-label': 'Mensaje', oninput: e => { b.cuerpo = e.target.value; } });
  cuerpoTxt.value = b.cuerpo;
  const zonaPara = h('div', { class: 'entrada' });
  const pintarPara = () => {
    zonaPara.replaceChildren();
    if (b.para) {
      zonaPara.append(h('span', { class: 'etiqueta-dest' }, b.para,
        h('button', { type: 'button', 'aria-label': 'Quitar destinatario ' + b.para, onclick: () => { b.para = ''; pintarPara(); zonaPara.querySelector('input').focus(); } }, '×')));
    } else {
      const inp = h('input', { id: 'para', type: 'text', 'aria-label': 'Para', placeholder: 'usuario.destino', autocomplete: 'off',
        onkeydown: e => { if (e.key === 'Enter' && inp.value.trim()) { e.preventDefault(); b.para = inp.value.trim(); pintarPara(); asunto.focus(); } },
        onblur: () => { if (inp.value.trim()) { b.para = inp.value.trim(); pintarPara(); } } });
      zonaPara.append(inp);
    }
  };
  pintarPara();
  const hayContenido = () => b.para || b.asunto.trim() || b.cuerpo.trim();
  const enviarBtn = h('button', { class: 'btn btn-primario', type: 'submit' }, ico('send'), 'Enviar');
  const form = h('form', { class: 'form-redactar', novalidate: true,
    onsubmit: async ev => {
      ev.preventDefault();
      const pendiente = zonaPara.querySelector('input'); if (pendiente && pendiente.value.trim()) b.para = pendiente.value.trim();
      if (!b.para || !b.asunto.trim() || !b.cuerpo.trim()) { mensajeForm(msg, 'error', 'Escriba un usuario válido en el campo Para, un asunto y el mensaje para enviar el correo.'); return; }
      enviarBtn.disabled = true; msg.hidden = true;
      const res = await api('enviar', { correo: { destinatario: b.para, asunto: b.asunto.trim(), cuerpo: b.cuerpo } });
      enviarBtn.disabled = false;
      if (!res) return;
      if (!res.exito) { mensajeForm(msg, 'error', mensajeAmable(res)); return; }
      estado.borrador = { para: '', asunto: '', cuerpo: '' };
      aviso('Correo enviado correctamente. (' + res.mensaje + ')', 'ok');
      irA('enviados');
    } },
    msg,
    h('div', { class: 'fila-form' }, h('label', { for: 'para', text: 'Para:' }), zonaPara),
    h('div', { class: 'fila-form' }, h('label', { for: 'asunto', text: 'Asunto:' }), h('div', { class: 'entrada' }, asunto)),
    cuerpoTxt,
    h('div', { class: 'barra-botones' },
      h('button', { class: 'btn btn-sec', type: 'button', onclick: async () => {
        if (hayContenido() && !(await confirmar('¿Descartar el mensaje?', 'Se perderá lo que escribió.', 'Descartar'))) return;
        estado.borrador = { para: '', asunto: '', cuerpo: '' };
        irA(estado.rol === 'supervisor' ? 'auditoria' : 'bandeja');
      } }, ico('trash'), 'Descartar'), enviarBtn));
  montar(armazon('Redactar correo', null, null, h('div', { class: 'cuerpo' }, form), 'pen'), 'Redactar correo');
}

/* ---------- auditoría (solo supervisor) ---------- */
function vistaAuditoria() {
  const salida = h('div', { class: 'cargando', role: 'status', text: 'Consultando el panel de auditoría...' });
  const panel = h('div', { class: 'tarjeta panel-info' }, h('h3', { text: 'Panel de auditoría' }), salida);
  const actualizar = h('button', { class: 'btn btn-sec', type: 'button', onclick: () => irA('auditoria') }, ico('refresh'), 'Actualizar');
  montar(armazon('Auditoría', 'Módulo exclusivo para Supervisor Técnico', [actualizar], h('div', { class: 'cuerpo' }, panel), 'clipboard'), 'Auditoría');
  api('ver_auditoria').then(res => {
    if (!res) return;
    if (!res.exito) {
      salida.className = 'mensaje-form error';
      salida.textContent = etiquetar('error', mensajeAmable(res));
      return;
    }
    const registros = res.registros || [];
    salida.replaceWith(h('div', {},
      h('p', { class: 'mensaje-form info', text: etiquetar('info', res.mensaje) }),
      registros.length
        ? h('ol', { class: 'registros', 'aria-label': 'Eventos de auditoría, en orden cronológico' }, registros.map(l => h('li', { text: l })))
        : h('p', { class: 'ayuda-campo', text: 'Aún no hay eventos registrados.' })));
  });
}

/* ---------- inactividad (C-02): se mide con acciones reales del usuario ---------- */
const INACTIVIDAD_MS = 10 * 60 * 1000;
let temporizadorInactividad = null, ultimoAviso = 0;
function actividadUsuario() {
  if (!estado.usuario) return;
  clearTimeout(temporizadorInactividad);
  temporizadorInactividad = setTimeout(cerrarPorInactividad, INACTIVIDAD_MS);
  const ahora = Date.now();
  if (ahora - ultimoAviso > 30000) { ultimoAviso = ahora; post('/gui/actividad'); } // el servidor también cuenta solo acciones reales
}
async function cerrarPorInactividad() {
  if (!estado.usuario) return;
  await post('/gui/salir');
  reiniciarSesionLocal();
  mostrarLogin('Su sesión se cerró por inactividad. Inicie sesión nuevamente.', 'info');
}
['keydown', 'pointerdown', 'scroll', 'touchstart'].forEach(ev => document.addEventListener(ev, actividadUsuario, { passive: true, capture: true }));

/* ---------- arranque ---------- */
(async function iniciar() {
  const res = await post('/gui/estado');
  // /gui/estado se consulta por POST para evitar que otra página lea la sesión.
  if (res && res.autenticado) { Object.assign(estado, { usuario: res.usuario, rol: res.rol_activo }); await entrarAlSistema(); }
  else mostrarLogin();
})();