@echo off
setlocal EnableExtensions
title GymPro - Diagnostico de red / WiFi

set "OUT=%USERPROFILE%\Desktop\GymPro-WiFi-Test.txt"
set "BIN=%TEMP%\gympro_300k.bin"
set "UP=%TEMP%\gympro_up.txt"

if exist "%UP%" del /q "%UP%" >nul 2>&1

echo ==================================================
echo  GymPro - Diagnostico de red / WiFi
echo ==================================================
echo.
echo El resultado se guardara en:
echo   %OUT%
echo.
echo No cierres esta ventana. Tarda unos 2 minutos.
echo.

where curl.exe >nul 2>&1
if errorlevel 1 (
    echo [ERROR] No se encontro curl.exe en este equipo.
    echo         Windows 10 1803 o superior lo incluye. Actualiza Windows.
    pause
    exit /b 1
)

> "%OUT%" echo ==================================================
>> "%OUT%" echo  GymPro - Diagnostico de red / WiFi
>> "%OUT%" echo  Equipo:  %COMPUTERNAME%
>> "%OUT%" echo  Usuario: %USERNAME%
>> "%OUT%" echo  Fecha:   %DATE% %TIME%
>> "%OUT%" echo ==================================================
>> "%OUT%" echo.

echo [1/6] Creando archivo de prueba de 300 KB...
powershell -NoProfile -Command "[IO.File]::WriteAllBytes((Join-Path $env:TEMP 'gympro_300k.bin'), (New-Object byte[] 307200))" >> "%OUT%" 2>&1

echo [2/6] Leyendo estado del WiFi...
>> "%OUT%" echo.
>> "%OUT%" echo === ESTADO DEL WIFI ===
netsh wlan show interfaces >> "%OUT%" 2>&1
>> "%OUT%" echo.
>> "%OUT%" echo === DRIVER DEL ADAPTADOR ===
netsh wlan show drivers | findstr /i "nombre name proveedor provider version fecha date tipo radio" >> "%OUT%" 2>&1

echo [3/6] Estadisticas del adaptador (antes)...
>> "%OUT%" echo.
>> "%OUT%" echo === ESTADISTICAS DEL ADAPTADOR (ANTES) ===
powershell -NoProfile -Command "Get-NetAdapterStatistics | Select-Object Name,OutboundPackets,OutboundDiscardedPackets,OutboundPacketErrors | Format-Table -AutoSize" >> "%OUT%" 2>&1

echo [4/6] Subiendo 30 archivos de 300 KB a Cloudflare...
>> "%OUT%" echo.
>> "%OUT%" echo === SUBIDA SOSTENIDA (30 x 300 KB) ===
>> "%OUT%" echo Formato: intento - codigo_http - segundos - bytes_por_segundo
powershell -NoProfile -Command "1..30 | ForEach-Object { $w = & curl.exe -s -o NUL -w '%%{http_code} %%{time_total} %%{speed_upload}' -X POST --data-binary ('@' + $env:TEMP + '\gympro_300k.bin') https://speed.cloudflare.com/__up; Write-Output ('{0,2} - {1}' -f $_, $w); Add-Content -Path (Join-Path $env:TEMP 'gympro_up.txt') -Value $w; Start-Sleep -Milliseconds 500 }" >> "%OUT%" 2>&1

echo [5/6] Midiendo latencia y perdida...
>> "%OUT%" echo.
>> "%OUT%" echo === PING 1.1.1.1 (30 x 1400 bytes) ===
ping -n 30 -l 1400 1.1.1.1 >> "%OUT%" 2>&1
>> "%OUT%" echo.
>> "%OUT%" echo === PING media-mia3-1.cdn.whatsapp.net (15 x 1400 bytes) ===
ping -n 15 -l 1400 media-mia3-1.cdn.whatsapp.net >> "%OUT%" 2>&1
>> "%OUT%" echo.
>> "%OUT%" echo === CONEXION AL HOST DE SUBIDA DE WHATSAPP ===
powershell -NoProfile -Command "& curl.exe -s -o NUL -w 'media-mia3-1: HTTP %%{http_code} en %%{time_total}s' -I https://media-mia3-1.cdn.whatsapp.net/" >> "%OUT%" 2>&1
>> "%OUT%" echo.
>> "%OUT%" echo === CONEXION AL HOST ALTERNO ===
powershell -NoProfile -Command "& curl.exe -s -o NUL -w 'media-mia3-2: HTTP %%{http_code} en %%{time_total}s' -I https://media-mia3-2.cdn.whatsapp.net/" >> "%OUT%" 2>&1

echo [6/6] Resumiendo resultados...
>> "%OUT%" echo.
>> "%OUT%" echo === ESTADISTICAS DEL ADAPTADOR (DESPUES) ===
powershell -NoProfile -Command "Get-NetAdapterStatistics | Select-Object Name,OutboundPackets,OutboundDiscardedPackets,OutboundPacketErrors | Format-Table -AutoSize" >> "%OUT%" 2>&1
>> "%OUT%" echo.
>> "%OUT%" echo === RESUMEN ===
powershell -NoProfile -Command "$l = Get-Content (Join-Path $env:TEMP 'gympro_up.txt') | Where-Object { $_ -match '^\d' }; $p = $l | ForEach-Object { $x = $_ -split ' '; [pscustomobject]@{ c = $x[0]; s = [double]$x[2] } }; $n = $p.Count; if ($n -eq 0) { 'Sin resultados de subida' } else { $ok = @($p | Where-Object { $_.c -eq '200' }).Count; $h = [int][math]::Floor($n / 2); $a1 = ($p[0..($h - 1)] | Measure-Object s -Average).Average; $a2 = ($p[$h..($n - 1)] | Measure-Object s -Average).Average; $var = if ($a1 -gt 0) { [math]::Round(100 * ($a2 - $a1) / $a1, 0) } else { 0 }; 'Subidas correctas: {0} de {1}' -f $ok, $n; 'Velocidad 1a mitad: {0:N0} B/s' -f $a1; 'Velocidad 2a mitad: {0:N0} B/s' -f $a2; 'Variacion 2a vs 1a: {0} por ciento' -f $var; 'Minimo: {0:N0} B/s   Maximo: {1:N0} B/s' -f ($p | Measure-Object s -Minimum).Minimum, ($p | Measure-Object s -Maximum).Maximum; if ($var -lt -40) { 'LECTURA: el enlace se degrada con el uso (compatible con recalentamiento del adaptador).' } elseif ($ok -lt $n) { 'LECTURA: hubo subidas fallidas; revisa firewall, antivirus o driver.' } else { 'LECTURA: subida estable; el problema no esta en el enlace.' } }" >> "%OUT%" 2>&1

del /q "%BIN%" >nul 2>&1
del /q "%UP%" >nul 2>&1

echo.
echo ==================================================
echo  Listo.
echo  Archivo generado:
echo    %OUT%
echo.
echo  Copia ese archivo y envialo para analizarlo.
echo ==================================================
echo.
pause
endlocal
