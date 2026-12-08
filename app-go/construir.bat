@echo off
chcp 65001 >nul
setlocal
rem Compila los tres programas a la carpeta bin\. Ejecutar desde cualquier lugar.
cd /d "%~dp0"
where go >nul 2>nul || (echo [ERROR] No se encontro Go en el PATH. Instalelo desde https://go.dev/dl & exit /b 1)
if not exist bin mkdir bin

echo Verificando que todo el proyecto compila...
go build ./... || goto :falla
echo Generando ejecutables en bin\ ...
go build -o bin\servidor.exe ./cmd/server || goto :falla
go build -o bin\cliente.exe  ./cmd/client || goto :falla
go build -o bin\interfaz.exe ./cmd/gui    || goto :falla
echo.
echo [OK] Listo: bin\servidor.exe  bin\cliente.exe  bin\interfaz.exe
echo      Ejecutelos desde la carpeta app-go (asi encuentran el archivo .env y la carpeta datos\).
exit /b 0

:falla
echo [ERROR] La compilacion fallo. Revise los mensajes de arriba.
exit /b 1
