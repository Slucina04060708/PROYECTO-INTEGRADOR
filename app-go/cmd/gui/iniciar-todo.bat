@echo off
chcp 65001 >nul
setlocal
rem Inicia los tres programas del sistema en ventanas separadas (Windows).
rem Ubicación: app-go\cmd\gui\iniciar-todo.bat  -> la raíz del repositorio queda 3 carpetas arriba.
pushd "%~dp0..\..\.."
set "RAIZ=%CD%"
popd
set "AUTH=%RAIZ%\auth-service"
set "GOAPP=%RAIZ%\app-go"

echo === Comprobando herramientas ===
where go >nul 2>nul || (echo [ERROR] No se encontro Go en el PATH. Instalelo desde https://go.dev/dl y vuelva a abrir esta ventana. & pause & exit /b 1)
set "PY=python"
where python >nul 2>nul || set "PY=py"
where %PY% >nul 2>nul || (echo [ERROR] No se encontro Python en el PATH. & pause & exit /b 1)
go version
%PY% --version

echo.
echo === Comprobando librerias de Python (FastAPI) ===
%PY% -c "import fastapi, uvicorn, bcrypt, pydantic" 2>nul
if errorlevel 1 (
  echo Faltan librerias. Instalando desde requirements.txt...
  %PY% -m pip install -r "%AUTH%\requirements.txt"
  if errorlevel 1 (echo [ERROR] No se pudieron instalar las librerias. & pause & exit /b 1)
)

echo.
echo === 1/3 Servicio de autenticacion (puerto 8000) ===
start "Autenticacion FastAPI" cmd /k "cd /d "%AUTH%" && %PY% -m uvicorn app.main:app --port 8000"
call :esperar http://127.0.0.1:8000/docs "autenticacion"
if errorlevel 1 exit /b 1

echo.
echo === 2/3 Servidor de correo (puerto 8080) ===
start "Servidor de correo Go" cmd /k "cd /d "%GOAPP%" && go run ./cmd/server"
call :esperar http://127.0.0.1:8080/ "servidor de correo"
if errorlevel 1 exit /b 1

echo.
echo === 3/3 Interfaz grafica ===
start "Interfaz grafica" cmd /k "cd /d "%GOAPP%" && go run ./cmd/gui"
echo.
echo Listo. Se abrira el navegador en http://127.0.0.1:9090
echo Para cerrar todo, cierre las tres ventanas negras (o Ctrl+C en cada una).
exit /b 0

:esperar
rem Espera hasta 60 segundos a que el servicio responda (cualquier respuesta HTTP sirve).
set /a intentos=0
:bucle
curl -s -o nul %1
if not errorlevel 1 (echo [OK] %~2 responde. & exit /b 0)
set /a intentos+=1
if %intentos% geq 60 (echo [ERROR] %~2 no respondio en 60 segundos. Revise su ventana: ahi aparece el motivo. & pause & exit /b 1)
timeout /t 1 /nobreak >nul
goto bucle
