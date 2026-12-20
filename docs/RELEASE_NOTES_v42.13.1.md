# Release Notes - v42.13.1

This patch fixes a panic in the full Go bootstrap generator and updates the checked-in payloads.

- The generator handles the extracted string pool and rebuilds against its own output. `make bootstrap-regeneration-check` verifies that the second generation is byte-for-byte identical and runs runtime checks and interpreter fixtures against the regenerated files.
- `joker.pprint/print-table` uses the generated implementation for OSC 8 hyperlinks. The executable no longer embeds pprint source as a fallback.

The public Go module and CLI paths remain under `github.com/rcarmo/go-joker/v42`. Release builds use Go 1.27.3 and the default no-cgo FFI backend.
