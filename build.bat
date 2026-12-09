@echo off
setlocal

set "GOOS=js"
set "GOARCH=wasm"

go build -o web//main.wasm .//cmd//miniwasmfer
if errorlevel 1 (
    echo Build failed.
    exit /b 1
)

for /f "delims=" %%G in ('go env GOROOT') do set "GOROOT=%%G"

if exist "%GOROOT%\lib\wasm\wasm_exec.js" (
    copy /y "%GOROOT%\lib\wasm\wasm_exec.js" "web\wasm_exec.js" >nul
) else if exist "%GOROOT%\misc\wasm\wasm_exec.js" (
    copy /y "%GOROOT%\misc\wasm\wasm_exec.js" "web\wasm_exec.js" >nul
) else (
    echo Could not find wasm_exec.js under %GOROOT%
    exit /b 1
)

echo Built web\main.wasm and copied wasm_exec.js successfully.
endlocal
