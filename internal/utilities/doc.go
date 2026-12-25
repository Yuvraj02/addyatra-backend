// Package utilities is the root for shared internal helpers that cross modules.
//
// Subpackages (llm, media, validation, conversion, time) must remain free of
// module business logic and must not import internal/modules.
//
// Prefer module helpers/ when logic is specific to one domain.
package utilities
