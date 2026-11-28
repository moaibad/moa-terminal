# IDEAS.md

Ide yang **belum** dikerjakan. Catat di sini dulu, jangan langsung diimplementasikan.

## Fitur
- Indikator status sesi (bekerja / butuh input / selesai) + notifikasi OS
- Tombol aksi cepat dari config (cek GPU, kill proses, dll) dengan konfirmasi
- Ingat tab yang terbuka setelah reboot
- Tema terang
- Cari teks di terminal (addon `search`), dengan shortcut yang tidak bentrok dengan TUI
- Tambah/edit proyek lewat UI
- Tray icon
- Auto-update
- CLI `cmd/moa_cli` (memakai `client/`): `moa list`, `moa new <proyek>`
- Usage opencode / 9router (API dashboard butuh login, tidak terdokumentasi)
- Provider `generic` dari config (CLI apa pun tanpa kode)
- Dukungan macOS + build CI

## Penyempurnaan dari temuan V0
- Deteksi "menunggu input" agy yang lebih akurat (sekarang: deteksi layar + tombol manual)
- Popup terstruktur untuk izin claude (saat `skipPermissions: false`) dan persetujuan plan: perlu verifikasi pemetaan tombolnya dulu
- AskUserQuestion multi-pertanyaan / multi-select sebagai popup terstruktur
- RAM jendela (~230 MB private, didominasi WebView2): coba buang xterm untuk tab yang lama tidak dibuka, atau UI native (Go) di masa depan
- Bundle JS ~720 KB: pecah highlight.js / xterm-webgl dengan dynamic import
