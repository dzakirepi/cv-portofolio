package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// Folder content ikut dimasukkan ke dalam program saat build,
// supaya tetap tersedia di server seperti Vercel.
//
//go:embed all:content
var embeddedContent embed.FS

// ensureContentDir memakai folder content di disk jika ada (mode lokal:
// ubah file lalu refresh). Jika tidak ada, salin konten bawaan ke folder sementara.
func ensureContentDir(dir string) string {
	if st, err := os.Stat(filepath.Join(dir, "profile.json")); err == nil && !st.IsDir() {
		return dir
	}
	sub, err := fs.Sub(embeddedContent, "content")
	if err != nil {
		log.Printf("[content] embed gagal: %v", err)
		return dir
	}
	tmp := filepath.Join(os.TempDir(), "portfolio-content")
	err = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(tmp, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := fs.ReadFile(sub, p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		log.Printf("[content] gagal menyalin konten bawaan: %v", err)
		return dir
	}
	log.Printf("[content] folder %s tidak ditemukan, memakai konten bawaan", dir)
	return tmp
}