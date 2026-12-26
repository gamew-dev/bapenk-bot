# bapenk-bot

Bot Discord buat server **Gamew**, ditulis pakai Go dan [discordgo](https://github.com/bwmarrin/discordgo).

## Fitur

| Ketik di chat | Yang terjadi |
| --- | --- |
| `pagi`, `siang`, `sore`, `malam` | Dibalas salam random |
| `turu`, `ngantuk`, `gtw`, `sepi`, `mabar`, dll. | Dibalas celetukan random |
| `ping` | Cek latency bot |
| `lic` | Pesan dihapus, diganti emoji |
| `.say <teks>` | Bot ngulang teksnya (ga bisa ping @everyone, role, atau user) |

- Kata kunci harus sama persis dengan isi pesan, huruf besar/kecil bebas.
- Tiap hari Minggu (WIB), sebagian besar balasan dapat bonus "bsok senin".

## Cara menjalankan

Butuh [Go](https://go.dev/dl/) 1.27.1 ke atas dan token bot dari [Discord Developer Portal](https://discord.com/developers/applications).

1. Di Developer Portal, buka menu **Bot**, lalu nyalakan **Message Content Intent**.
2. Undang bot ke server dengan izin **View Channels**, **Send Messages**, **Read Message History**, **Add Reactions**, **Use External Emojis**, dan **Manage Messages**.
3. Clone repo dan siapkan `.env`:

   ```bash
   git clone https://github.com/gamew-dev/bapenk-bot.git
   cd bapenk-bot
   cp .env.example .env
   ```

4. Isi `DISCORD_TOKEN` di `.env`, lalu jalankan:

   ```bash
   go run .
   ```

Kalau muncul `bot online`, berarti sudah jalan.

> Jangan pernah commit file `.env` atau membagikan token bot.

## Nambah balasan

Tambahkan rule baru ke `responseRules` di `internal/responds/rules.go`:

```go
{
	Keywords: []string{"halo", "hai"},
	Replies: []string{
		"halo juga {user}",
		"apaan",
	},
},
```

`{user}` otomatis diganti username pengirim. Opsi lain:

| Opsi | Fungsi |
| --- | --- |
| `Reactions` | Kasih reaksi emoji ke pesan |
| `DeleteOriginal` | Hapus pesan pengirim |
| `SundayReminder` | Kirim "bsok senin" kalau hari Minggu |

## Struktur

```
main.go               titik masuk
internal/core/        config dan koneksi Discord
internal/commands/    command (.say)
internal/responds/    balasan kata kunci
```
