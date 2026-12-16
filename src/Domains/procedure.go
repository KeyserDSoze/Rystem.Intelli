package domains

// Procedure is a local, explicitly selected sequence of built-in recipe IDs.
// It stores no scripts, host output, credentials or authorization.
type Procedure struct {
 Name string `json:"name"`
 Recipes []string `json:"recipes"`
}

// ServiceState is a snapshot from the selected systemd manager, not a
// statement about application-level health.
type ServiceState struct {
 ID, Load, Active, Sub string
}
