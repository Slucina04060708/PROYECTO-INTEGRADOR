"""Pruebas de seguridad Fase 4. Encender FastAPI (8000), servidor Go (8080) y GUI (9090).
Uso, desde la raíz del repositorio:  python pruebas_fase4.py
Crea cuentas de prueba nuevas en cada ejecución; no imprime contraseñas ni tokens."""
import json, os, random, secrets, string, subprocess, sys, urllib.request as u, urllib.error, http.cookiejar as cj

AUTH, SRV, GUI = "http://127.0.0.1:8000", "http://127.0.0.1:8080/api", "http://127.0.0.1:9090/gui/api"
CLAVE = "Ab1#" + secrets.token_urlsafe(12)

def post(url, datos, op=None):
    req = u.Request(url, json.dumps(datos).encode(), {"Content-Type": "application/json"})
    try:
        r = (op or u.build_opener()).open(req)
        return r.status, json.load(r)
    except urllib.error.HTTPError as e:
        return e.code, json.load(e)

def navegador():
    return u.build_opener(u.HTTPCookieProcessor(cj.CookieJar()))

def nombre(base):
    return base + "." + "".join(random.choices(string.ascii_lowercase, k=6)) + "01"

def ver(pid, titulo, res, esperado):
    estado, c = res
    codigo = c.get("codigo", estado)
    print(f"\n{pid} - {titulo}\n  Esperado: {esperado} | Obtenido: {codigo}"
          f"\n  Mensaje: {c.get('mensaje') or c.get('detail')}"
          f"\n  Resultado: {'CUMPLE' if codigo == esperado else 'NO CUMPLE'}")

def registrar(usuario, rol="operativo", clave=CLAVE):
    return post(AUTH + "/register", {"usuario": usuario, "password": clave, "rol": rol})

def entrar(usuario, clave=CLAVE):
    s = navegador()
    return s, post(GUI, {"accion": "login", "usuario": usuario, "password": clave}, s)

A, B, C, SUP, BLQ = map(nombre, ["ana", "beto", "carla", "sofia", "diego"])
for usuario in [A, B, C, BLQ]:
    registrar(usuario)
# Código actual: el supervisor se registra por /register. Si ya se restringió, se usa la consola.
if registrar(SUP, "supervisor")[0] == 403:
    subprocess.run([sys.executable, "crear_supervisor.py", SUP], cwd="auth-service",
                   env={**os.environ, "CLAVE_SUPERVISOR": CLAVE}, check=True)
print("Cuentas de prueba:", A, B, C, SUP, BLQ)

sa, r = entrar(A)
ver("P01", "Login con credenciales válidas", r, 200)
ver("P02", "Contraseña incorrecta", entrar(B, "Incorrecta#2026x")[1], 401)
ver("P03", "Formato de usuario inválido", entrar("usuario_prueba")[1], 400)
ver("P04", "Bandeja sin sesión", post(GUI, {"accion": "entrada"}, navegador()), 401)
ver("P05", "Token falso directo al servidor", post(SRV, {"accion": "entrada", "token": "falso"}), 401)

correo = lambda para, **extra: {"accion": "enviar", "correo": {"destinatario": para, "asunto": "Prueba", "cuerpo": "Texto de prueba Fase 4", **extra}}
ver("P06", "Envío autorizado desde sesión propia", post(GUI, correo(B), sa), 200)

sb, _ = entrar(B)
ajeno = post(GUI, correo(C), sb)[1]["mensaje"].split()[-1]
ver("P07", "Leer correo ajeno " + ajeno, post(GUI, {"accion": "leer", "id_correo": ajeno}, sa), 403)
ver("P08", "Eliminar correo ajeno " + ajeno, post(GUI, {"accion": "eliminar", "id_correo": ajeno}, sa), 403)

post(GUI, correo(B, remitente=C, asunto="Suplantacion"), sa)
falsos = [m for m in post(GUI, {"accion": "salida"}, sa)[1].get("correos", []) if m["asunto"] == "Suplantacion"]
print(f"\nP09 - Alterar remitente\n  Enviado como: {C}\n  Guardado como: {falsos[-1]['remitente']}"
      f"\n  Resultado: {'CUMPLE' if falsos[-1]['remitente'] == A else 'NO CUMPLE'}")

ss, _ = entrar(SUP)
ver("P10", "Supervisor intenta enviar", post(GUI, correo(B), ss), 403)
ver("P11", "Operativo intenta ver auditoría", post(GUI, {"accion": "ver_auditoria"}, sa), 403)
ver("P12", "Registro con contraseña débil", registrar(nombre("eva"), clave="123456"), 400)

for i in range(1, 4):
    r = post(AUTH + "/login", {"usuario": BLQ, "password": "Incorrecta#2026x"})
ver("P13", "Bloqueo al tercer intento fallido", r, 403)

t1 = post(SRV, {"accion": "login", "usuario": C, "password": CLAVE})[1]["token"]
post(SRV, {"accion": "login", "usuario": C, "password": CLAVE})
ver("P14", "Token anterior tras un nuevo login", post(SRV, {"accion": "entrada", "token": t1}), 401)

ver("P18", "Registro libre con rol supervisor (debería rechazarse)", registrar(nombre("intruso"), "supervisor"), 403)
