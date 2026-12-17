package selfupdate

import cliforgeSelfupdate "github.com/rios0rios0/cliforge/pkg/selfupdate"

// SelfUpdateAttestation exposes selfUpdateAttestation to the external test package.
func SelfUpdateAttestation() cliforgeSelfupdate.AttestationPolicy { return selfUpdateAttestation() }
