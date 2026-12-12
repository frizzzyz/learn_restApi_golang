// Package migrations menyimpan file SQL yang dijalankan berurutan oleh
// cmd/migrate. File di-embed supaya binary tidak bergantung pada folder kerja.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
