param(
    [Parameter(Mandatory = $true)]
    [string]$SourceDirectory,
    [Parameter(Mandatory = $true)]
    [string]$DestinationDirectory
)

$ErrorActionPreference = "Stop"

$sourceNode = Join-Path $SourceDirectory "node.exe"
$sourceBundle = Join-Path $SourceDirectory "whatsapp-engine-bundle"
$destinationNode = Join-Path $DestinationDirectory "node.exe"

if (!(Test-Path -LiteralPath $sourceNode -PathType Leaf)) {
    throw "Node runtime not found: $sourceNode"
}
if (!(Test-Path -LiteralPath $sourceBundle -PathType Container)) {
    throw "WhatsApp engine bundle not found: $sourceBundle"
}

New-Item -ItemType Directory -Force -Path $DestinationDirectory | Out-Null

$sameNode = $false
if (Test-Path -LiteralPath $destinationNode -PathType Leaf) {
    $fileCompare = Join-Path $env:SystemRoot "System32\fc.exe"
    & $fileCompare /b $sourceNode $destinationNode *> $null
    if ($LASTEXITCODE -eq 0) {
        $sameNode = $true
    } elseif ($LASTEXITCODE -ne 1) {
        throw "Could not compare Node runtime files (fc.exe exit code $LASTEXITCODE)"
    }
}

if (!$sameNode) {
    Copy-Item -LiteralPath $sourceNode -Destination $destinationNode -Force
}

Copy-Item -LiteralPath $sourceBundle -Destination $DestinationDirectory -Recurse -Force
