package nexus

import "context"

// UpdateResult summarizes explicit Maestro maintenance. NexusUpdated remains
// false because Nexus replacement belongs to the shared Update Service.
type UpdateResult struct {
	NexusUpdated   bool   `json:"nexus_updated"`
	NexusVersion   string `json:"nexus_version"`
	MaestroUpdated bool   `json:"maestro_updated"`
	MaestroVersion string `json:"maestro_version"`
	// MaestroError is one of the MaestroErr* reasons, or "" on success.
	MaestroError       string `json:"maestro_error,omitempty"`
	MaestroErrorDetail string `json:"maestro_error_detail,omitempty"`
	Error              string `json:"error,omitempty"`
}

// PerformSystemUpdate installs the Maestro CLI, or moves it to the newest
// release this Nexus supports. It does not replace the Nexus binary; that
// remains a release-workflow concern.
func PerformSystemUpdate() UpdateResult {
	res := installMaestro(context.Background(), systemMaestroInstallEnv())
	res.Error = "Nexus binary update was not performed; use the release workflow to build and install a new binary"
	return res
}
