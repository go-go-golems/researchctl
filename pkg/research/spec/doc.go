// Package spec defines the canonical researchctl project graph IR.
//
// The types in this package are the source of truth for research projects.
// CLI commands, JavaScript grammar builders, validators, filesystem writers,
// renderers, and future sync targets should all consume or produce these
// structures rather than inventing parallel representations.
package spec
