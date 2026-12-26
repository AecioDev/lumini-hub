@echo off
rem Compila os quatro servicos em Backend\bin e abre uma janela para cada um.
rem Os executaveis tem nome fixo, para o firewall do Windows pedir liberacao uma vez so.
rem "run_services.bat compilar" so compila, sem abrir os servicos.
setlocal
set "RAIZ=%~dp0"
set "SERVICOS=api.auth api.core api.integrations api.gateway"

echo ===================================================
echo Compilando Microsservicos e API Gateway - Lumini Hub
echo ===================================================
echo.

if not exist "%RAIZ%bin" mkdir "%RAIZ%bin"

rem O go build trocaria o arquivo de um servico aberto sem avisar: confere antes.
set "ABERTOS="
for %%S in (%SERVICOS%) do call :conferir %%S
if defined ABERTOS goto em_uso

for %%S in (%SERVICOS%) do (
    call :compilar %%S
    if errorlevel 1 goto falhou
)

echo.
if /i "%~1"=="compilar" (
    echo Compilacao concluida em "%RAIZ%bin".
    exit /b 0
)

call :abrir api.auth 4001
call :abrir api.core 4002
call :abrir api.integrations 4007
call :abrir api.gateway 4000

echo.
echo ===================================================
echo Todos os servicos foram abertos em janelas separadas.
echo API Gateway rodando e escutando em http://localhost:4000
echo ===================================================
echo.
pause
exit /b 0

:conferir
rem Abrir para acrescentar falha quando o executavel esta em uso; nada e gravado nele.
if not exist "%RAIZ%bin\%1.exe" exit /b 0
2>nul (>>"%RAIZ%bin\%1.exe" call;) || set "ABERTOS=%ABERTOS% %1"
exit /b 0

:compilar
echo Compilando %1...
pushd "%RAIZ%microservices\%1" || exit /b 1
go build -o "%RAIZ%bin\%1.exe" main.go
if errorlevel 1 (
    popd
    set "FALHOU=%1"
    exit /b 1
)
popd
exit /b 0

:abrir
echo Iniciando %1 na porta %2...
start "Lumini Hub - %1 (Porta %2)" /D "%RAIZ%microservices\%1" cmd /k "..\..\bin\%1.exe"
exit /b 0

:em_uso
echo Ainda em execucao:%ABERTOS%
echo Feche as janelas desses servicos e rode este script de novo. Nada foi compilado nem aberto.
goto erro

:falhou
echo.
echo ERRO ao compilar o %FALHOU%. Nenhum servico foi aberto.

:erro
echo.
if /i not "%~1"=="compilar" pause
exit /b 1
