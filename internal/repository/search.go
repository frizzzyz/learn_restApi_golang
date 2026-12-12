package repository

import "strings"

// likePattern membungkus kata kunci untuk ILIKE dan menetralkan wildcard
// yang diketik pengguna, supaya pencarian tidak berubah jadi pola bebas.
func likePattern(keyword string) string {
	escaped := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	).Replace(keyword)
	return "%" + escaped + "%"
}
