"""Crea una cuenta de supervisor. Solo se ejecuta en la consola del servidor.
Uso (dentro de auth-service):  python crear_supervisor.py nombre.apellidoXX"""
import getpass, os, sys

os.chdir(os.path.dirname(os.path.abspath(__file__)))
from fastapi import HTTPException
from app.main import RegistroReq, crear_usuario

if len(sys.argv) != 2:
    sys.exit("Uso: python crear_supervisor.py nombre.apellidoXX")
clave = os.environ.get("CLAVE_SUPERVISOR") or getpass.getpass("Contraseña: ")
try:
    print(crear_usuario(RegistroReq(usuario=sys.argv[1], password=clave, rol="supervisor"))["mensaje"])
except HTTPException as e:
    sys.exit(e.detail)
