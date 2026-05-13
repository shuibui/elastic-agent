$ErrorActionPreference = "Stop"

Write-Host "-- Fixing CRLF in git checkout --"
git config core.autocrlf input
git rm --quiet --cached -r .
git reset --quiet --hard

$env:GOTMPDIR = "$env:BUILDKITE_BUILD_CHECKOUT_PATH"

Write-Host "--- Build"
mage build

if ($LASTEXITCODE -ne 0) {
  exit 1
}

Write-Host "--- Unit tests"
$env:TEST_COVERAGE = $true
if ($env:PROCESSOR_ARCHITECTURE -ne "ARM64") {
  $env:RACE_DETECTOR = $true
}
# Diagnostic: disable async preemption to determine whether the intermittent
# "unexpected signal during runtime execution / (*unwinder).next" Windows panic
# is triggered by the async-preemption + stack-shrink interaction documented in
# golang/go#77975 (partially fixed in Go 1.26.2; broader fix CL 753560 not yet
# backported to 1.26). Remove once the upstream fix lands in a Go patch we use,
# or if this makes no difference (which would point to a different root cause).
# GOTRACEBACK=crash ensures we get the full goroutine dump on any panic.
$env:GODEBUG = "asyncpreemptoff=1"
$env:GOTRACEBACK = "crash"
mage unitTest
# Copy coverage file to build directory so it can be downloaded as an artifact
Write-Host "--- Prepare artifacts"
$buildkiteJobId = $env:BUILDKITE_JOB_ID
Move-Item -Path "build/TEST-go-unit.cov" -Destination "coverage-$buildkiteJobId.out"
Move-Item -Path "build/TEST-go-unit.xml" -Destination "build/TEST-$buildkiteJobId.xml"
if ($LASTEXITCODE -ne 0) {
  exit 1
}


