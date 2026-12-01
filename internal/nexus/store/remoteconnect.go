package store

import "github.com/IAPro-Community/IAPro-SDK/remoteconnect"

// RemoteConnectSequences uses the canonical SDK implementation over the
// existing Nexus database. Schema is installed by migration 0043. This does
// not enroll devices, generate credentials or enable remote access.
func (s *Store) RemoteConnectSequences() (*remoteconnect.SQLiteSequences, error) {
	return remoteconnect.NewSQLiteSequences(s.DB())
}
