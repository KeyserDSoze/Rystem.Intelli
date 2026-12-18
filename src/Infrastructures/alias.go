package infrastructures

// AliasName is the second command name for the same Intelli executable.
const AliasName = "rystem"

// intelliMarker appears in every Intelli binary (the HTTP user agent), which
// lets Windows tell a stale Intelli copy from an unrelated rystem.exe.
var intelliMarker = []byte("Rystem.Intelli updater")
