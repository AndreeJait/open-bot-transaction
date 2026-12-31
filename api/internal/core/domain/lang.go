package domain

import (
	"fmt"
	"strings"
)

// Lang is a language of the panel and the bot.
type Lang string

// Languages. Texts are written in Indonesian; lang.go holds the English.
const (
	Indonesian Lang = "id"
	English    Lang = "en"
)

// ParseLang returns the language of a code like "en" or "en-US", and
// Indonesian for anything else.
func ParseLang(s string) Lang {
	if strings.HasPrefix(strings.ToLower(s), "en") {
		return English
	}
	return Indonesian
}

// T returns text in l, with args filled in as fmt.Sprintf does. A test
// checks that every text used in the code is in the catalog.
func (l Lang) T(text string, args ...any) string {
	if l == English {
		if en := catalog[text]; en != "" {
			text = en
		}
	}
	if len(args) == 0 {
		return text
	}
	return fmt.Sprintf(text, args...)
}

// Category returns a suggested category in l. Other names stay as typed.
func (l Lang) Category(name string) string {
	if en := categoryNames[name]; l == English && en != "" {
		return en
	}
	return name
}

// CanonicalCategory turns the English name of a suggested category into the
// stored, Indonesian one, so a book has one "Makan & Minum" whatever
// language its members use.
func CanonicalCategory(name string) string {
	for id, en := range categoryNames {
		if strings.EqualFold(name, en) || strings.EqualFold(name, id) {
			return id
		}
	}
	return name
}

var categoryNames = map[string]string{
	"Makan & Minum": "Food & drink", "Transportasi": "Transport", "Belanja": "Shopping", "Tagihan": "Bills", "Kesehatan": "Health",
	"Pendidikan": "Education", "Hiburan": "Entertainment", "Keluarga": "Family", "Bahan Baku": "Ingredients", "Stok Barang": "Stock",
	"Gaji Karyawan": "Staff wages", "Sewa": "Rent", "Transfer": "Transfer", "Lainnya": "Other", "Penjualan": "Sales", "Gaji": "Salary",
	"Bonus": "Bonus", "Hadiah": "Gift", "Investasi": "Investment",
}

var catalog = map[string]string{
	// Things.
	"pengguna": "user", "sesi": "session", "buku": "book", "anggota": "member", "kontak": "contact", "pengirim": "sender", "pesan": "message",
	"transaksi": "transaction", "dokumen": "slip", "barang": "item", "laporan": "report", "admin": "admin",

	// Errors.
	"%s tidak ditemukan": "%s not found", "%s sudah ada": "%s already exists",
	"email sudah dipakai": "this email is already in use", "nomor HP sudah dipakai": "this phone number is already in use",
	"kontak itu sudah ada di daftar":                                  "this contact is already on the list",
	"nama wajib diisi, maksimal 100 karakter":                         "enter a name, at most 100 characters",
	"alamat email tidak valid":                                        "this email address is not valid",
	"isi email atau nomor HP":                                         "enter an email or a phone number",
	"nomor HP tidak valid":                                            "this phone number is not valid",
	"nama buku wajib diisi, maksimal 100 karakter":                    "enter a book name, at most 100 characters",
	"jenis buku harus personal atau merchant":                         "the kind of book must be personal or merchant",
	"warna buku tidak dikenal":                                        "unknown book color",
	"zona waktu tidak dikenal":                                        "unknown time zone",
	"batas harian tidak valid":                                        "the daily limit is not valid",
	"isi username atau ID angka":                                      "enter a user name or a numeric ID",
	"kanal tidak dikenal":                                             "unknown channel",
	"bahasa tidak dikenal":                                            "unknown language",
	"tanggal harus berbentuk 2026-12-30":                              "the date must look like 2026-12-30",
	"pilih pemasukan atau pengeluaran":                                "choose income or expense",
	"jumlah harus lebih dari Rp0":                                     "the amount must be more than Rp0",
	"rentang tanggal tidak valid (maksimal 2 tahun)":                  "the date range is not valid (at most 2 years)",
	"dokumen masih dibaca, tunggu sebentar":                           "the slip is still being read, wait a moment",
	"dokumen sudah dicatat":                                           "the slip is already recorded",
	"dokumen sudah dibuang":                                           "the slip was already discarded",
	"dokumen tidak ditemukan":                                         "slip not found",
	"buku tidak ditemukan":                                            "book not found",
	"jenis transaksi tidak dikenal":                                   "unknown kind of transaction",
	"gambar lebih dari 10 MB":                                         "the image is larger than 10 MB",
	"kirim gambar JPG, PNG atau WebP (PDF belum bisa)":                "send a JPG, PNG or WebP image (PDF is not supported yet)",
	"batas %d dokumen per hari sudah habis, coba lagi besok":          "the limit of %d slips a day is used up, try again tomorrow",
	"jumlah tidak terbaca, isi jumlahnya":                             "the amount could not be read, please enter it",
	"maksimal 200 barang":                                             "at most 200 items",
	"barang %q tidak valid":                                           "item %q is not valid",
	"email/nomor HP atau kata sandi salah":                            "wrong email, phone number or password",
	"silakan masuk dulu":                                              "please log in first",
	"sesi berakhir, silakan masuk lagi":                               "your session has ended, please log in again",
	"kata sandi minimal %d karakter":                                  "the password needs at least %d characters",
	"kata sandi sekarang salah":                                       "the current password is wrong",
	"harus ada minimal satu admin aktif":                              "at least one active admin must remain",
	"pindahkan dulu kontak bot pengguna ini ke buku lain":             "first move this user's bot contacts to another book",
	"pengguna itu bukan anggota buku yang dipilih":                    "that user is not a member of the chosen book",
	"gambar ditolak layanan OCR (%d)":                                 "the OCR service refused the image (%d)",
	"WAHA_WEBHOOK_URL belum diisi":                                    "WAHA_WEBHOOK_URL is not set",
	"sesi WAHA %q belum dibuat. Buat dan pindai QR di dashboard WAHA": "the WAHA session %q does not exist yet. Create it and scan the QR in the WAHA dashboard",
	"pindai QR di dashboard WAHA dengan nomor bot":                    "scan the QR in the WAHA dashboard with the bot's number",
	"status sesi WAHA: %s":                                            "WAHA session status: %s",
	"khusus admin":                                                    "admins only",
	"isian terlalu panjang":                                           "the input is too long",
	"terlalu banyak percobaan masuk, coba lagi beberapa menit lagi":   "too many login attempts, try again in a few minutes",
	"cursor tidak valid":                                              "the cursor is not valid",
	"pilih gambar dulu":                                               "choose an image first",
	"gambar gagal diunggah, coba lagi":                                "the upload failed, try again",
	"WhatsApp belum dikonfigurasi di server":                          "WhatsApp is not set up on the server",
	"alamat panel tidak cocok dengan PUBLIC_URL":                      "the panel's address does not match PUBLIC_URL",

	// Why a slip is not read yet. Stored in Indonesian, shown translated.
	"Gambar tidak bisa dibaca":                                      "The image could not be read",
	"Layanan OCR tidak menjawab":                                    "The OCR service did not answer",
	"Layanan OCR sedang tidak bisa dihubungi, dicoba lagi otomatis": "The OCR service cannot be reached, trying again automatically",

	// The bot.
	helpID:           helpEN,
	"Buku aktif: %s": "Active book: %s",
	"Pemasukan":      "Income", "Pengeluaran": "Expense", "Buang": "Discard", "Batalkan": "Undo", "Slip": "Slip", "Dokumen": "Slip",
	"jumlah tidak terbaca":                                "the amount could not be read",
	"jumlah + admin tidak sama dengan total":              "amount plus fee is not the total",
	"tanggal di nomor referensi beda dengan tanggal slip": "the date in the reference is not the slip's date",
	"sebagian %s mungkin tidak terbaca":                   "part of the %s may be missing",
	"nama penerima":                                       "receiver's name", "nama pengirim": "sender's name", "nomor referensi": "reference", "jumlah": "amount", "total": "total", "nama toko": "shop name", "isi slip": "slip",
	"❌ %s (%s). Coba foto ulang yang lebih jelas, atau ketik saja, misalnya \"belanja 50rb\".": "❌ %s (%s). Take a clearer photo, or just type it, like \"groceries 50k\".",
	"kode %s": "code %s", "Jumlah": "Amount", "Admin": "Fee", "Total": "Total", "Dari": "From", "Ke": "To", "Ref": "Ref", "Tanggal": "Date",
	"… dan %d barang lagi": "… and %d more items",
	"Nomor referensi ini sudah pernah dikirim. Buang kalau dobel.":    "This reference was sent before. Discard it if it is a duplicate.",
	"Tanggal slip terlalu jauh, jadi dicatat dengan tanggal hari ini": "The slip's date is too far away, so today's date is used",
	"Balas dengan jumlahnya, misalnya: keluar 52rb %s":                "Reply with the amount, like: out 52k %s",
	"%s ini pemasukan atau pengeluaran?":                              "Is %s income or expense?",
	"%s + admin %s":                                                   "%s + fee %s",
	"Pilihanmu di polling tidak terbaca.":                             "Your choice in the poll could not be read.",
	"Balas 1 = pemasukan, 2 = pengeluaran, 3 = buang.":                "Reply 1 = income, 2 = expense, 3 = discard.",
	"Balas 1 = pemasukan, 2 = pengeluaran, 3 = batal.":                "Reply 1 = income, 2 = expense, 3 = cancel.",
	"Tercatat di %s":       "Recorded in %s",
	"Salah? Balas: batal":  "Wrong? Reply: undo",
	"Pengeluaran terbesar": "Largest expenses", "Produk terjual (dari struk)": "Products sold (from receipts)", "Selisih": "Difference",
	"%d dokumen belum dijawab, belum masuk hitungan. Ketik \"tunggu\".": "Slips without an answer, not counted yet: %d. Type \"pending\".",
	"Hari ini": "Today", "Kemarin": "Yesterday", "Minggu ini": "This week", "Minggu lalu": "Last week", "Bulan ini": "This month", "Bulan lalu": "Last month", "Tahun ini": "This year",
	"Buku untuk kontak ini sudah tidak ada. Hubungi admin.":                                 "This contact's book no longer exists. Ask an admin.",
	"Maaf, ada gangguan. Coba kirim lagi sebentar lagi.":                                    "Sorry, something went wrong. Please send it again in a moment.",
	"Saya baru bisa membaca teks dan gambar JPG/PNG/WebP. Untuk PDF, kirim screenshot-nya.": "I can read text and JPG/PNG/WebP images only. For a PDF, send a screenshot.",
	"Gambarnya gagal diunduh. Coba kirim lagi.":                                             "The image could not be downloaded. Please send it again.",
	"⏳ Sedang dibaca…": "⏳ Reading…",
	"Gambar ini sudah pernah dicatat (%s), jadi tidak saya catat dua kali.":             "This image is already recorded (%s), so I won't record it twice.",
	"Gambar ini sudah dikirim lewat jalur lain dan menunggu jawaban di panel web (%s).": "This image was sent another way and waits for an answer in the web panel (%s).",
	"Gambar ini sudah masuk dan sedang dibaca (%s).":                                    "This image has arrived and is being read (%s).",
	"Pertanyaan ini sudah tidak berlaku.":                                               "This question is no longer open.",
	"Tombol ini sudah tidak berlaku.":                                                   "This button no longer works.",
	"Pesannya terlalu panjang. Kirim lebih singkat, ya.":                                "The message is too long. Please send a shorter one.",
	"Saya belum paham maksudnya.":                                                       "I don't understand that yet.",
	"Ada beberapa jumlah dan saya belum yakin maksudnya. Kirim satu per satu, misalnya:\nmasuk 50rb jual kopi\nkeluar 20rb beli gula": "There are several amounts and I'm not sure what they mean. Send them one at a time, like:\nin 50k sold coffee\nout 20k bought sugar",
	"Tidak ada yang menunggu dengan kode %s.": "Nothing with code %s is waiting.",
	"Tidak ada yang sedang menunggu jawaban.": "Nothing is waiting for an answer.",
	"Tidak ada yang menunggu jawaban.":        "Nothing is waiting for an answer.",
	"Oke, tidak dicatat.":                     "OK, not recorded.",
	"🗑 Dokumen %s dibuang, tidak dicatat.":    "🗑 Slip %s discarded, not recorded.",
	"jumlah belum terbaca":                    "amount not read",
	"⏳ Menunggu jawaban:":                     "⏳ Waiting for an answer:",
	"Jawab dengan kodenya, misalnya: \"masuk %s\", \"keluar %s\" atau \"buang %s\"": "Answer with the code, like: \"in %s\", \"out %s\" or \"discard %s\"",
	"Tidak ada catatan dari chat ini dalam 24 jam terakhir.":                        "This chat recorded nothing in the last 24 hours.",
	"Catatan itu sudah tidak ada.":                                                  "That entry is already gone.",
	"↩️ Dibatalkan: %s":                                                             "↩️ Undone: %s",
	"Dokumennya (%s) menunggu jawaban lagi.":                                        "Its slip (%s) waits for an answer again.",
	"📒 Buku kamu:":                                                                  "📒 Your books:",
	"Ganti dengan membalas, misalnya: buku 2":                                       "Switch by replying, like: book 2",
	"Buku \"%s\" tidak ada.":                                                        "There is no book \"%s\".",
	"📒 Sekarang mencatat di: %s":                                                    "📒 Now recording in: %s",
	"Saya belum yakin dengan jumlahnya. Kirim satu per satu dengan angka, misalnya: beli kopi 25rb": "I'm not sure about the amounts. Send them one at a time in digits, like: bought coffee 25k",
	"👍 Sekarang saya pakai bahasa Indonesia.":                                                       "👍 I'll use English from now on.",

	// Goals.
	"target":   "goal",
	"tabungan": "savings entry",
	"nama target wajib diisi, maksimal 60 karakter":                 "enter a name for the goal, at most 60 characters",
	"tenggat target harus setelah tanggal mulai, maksimal 50 tahun": "the deadline must be after the goal's start, at most 50 years",
	"maksimal %d target per buku":                                   "at most %d goals per book",
	"target dengan nama itu sudah ada":                              "there is already a goal with that name",
	"jumlah tidak valid":                                            "the amount is not valid",
	"tabungan %s baru %s":                                           "%s has only %s saved",
	"sebagian uang ini sudah diambil lagi, jadi tidak bisa dihapus": "part of this money was taken out again, so it cannot be deleted",
	"🔔 Oke, saya kabari kalau ada target yang tertinggal.":          "🔔 OK, I'll tell you when a goal falls behind.",
	"🔕 Oke, saya tidak akan mengingatkan soal target lagi. Balas \"mulai alert\" untuk menyalakannya.":     "🔕 OK, no more reminders about goals. Reply \"start alerts\" to turn them on again.",
	"Target dihapus lewat panel web, di halaman Target.":                                                   "Delete goals in the web panel, on the Goals page.",
	"Berapa targetnya? Kirim dengan jumlah, dan tenggat kalau ada. Misalnya: target ke Jepang 25jt des %d": "How much is the goal? Send it with an amount, and a deadline if there is one. For example: goal go to Japan 25jt dec %d",
	"Target di sini untuk menabung. Target penjualan dan batas pengeluaran belum ada.":                     "Goals here are for saving. Sales targets and spending limits do not exist yet.",
	"Tulis satu jumlah saja untuk target, misalnya: target ke Jepang 25jt des %d":                          "Write only one amount for a goal, like: goal go to Japan 25jt dec %d",
	"Target untuk apa? Tulis namanya juga, misalnya: target ke Jepang 25jt des %d":                         "A goal for what? Add a name, like: goal go to Japan 25jt dec %d",
	"Target baru di %s": "New goal in %s",
	"Setiap menyisihkan uang, kirim: nabung 500rb %s":                                          "Whenever you set money aside, send: saved 500k %s",
	"Belum ada tenggat, jadi saya belum bisa bilang kalau tertinggal. Tambahkan di panel web.": "It has no deadline, so I can't tell when you fall behind. Add one in the web panel.",
	"Tulis satu jumlah saja, misalnya: nabung 500rb jepang":                                    "Write only one amount, like: saved 500k japan",
	"Belum ada target di %s. Buat dulu, misalnya: target ke Jepang 25jt des %d":                "There is no goal in %s yet. Make one, like: goal go to Japan 25jt dec %d",
	"Untuk target yang mana? Sebut namanya, misalnya: nabung 500rb %s":                         "For which goal? Say its name, like: saved 500k %s",
	"Target %s tercapai!": "Goal %s reached!",
	"Target ini sudah ada tabungannya. Hapus lewat panel web, di halaman Target.": "This goal already has savings. Delete it in the web panel, on the Goals page.",
	"target %s":          "goal %s",
	"Diambil %s dari %s": "Took %s from %s",
	"Nabung %s untuk %s": "Saved %s for %s",
	"%s dari %s":         "%s of %s",
	"Sudah tercapai":     "Reached",
	"Tenggatnya %s sudah lewat, masih kurang %s": "The deadline %s has passed, still missing %s",
	"Tenggat: %s (%d hari lagi)":                 "Deadline: %s (%d days left)",
	"Tertinggal %s dari rencana":                 "%s behind plan",
	"Supaya sampai: %s per bulan":                "To get there: %s a month",
	"Masih kurang: %s":                           "Still missing: %s",
	"Target di %s":                               "Goals in %s",
	"… dan %d target lagi di panel web":          "… and %d more goals in the web panel",
	"Pengingat target di %s":                     "Goal reminder for %s",
	"Belum ada tabungan baru sejak %s":           "Nothing saved since %s",
	"Sudah menyisihkan uang? Kirim: nabung 500rb %s\nTidak mau diingatkan? Kirim: stop alert": "Set money aside already? Send: saved 500k %s\nNo more reminders? Send: stop alerts",

	// What a slip becomes, and the export.
	"Transfer dari %s": "Transfer from %s", "Transfer ke %s": "Transfer to %s",
	"Jenis": "Kind", "Kategori": "Category", "Keterangan": "Description", "Sumber": "Source", "transaksi_": "transactions_",
}

// HelpText is what the bot can do.
const HelpText = helpID

const helpID = `Yang bisa saya bantu:

📝 Catat: "beli kopi 25rb", "gaji 5jt", "jual 3 kaos @75rb"
🧾 Foto slip/struk: kirim saja gambarnya, lalu jawab pemasukan atau pengeluaran
📊 Laporan: "laporan hari ini", "laporan minggu ini", "laporan bulan lalu"
🎯 Target: "target ke Jepang 25jt des 2027", lalu "nabung 500rb jepang". Lihat dengan "target"
⏳ "tunggu": dokumen yang belum dijawab
↩️ "batal": hapus catatan terakhir
📒 "buku": lihat atau ganti buku
🌐 "english": switch to English`

const helpEN = `What I can do:

📝 Record: "bought coffee 25k", "received salary 5jt", "sold 3 shirts @75k"
🧾 Photo of a slip or receipt: just send it, then answer income or expense
📊 Report: "report today", "report this week", "report last month"
🎯 Goals: "goal go to Japan 25jt dec 2027", then "saved 500k japan". See them with "goals"
⏳ "pending": slips without an answer
↩️ "undo": remove the last entry
📒 "books": see or switch books
🌐 "indonesia": ganti ke bahasa Indonesia`
