// Package deployplanrollback is a small, dependency-free Go library: Generate and validate canary or blue/green deployment plans with traffic steps, metric gates, bake times and explicit rollback criteria, including database migration order. File-only
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package deployplanrollback
