# Testing

Run go test ./... and go vet ./... from repository root. Tests use fake model and executor; no real machine modification. Run scripts/build.sh for both Linux architectures. Full model and Ubuntu acceptance (#7) is separate: disposable Ubuntu 22.04/24.04, actual Node/OpenChamber install and service health, intentional errors, denied approval, interruption, ARM64, and clean uninstall. Record commands, versions, exit codes and commit SHA in issues; do not claim support until tested.
