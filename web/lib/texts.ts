// Texts are written in Indonesian in the pages; this is the English.
// scripts/check-texts.mjs fails the build if one is missing. {0} is a value.
export const english: Record<string, string> = {
  // Navigation and common
  "Ringkasan": "Overview", "Transaksi": "Transactions", "Slip": "Slips", "Akun": "Account", "Pengguna": "Users", "Buku": "Books", "Bot & whitelist": "Bot & whitelist", "Admin": "Admin",
  "Menu": "Menu", "Menu utama": "Main menu", "Catat": "Record", "Simpan": "Save", "Tutup": "Close", "Hapus": "Delete", "Ubah": "Edit", "Tambah": "Add", "Buang": "Discard", "Keluar akun": "Log out",
  "Sebentar…": "One moment…", "Tindakan": "Actions", "Membuka buku…": "Opening your book…", "Buku toko": "Shop book", "Buku pribadi": "Personal book", "ganti": "switch", "Ganti buku": "Switch book",
  "{0} menunggu": "{0} waiting", "Akun ini belum punya buku. Minta admin menambahkannya.": "This account has no book yet. Ask an admin to add one.",
  "Tidak ada koneksi. Periksa internet lalu coba lagi.": "No connection. Check your internet and try again.",
  "Ada gangguan di server. Coba lagi sebentar lagi.": "The server has a problem. Try again in a moment.",
  "Terlalu banyak permintaan. Tunggu sebentar.": "Too many requests. Wait a moment.",
  "Server SlipLedger tidak bisa dihubungi. Coba lagi sebentar lagi.": "The SlipLedger server cannot be reached. Try again in a moment.",
  "Masuk": "In", "Keluar": "Out", "Pemasukan": "Income", "Pengeluaran": "Expense", "Jenis": "Kind", "Nama": "Name", "Status": "Status", "Label": "Label", "Jumlah": "Quantity",

  // Login
  "Setiap rupiah ada catatannya.": "Every rupiah accounted for.", "Masuk ke SlipLedger": "Log in to SlipLedger", "Email atau nomor HP": "Email or phone number", "Kata sandi": "Password",
  "Memeriksa…": "Checking…", "Masuk akun": "Log in", "Belum punya akun? Minta admin untuk membuatkannya.": "No account yet? Ask an admin to make one.", "Bahasa": "Language",

  // Periods
  "Periode": "Period", "Hari ini": "Today", "Kemarin": "Yesterday", "Minggu ini": "This week", "Bulan ini": "This month", "Bulan lalu": "Last month", "Tahun ini": "This year", "Pilih tanggal": "Pick dates",
  "Dari tanggal": "From date", "Sampai tanggal": "To date", "sampai": "to",

  // Overview
  "Ringkasan {0}": "Overview of {0}", "Sisa": "Left over", "Lebih banyak keluar": "More out than in", "{0} slip belum dijawab, jadi belum masuk hitungan.": "Slips without an answer: {0}. They are not counted yet.",
  "Jawab sekarang": "Answer now", "Belum ada catatan di periode ini": "Nothing recorded in this period", "Tekan Catat, unggah slip, atau kirim “beli kopi 25rb” ke bot.": "Press Record, upload a slip, or send “bought coffee 25k” to the bot.",
  "Keluar untuk apa": "Where it went", "Masuk dari mana": "Where it came from", "Belum ada pemasukan.": "No income yet.", "Belum ada pengeluaran.": "No expenses yet.",
  "Barang terjual": "Items sold", "Barang dibeli": "Items bought", "Barang": "Items", "Nilai": "Value",
  "Uang masuk dan keluar per bulan": "Money in and out per month", "Uang masuk dan keluar per hari": "Money in and out per day",
  "Grafik batang. Angka lengkap ada di halaman Transaksi.": "Bar chart. The Transactions page has the exact figures.", "{0} masuk": "{0} in", "{0} keluar": "{0} out",

  // Entries
  "Unduh CSV": "Download CSV", "Cari keterangan": "Search descriptions", "Semua": "All", "Tidak ada catatan yang cocok": "Nothing matches", "Ganti periode atau kata pencarian, atau tekan Catat untuk menambah.": "Change the period or the search, or press Record to add one.",
  "{0}, lewat {1}": "{0}, via {1}", "Tampilkan lagi": "Show more", "Ubah catatan": "Edit entry", "Catat di {0}": "Record in {0}", "Hapus catatan ini?": "Delete this entry?", "{0} akan dihapus dari {1}.": "{0} will be deleted from {1}.",
  "Slipnya tetap ada dan kembali menunggu jawaban.": "Its slip stays and waits for an answer again.", "Jumlah (Rp)": "Amount (Rp)", "Keterangan": "Description", "Kategori": "Category", "Diisi otomatis kalau kosong": "Filled in for you if empty", "Tanggal": "Date",

  // Slips
  "Unggah foto slip transfer, struk atau faktur. Setelah dibaca, pilih pemasukan atau pengeluaran.": "Upload a photo of a transfer slip, receipt or invoice. Once it is read, choose income or expense.",
  "Mengunggah…": "Uploading…", "Pilih atau foto slip": "Choose or take a photo", "JPG, PNG atau WebP, maksimal 10 MB": "JPG, PNG or WebP, up to 10 MB", "{0}: gambar ini sudah pernah diunggah ({1}).": "{0}: this image was uploaded before ({1}).",
  "Tampilkan yang sudah selesai": "Show finished ones too", "Antre dibaca": "Queued", "Sedang dibaca": "Being read", "Menunggu jawaban": "Waiting for an answer", "Sudah dicatat": "Recorded", "Dibuang": "Discarded", "Gagal dibaca": "Could not be read",
  "Tidak ada slip yang menunggu": "No slips are waiting", "Unggah foto di sini, atau kirim langsung ke bot WhatsApp, Telegram atau Discord.": "Upload a photo here, or send it to the WhatsApp, Telegram or Discord bot.",
  "Slip {0}": "{0} slip", "Dokumen {0}": "Slip {0}", "Foto {0}": "Photo of {0}", "{0}, kode {1}": "{0}, code {1}", "Sedang dibaca. Biasanya hanya beberapa detik.": "Being read. This usually takes a few seconds.", "{0}. Isi sendiri di bawah, atau baca ulang.": "{0}. Fill it in below, or read it again.",
  "Nomor referensi ini sudah pernah dikirim. Buang kalau dobel.": "This reference was sent before. Discard it if it is a duplicate.", "Tanggal di slip terlalu jauh, jadi diisi hari ini. Ubah kalau perlu.": "The date on the slip is too far away, so today is filled in. Change it if needed.",
  "Jumlah tidak terbaca": "The amount could not be read", "Jumlah + admin tidak sama dengan total": "Amount plus fee is not the total", "Tanggal di nomor referensi beda dengan tanggal slip": "The date in the reference is not the slip's date", "Ada bagian yang mungkin tidak terbaca": "Some part may not have been read",
  "Dari": "From", "Ke": "To", "Nominal": "Amount", "Biaya admin": "Fee", "Total": "Total", "Referensi": "Reference", "Tanggal di slip": "Date on slip", "Pesan": "Message", "Dikirim lewat": "Sent via",
  "Uang masuk atau keluar?": "Money in or out?", "Harga total": "Line price", "Nama barang": "Item name", "Hapus {0}": "Delete {0}", "Tambah barang": "Add item", "Baca ulang": "Read again",

  // Goals
  "Target": "Goals",
  "Lihat semua target": "See all goals",
  "Buat target": "New goal",
  "Menabung untuk sesuatu, misalnya liburan ke Jepang? Buat target dan lihat sudah berapa persen.": "Saving for something, like a trip to Japan? Make a goal and see how far you are.",
  "Semua target sudah tercapai.": "All goals are reached.",
  "Sudah tercapai": "Reached",
  "Tenggat {0} sudah lewat, masih kurang {1}": "The deadline {0} has passed, still missing {1}",
  "Tanpa tenggat": "No deadline",
  "{0} per bulan sampai {1}": "{0} a month until {1}",
  "Kurang {0} sampai {1}": "{0} to go by {1}",
  "Tertinggal {0} dari rencana": "{0} behind plan",
  "Rencana hari ini: {0}": "Plan for today: {0}",
  "dari {0}": "of {0}",
  "Hapus target ini?": "Delete this goal?",
  "Target {0} dan riwayat tabungannya ({1}) akan dihapus. Transaksi di buku tidak berubah.": "The goal {0} and its savings history ({1}) will be deleted. The book's transactions stay as they are.",
  "Ubah target": "Edit goal",
  "Target baru": "New goal",
  "Untuk apa?": "What for?",
  "Liburan ke Jepang": "Trip to Japan",
  "Butuh berapa (Rp)": "How much it takes (Rp)",
  "Sudah terkumpul (Rp)": "Saved already (Rp)",
  "Tenggat": "Deadline",
  "Dengan tenggat, bot mengabari kalau tabungan tertinggal dari rencana.": "With a deadline, the bot tells you when you fall behind plan.",
  "Tabung": "Save money",
  "Ambil uang": "Take money out",
  "Tabung atau ambil": "Save or take out",
  "Terkumpul {0}. Ini tidak dihitung sebagai pengeluaran.": "Saved so far: {0}. This does not count as an expense.",
  "Riwayat": "History",
  "Sisihkan uang sedikit demi sedikit. Tanda di tepi menunjukkan rencana hari ini.": "Set money aside bit by bit. The mark on the edge shows the plan for today.",
  "Belum ada target": "No goals yet",
  "Tekan Buat target, atau kirim “target ke Jepang 25jt des 2027” ke bot.": "Press New goal, or send “goal go to Japan 25jt dec 2027” to the bot.",
  "Ubah {0}": "Edit {0}",
  "Pengingat target": "Goal reminders",
  "Bot boleh mengabari saya kalau target tertinggal": "The bot may write to me when a goal falls behind",
  "Paling sering seminggu sekali, siang hari, di chat yang terakhir Anda pakai.": "At most once a week, in the daytime, in the chat you used last.",

  // Account
  "Ganti kata sandi": "Change password", "Kata sandi sekarang": "Current password", "Kata sandi baru": "New password", "Minimal 10 karakter. Semua perangkat harus masuk lagi.": "At least 10 characters. Every device has to log in again.",
  "Bahasa panel dan bot": "Language of the panel and the bot",

  // Admin: users
  "Hanya admin yang bisa membuat akun.": "Only admins can create accounts.", "Tambah pengguna": "Add user", "Email atau HP": "Email or phone", "Peran": "Role", "Aktif": "Active", "Nonaktif": "Switched off", "Atur kata sandi": "Set password",
  "Kata sandi baru untuk {0}": "New password for {0}", "Simpan kata sandi": "Save password", "Minimal 10 karakter. Semua sesinya langsung berakhir.": "At least 10 characters. All their sessions end at once.", "Ubah pengguna": "Edit user", "Email": "Email", "Nomor HP": "Phone number",
  "Isi salah satu untuk masuk ke panel.": "Fill in at least one; it is used to log in.", "Minimal 10 karakter.": "At least 10 characters.", "Buku pertama": "First book", "Pribadi": "Personal", "Toko / UMKM": "Shop", "Nama buku": "Book name", "Toko Maju": "Toko Maju",
  "Aktif (bisa masuk dan memakai bot)": "Active (can log in and use the bot)",

  // Admin: books
  "Satu buku untuk satu orang atau satu toko. Admin mengatur anggotanya, tapi hanya anggota yang bisa melihat isinya.": "One book for one person or one shop. Admins manage the members, but only members can see what is inside.",
  "Tambah buku": "Add book", "Slip per hari": "Slips a day", "Anggota": "Members", "Keluarkan {0} dari {1}": "Remove {0} from {1}", "Keluarkan": "Remove", "Tambah anggota {0}": "Add a member to {0}", "Tambah anggota…": "Add member…", "Ubah buku": "Edit book", "Zona waktu": "Time zone",
  "Warna buku": "Book color", "Biru, seperti Rp50.000": "Blue, like Rp50.000", "Ungu, seperti Rp10.000": "Purple, like Rp10.000", "Cokelat, seperti Rp5.000": "Brown, like Rp5.000", "Zaitun, seperti Rp1.000": "Olive, like Rp1.000",
  "Panel dan bot memakai warna ini, supaya buku tidak tertukar.": "The panel and the bot use this color, so books are not mixed up.", "Batas slip per hari": "Slip limit per day", "Anggota pertama": "First member", "Pilih pengguna": "Choose a user", "Pilih salah satu dulu.": "Choose one first.",

  // Admin: bot
  "Pembaca slip (OCR)": "Slip reader (OCR)", "Obrolan bebas (AI)": "Free chat (AI)", "Bot hanya membalas kontak di daftar ini. Pesan dari yang lain didiamkan.": "The bot answers only the contacts on this list. Everyone else gets silence.",
  "Tambah kontak": "Add contact", "Kontak yang dibalas": "Contacts who get answers", "Kontak": "Contact", "Buku aktif": "Active book", "Terakhir": "Last seen", "diblokir": "blocked", "Belum pernah": "Never",
  "Belum ada kontak. Tambah nomor WhatsApp, atau username Telegram dan Discord.": "No contacts yet. Add a WhatsApp number, or a Telegram or Discord user name.", "Mengirim pesan, tapi belum di daftar": "Wrote to the bot, but not on the list", "Pengirim": "Sender", "Izinkan": "Allow", "Abaikan": "Ignore",
  "Koneksi": "Connections", "Belum diatur di server": "Not set up on the server", "Tersambung": "Connected", "Tidak tersambung": "Not connected", "Pesan masuk atau jawaban polling belum diarahkan ke SlipLedger.": "Incoming messages or poll answers do not go to SlipLedger yet.", "Arahkan pesan ke sini": "Send messages here",
  "Hapus kontak ini?": "Delete this contact?", "Bot berhenti membalas {0}. Catatannya tidak ikut terhapus.": "The bot stops answering {0}. What they recorded stays.", "Arahkan pesan WhatsApp ke SlipLedger?": "Send WhatsApp messages to SlipLedger?", "Arahkan": "Send them here",
  "Webhook {0} akan ditambahkan ke sesi WAHA. Webhook lain di sesi itu tetap ada.": "The webhook {0} will be added to the WAHA session. Its other webhooks stay.", "WAHA memulai ulang sesinya, jadi WhatsApp terputus beberapa detik.": "WAHA restarts the session, so WhatsApp disconnects for a few seconds.",
  "Ubah kontak": "Edit contact", "Aplikasi": "App", "Nomor WhatsApp": "WhatsApp number", "Username atau ID": "User name or ID", "Dicatat ke buku": "Records in book", "Pilih buku": "Choose a book", "Misalnya: kasir pagi": "For example: morning cashier", "Bot boleh membalas": "The bot may answer",
};

export const categories: Record<string, string> = {
  "Makan & Minum": "Food & drink", "Transportasi": "Transport", "Belanja": "Shopping", "Tagihan": "Bills", "Kesehatan": "Health", "Pendidikan": "Education", "Hiburan": "Entertainment", "Keluarga": "Family",
  "Bahan Baku": "Ingredients", "Stok Barang": "Stock", "Gaji Karyawan": "Staff wages", "Sewa": "Rent", "Transfer": "Transfer", "Lainnya": "Other", "Penjualan": "Sales", "Gaji": "Salary", "Bonus": "Bonus", "Hadiah": "Gift", "Investasi": "Investment",
};
