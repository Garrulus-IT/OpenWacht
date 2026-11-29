#Requires -Version 5.1
# SPDX-License-Identifier: AGPL-3.0-only
#
# Authenticode-Signatur der Windows-Dateien eines Releases mit dem Zertifikat
# aus Certum SimplySign (Handbuch Kapitel 15). Läuft auf dem Windows-PC des
# Herausgebers im Wurzelverzeichnis des Repositorys, nachdem der Ausgabeordner
# (CI-Artefakt oder eigener Bau) dort liegt. Reihenfolge wie im Handbuch:
# Programme signieren, MSI aus den signierten Agents neu bauen, MSI signieren,
# Setup-Programme aus den signierten Programmen und MSI neu bauen, Setups
# signieren, Paket der Zentrale und SHA256SUMS neu, alles prüfen (elf
# Signaturen: fünf Programme, zwei MSI, vier Setups; dazu Bau- und
# Signierwerkzeug im Temp-Ordner, damit sie unter Smart App Control starten).
# Die Signatur von SHA256SUMS mit dem Update-Schlüssel (tools/signieren)
# kommt danach offline.
#
# Voraussetzungen: SimplySign Desktop angemeldet (Zertifikat im Speicher
# „Eigene Zertifikate“), Windows SDK (signtool.exe), Go und Git.
#
#   .\tools\signieren\authenticode.ps1 -Fingerabdruck <40 Hexziffern> [-Ordner dist\windows]

param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[0-9A-Fa-f]{40}$')]
    [string]$Fingerabdruck,
    [string]$Ordner = "dist\windows",
    # Zeitstempeldienst von Certum (RFC 3161): Signaturen bleiben nach Ablauf des Zertifikats gültig.
    [string]$Zeitstempel = "http://time.certum.pl"
)

$ErrorActionPreference = "Stop"
$fp = $Fingerabdruck.ToUpperInvariant()

if (-not (Test-Path "internal\update\authenticode.txt")) {
    throw "Bitte im Wurzelverzeichnis des Repositorys starten."
}
if (-not (Test-Path (Join-Path $Ordner "SHA256SUMS"))) {
    throw "In $Ordner fehlt SHA256SUMS: erst bauen (go run ./tools/build -ziele alle) oder das CI-Artefakt dorthin entpacken."
}

# signtool aus dem Windows SDK, neueste Version
$signtool = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\signtool.exe" -ErrorAction SilentlyContinue |
    Sort-Object FullName -Descending | Select-Object -First 1
if (-not $signtool) {
    throw "signtool.exe nicht gefunden. Windows SDK installieren, z. B.: winget install Microsoft.WindowsSDK.10.0.26100"
}

# Zertifikat aus SimplySign im Speicher?
$zert = Get-ChildItem Cert:\CurrentUser\My | Where-Object { $_.Thumbprint -eq $fp }
if (-not $zert) {
    throw "Zertifikat $fp nicht unter Eigene Zertifikate: SimplySign Desktop starten und mit dem Code aus der App anmelden."
}
if ($zert.NotAfter -lt (Get-Date).AddDays(30)) {
    Write-Warning ("Das Zertifikat läuft am {0:dd.MM.yyyy} ab: Nachfolger beantragen (Handbuch Kapitel 15)." -f $zert.NotAfter)
}

# Steht der Fingerabdruck in authenticode.txt? Sonst bietet die Zentrale den Download nicht an.
$liste = Get-Content "internal\update\authenticode.txt" | ForEach-Object { $_.Trim().ToUpperInvariant() } |
    Where-Object { $_ -and -not $_.StartsWith("#") }
if ($liste -notcontains $fp) {
    Write-Warning "$fp steht nicht in internal\update\authenticode.txt (eigener Pull Request, Handbuch Kapitel 15)."
}

# Beschreibung (/d): Windows zeigt sie in der UAC-Abfrage als Programmnamen.
function Beschreibung([string]$Datei) {
    $n = Split-Path $Datei -Leaf
    if ($n -like "openwacht-build.exe" -or $n -like "openwacht-signieren.exe") { return "OpenWacht Werkzeug" }
    if ($n -like "openwacht-agent-setup_*") { return "OpenWacht Agent Setup" }
    if ($n -like "openwacht-desktop-setup_*") { return "OpenWacht Desktop Setup" }
    return "OpenWacht"
}

function Signieren([string[]]$Dateien) {
    foreach ($d in $Dateien) {
        Write-Host "Signiere $d"
        & $signtool.FullName sign /sha1 $fp /fd sha256 /tr $Zeitstempel /td sha256 /d (Beschreibung $d) `
            /du "https://github.com/Garrulus-IT/OpenWacht" $d
        if ($LASTEXITCODE -ne 0) { throw "signtool meldet Fehler $LASTEXITCODE bei $d" }
    }
}

# 0. Bau- und Signierwerkzeug einmal als Datei bauen und signieren. Mit Smart
#    App Control (Windows 11) startet kein unsigniertes Programm aus dem
#    Temp-Ordner, und genau das wäre „go run“. Beide bleiben im Temp-Ordner
#    für die Schritte danach (-pakete-neu, Update-Signaturen offline).
$bau = Join-Path $env:TEMP "openwacht-build.exe"
$sig = Join-Path $env:TEMP "openwacht-signieren.exe"
& go build -o $bau ./tools/build
if ($LASTEXITCODE -ne 0) { throw "Bauwerkzeug bauen fehlgeschlagen." }
& go build -o $sig ./tools/signieren
if ($LASTEXITCODE -ne 0) { throw "Signierwerkzeug bauen fehlgeschlagen." }
Signieren @($bau, $sig)

# 1. Programme (Agent und Desktop-App, amd64 und arm64)
$programme = Get-ChildItem $Ordner -Filter "openwacht-*_windows_*.exe" | Select-Object -ExpandProperty FullName
if (-not $programme) { throw "Keine Windows-Programme in $Ordner." }
Signieren $programme

# 2. MSI aus den signierten Agents neu bauen (reproduzierbar)
& $bau -out $Ordner -msi-neu
if ($LASTEXITCODE -ne 0) { throw "MSI neu bauen fehlgeschlagen." }

# 3. MSI signieren
$msi = Get-ChildItem $Ordner -Filter "openwacht-agent_*.msi" | Select-Object -ExpandProperty FullName
Signieren $msi

# 4. Setup-Programme aus den signierten Programmen und dem signierten MSI neu
#    bauen und signieren
& $bau -out $Ordner -setup-neu
if ($LASTEXITCODE -ne 0) { throw "Setups neu bauen fehlgeschlagen." }
$setups = Get-ChildItem $Ordner -Filter "openwacht-*-setup_*.exe" | Select-Object -ExpandProperty FullName
if (-not $setups) { throw "Keine Setup-Programme in $Ordner." }
Signieren $setups

# 5. Paket der Zentrale mit den signierten Downloads neu, Prüfsummen neu
#    (MSI und Setups haben sich durch die Signatur geändert)
& $bau -out $Ordner -pakete-neu
if ($LASTEXITCODE -ne 0) { throw "Paket der Zentrale und SHA256SUMS neu bauen fehlgeschlagen." }

# 6. Prüfen: gültig, richtiges Zertifikat, mit Zeitstempel
$fehler = 0
$alle = @($programme) + @($msi) + @($setups)
foreach ($d in $alle) {
    $s = Get-AuthenticodeSignature $d
    $ok = $s.Status -eq "Valid" -and $s.SignerCertificate.Thumbprint -eq $fp -and $s.TimeStamperCertificate
    if ($ok) {
        Write-Host ("OK      {0}" -f (Split-Path $d -Leaf))
    } else {
        Write-Host ("FEHLER  {0}: {1} {2}" -f (Split-Path $d -Leaf), $s.Status, $s.StatusMessage)
        $fehler++
    }
}
if ($fehler) { throw "$fehler Datei(en) nicht richtig signiert." }
if ($alle.Count -ne 11) { Write-Warning ("{0} Signaturen statt elf: Fehlt ein Ziel im Bau (go run ./tools/build -ziele alle)?" -f $alle.Count) }
Write-Host "Fertig. Weiter offline (Handbuch Kapitel 15), Stick mit dem Update-Schlüssel eingesteckt:"
Write-Host "  & `"$sig`" -schluessel <schlüsseldatei> -version <version> dist\linux\openwacht-agent_linux_amd64 dist\linux\openwacht-agent_linux_arm64 dist\windows\openwacht-agent_windows_amd64.exe"
Write-Host "  & `"$bau`" -pakete-neu"
Write-Host "  foreach (`$o in 'linux','windows','darwin','freebsd') { & `"$sig`" -schluessel <schlüsseldatei> -summen dist\`$o\SHA256SUMS }"
