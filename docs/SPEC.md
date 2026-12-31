# SlipLedger specification

| | |
|---|---|
| Version | 1.2 (WhatsApp through WAHA), describes what is built |
| Date | 2026-12-30 |
| Progress | Version 1: 100% built, 90% tested, 40% live. See [section 17](#17-progress-tracker) |
| Repository | [AndreeJait/open-bot-transaction](https://github.com/AndreeJait/open-bot-transaction) |
| Stack | Go (go-corekit, go-hex-starter layout), Next.js 16, PostgreSQL 17, the `ocr-for-transaction` service |
| Runs on | Self-hosted homeserver, Docker Compose, Komodo |
| Money, time, language | Whole rupiah. Asia/Jakarta by default. Panel and bot in Indonesian and English, per person |

Contents: [1 Product](#1-product) · [2 Design concept: Warna Uang](#2-design-concept-warna-uang) · [3 People and access](#3-people-and-access) · [4 Books](#4-books) · [5 Transactions, reports and targets](#5-transactions-reports-and-targets) · [6 Slips](#6-slips) · [7 The bot](#7-the-bot) · [8 Screens](#8-screens) · [9 Architecture](#9-architecture) · [10 Data](#10-data) · [11 HTTP API](#11-http-api) · [12 Security and privacy](#12-security-and-privacy) · [13 Settings](#13-settings) · [14 Running it](#14-running-it) · [15 Not built yet](#15-not-built-yet) · [16 Decisions](#16-decisions) · [17 Progress tracker](#17-progress-tracker)

---

## 1. Product

SlipLedger keeps the books of people and small shops (UMKM) who already live in chat. They send a transfer slip, a receipt or one line of text. SlipLedger reads it, asks one question, and records it.

**The one question** is *income or expense?* A slip shows an amount, but not which side of it the sender is on. SlipLedger never guesses this for a document.

### 1.1 Who it is for

| Person | Need | Main path |
|---|---|---|
| Shop owner | Know what the shop earned and spent, without typing receipts | Photo to the WhatsApp bot, report in the panel |
| Cashier | Record a sale in seconds | Photo or `jual 3 kaos @75rb` |
| Individual | See where the money goes, and save for something | `beli kopi 25rb`, `laporan minggu ini`, `nabung 500rb jepang` |
| Admin | Decide who may use it | The admin pages |

### 1.2 Principles

1. **Never record money on a guess.** If the kind or amount is unclear, ask. Every answer repeats what was recorded and offers undo.
2. **Chat first, panel for the overview.** Anything done daily works in chat.
3. **One book at a time, always visible.** Color shows which one.
4. **Silence for strangers.** The bot gives no sign of life to anyone not on the whitelist.
5. **A slip is a claim, not proof.** SlipLedger never says that a payment arrived.

### 1.3 Not a goal

Payment verification, bank reconciliation, tax reports, double-entry accounting, currencies other than rupiah.

---

## 2. Design concept: Warna Uang

### 2.1 The idea

Indonesians know a banknote by its color before they read the number: blue is fifty thousand, purple is ten thousand. **Warna Uang** ("the colors of money") uses that habit. **Each book has the color of a banknote.**

This solves a real problem. Someone with a shop and a personal wallet can record in the wrong book. When the whole panel turns from blue to purple, and the bot answers with 🟦 or 🟪, the mistake is visible before it happens.

### 2.2 What makes it recognizable

| Element | What it is | Why |
|---|---|---|
| **The sheet** | The summary of a period, printed in the deep ink of the book's color: book and period, what is left in large numerals, and income and expense below it | It is the first thing people see and answers the main question |
| **The engraving** | Fine interlaced lines (guilloche) around the sheet. The period's income, expense and entry count set the shape | The same period always has the same pattern; another month or book looks different. It is drawn by math, with no artwork from real notes |
| **The book tile** | A small solid note with the book's name and its own pattern, at the top of every screen | Shows the active book and switches it |
| **The torn slip** | An uploaded image sits on white paper with a torn lower edge | Separates what was printed from what will be recorded |
| **The unprinted note** | A target is a blank note that is printed from the left as money comes in, with marks on its edge for where the plan is today | Shows how far it is and how far it should be, at one glance |

The boldness stays in these five. Everything else is quiet: white panels on a ground tinted in the book's color, without shadows. Only the phone's floating bar has one.

### 2.3 Color

**Book colors.** Admins choose one per book. A new shop starts blue, a new personal book purple. Admin pages are gray, because no book is involved; the book tile and the Catat button keep the book's color there.

| Token | biru (Rp50.000) | ungu (Rp10.000) | cokelat (Rp5.000) | zaitun (Rp1.000) | abu (admin) | Used for |
|---|---|---|---|---|---|---|
| `--tinta` | `#0c2b52` | `#321a57` | `#47260f` | `#313a0b` | `#1f2a31` | Text, strong lines |
| `--utama` | `#1c5aa6` | `#6b3fa8` | `#95531f` | `#64731a` | `#4a5d69` | Buttons, links, focus, engraving |
| `--utama-gelap` | `#13427d` | `#4f2b82` | `#713c12` | `#4a560f` | `#35444e` | Hover, start of the book tile |
| `--lembar` | `#cfe2f5` | `#e2d5f3` | `#efd6bd` | `#e0e7b9` | `#d6dfe4` | Left side of a target's print, hover |
| `--lembar-2` | `#c9ece6` | `#f6d3e4` | `#f6dfa9` | `#f4e6a4` | `#dfe0ea` | Right side of a target's print |
| `--kertas` | `#f3f8fd` | `#f9f6fd` | `#fcf7f2` | `#f9fbef` | `#f6f8f9` | Rows inside a panel |
| `--garis` | `#c3d6ea` | `#d8cae9` | `#e4cdb8` | `#d1d9ab` | `#cad4da` | Thin lines |
| `--redup` | `#48617f` | `#655380` | `#785a44` | `#5f6741` | `#56656f` | Secondary text |
| In chat | 🟦 | 🟪 | 🟫 | 🟨 | | |

**Colors with a fixed meaning.** They are the same in every book, and no book may use them. That is why there is no green or red book.

| Meaning | Fill | Text | Always with |
|---|---|---|---|
| Income | `#12977f` | `#0a6b59` | Down arrow or `+`, and above zero in charts |
| Expense | `#b3202f` | `#b3202f` | Up arrow or `−`, and below zero in charts |
| Needs an answer | `#ffe27a` | `#4a3a00` | Words |

Two more are made from these: `--alas`, the ground of the page (42% `--lembar` in `--kertas`), and `--tinta-uang`, the deep ink from `--tinta` to `--utama`. The ink appears only on the sheet, the book tile and the login page. The two-tone shift from `--lembar` to `--lembar-2` is for targets and the color picker.

### 2.4 Type

One family, **Mona Sans** (variable, open license, served from the app itself), in two widths.

| Role | Width | Weight | Size |
|---|---|---|---|
| The period's result | 106% | 560 | 40 to 84 px, smaller for long amounts |
| Headings | 106% | 620 | 17, 19 and 24 to 32 px |
| Figures (`.angka`) | 106% | 420 to 620 | As the text around them |
| Text and controls | 100% | 420 to 620 | 16 px; secondary 14 px |
| Phone tab labels, and entries on very small phones | 84% to 92% | 560 | 13 px, 16 px |

Digits all have the same width, so amounts line up. Only tab labels (13 px) and chart axes (12 px) are smaller than 14 px.

### 2.5 Shape, space and motion

- The sheet has 28 px corners, panels 22 px, rows and targets 14 to 18 px, fields 12 px. Buttons, filters and category labels are fully round. Things inside others have smaller corners.
- Touch targets are at least 44 px, except buttons inside table rows (38 px) and period buttons (42 px).
- The page fills the window up to 100 rem.
- **Desktop** (above 1180 px): full side rail. The overview has two columns above 1240 px.
- **Tablet** (801 to 1180 px): the rail shows icons only, with names for screen readers and on hover.
- **Phone** (800 px and less): a floating bar at the bottom, one column, dialogs from the bottom edge, and tables as lists. Works from 320 px, without sideways scrolling except in the period buttons.
- The slip page shows image and answers side by side above 1360 px, and list and slip above 960 px.
- Nothing moves by itself. Only hover colors fade, and not for people who asked for reduced motion.

### 2.6 Words

- Plain language, sentence case, active verbs. A button says what happens: **Catat** / **Record**, **Simpan** / **Save**, **Buang** / **Discard**.
- The same word everywhere: *buku* (book), *slip* (any uploaded document), *catat* (record), *masuk* and *keluar* (in and out).
- Indonesian is written first. English says the same thing naturally, not word for word.
- Errors say what is wrong and what to do. Empty pages say how to begin.
- No "workspace", "document" or "webhook" in the panel, except where an admin connects WhatsApp.

### 2.7 Accessibility

- Text reaches a contrast of at least 4.5:1 on every book color; chart bars at least 3:1. Measured, not judged by eye.
- Income and expense stay distinguishable with color blindness (checked with a simulator), and never rely on color alone.
- Everything works by keyboard with a visible focus ring. Chart bars can be focused and read their values.
- The engraving is hidden from screen readers.

### 2.8 When extending the design

1. Take colors from tokens. Never write a hex value in a page.
2. A new book color needs all eight tokens, a contrast check, a chat square, and distance from income and expense.
3. The sheet appears once per page. Only targets are notes too. Other blocks are plain white panels.
4. Yellow is only for things that wait for an answer or need care.

---

## 3. People and access

- There is **no registration**. Admins create accounts, with a first book. The first admin comes from `ADMIN_LOGIN` and `ADMIN_PASSWORD`, only while there is no active admin.
- People log in with an email or a phone number, and a password of at least 10 characters. `0812…`, `62812…` and `+62 812…` are the same number.
- A session lasts 30 days. Changing or resetting a password ends all of that person's sessions; so does switching the account off.
- At least one active admin must remain.

### 3.1 Language

Indonesian (`id`, default) and English (`en`).

| Topic | Rule |
|---|---|
| Whose choice | Each person's, stored with the account. Panel and bot always use the same one |
| Changing it | In the panel under **Akun** / **Account**, on the login page, by an admin, or by sending `english` or `indonesia` to the bot |
| Before login | The last choice in this browser, else the browser's language, else Indonesian |
| What is translated | All panel texts, bot messages, error messages, dates, suggested categories and the CSV export |
| What is not | What people typed, names on slips, and book names |
| Amounts | Always `Rp1.250.000`, as printed on slips. The bot reads `25rb` and `25k`, `5jt` and `5 juta` in both languages |
| Understanding | The bot understands both languages at any time. The setting only decides the answer |
| Categories | Stored once, in Indonesian. *Food & drink* and *Makan & Minum* are the same category, so members of one book can use different languages |

**For developers.** The Indonesian text is the key. English is in `api/internal/core/domain/lang.go` and `web/lib/texts.ts`. A Go test and `web/scripts/check-texts.mjs` (part of the web build) fail if a text has no English. A third language needs a new column in both, and a value in the `users.language` check.

### 3.2 Rights

| Can | Member | Admin |
|---|---|---|
| Read and write a book they belong to | Yes | Yes, if a member |
| Read a book they don't belong to | No | **No** |
| Manage accounts, books, members, whitelist, connections | No | Yes |

For anyone who is not a member, a book does not exist: the answer is "not found", not "forbidden". An admin can add themselves to a book, but it then shows in the member list.

---

## 4. Books

A book is one ledger.

| Property | Rule |
|---|---|
| Name | 1 to 100 characters |
| Kind | `personal` or `merchant`. It changes how the bot reads text (7.3) and what the chat report lists |
| Color | `biru`, `ungu`, `cokelat`, `zaitun` |
| Time zone | WIB, WITA or WIT. Decides what "today" is |
| Slips per day | Default 50. Counted over all channels, from midnight in the book's time zone |
| Members | One or more people. All members have the same rights |

**The daily limit** counts every new document except failed ones. The same image again does not count. The check locks the book, so simultaneous uploads cannot pass the limit together.

---

## 5. Transactions, reports and targets

### 5.1 A transaction

| Field | Rule |
|---|---|
| Kind | Income or expense |
| Amount | Rp1 to Rp1.000.000.000.000, whole rupiah |
| Category | Up to 40 characters. Suggested list, own words allowed. If empty, guessed from the description, else *Lainnya* |
| Description | Up to 200 characters |
| Date | A day in the book's time zone |
| Source | Web, WhatsApp, Telegram or Discord |
| Document | The slip it came from, if any. At most one transaction per slip |

Suggested categories. Expense: Makan & Minum, Transportasi, Belanja, Tagihan, Kesehatan, Pendidikan, Hiburan, Keluarga, Bahan Baku, Stok Barang, Gaji Karyawan, Sewa, Transfer, Lainnya. Income: Penjualan, Gaji, Bonus, Hadiah, Investasi, Transfer, Lainnya.

Deleting a transaction that came from a slip puts the slip back to *waiting*, so a wrong answer can be given again.

### 5.2 Reports

For any period of up to about two years:

- Income, expense, their difference, and the number of entries
- A chart per day, or per month for more than 62 days
- Totals per category
- Up to 20 products read from receipts, sold and bought, with quantity and value
- How many slips still wait. **They are never in the totals**

Totals are calculated from the transactions each time, so they cannot drift. The CSV export has the same filters as the list. Text that a spreadsheet could run as a formula is made harmless.

### 5.3 Targets

A target is something a book saves for: *Jepang, Rp25.000.000, by 31 December 2027*.

| Field | Rule |
|---|---|
| Name | 1 to 60 characters, once per book |
| Amount | As for transactions |
| Deadline | Optional, up to 50 years ahead |
| Saved already | Optional, when making it in the panel |

- **Saving is not an expense.** Money set aside is noted for the target only. Income, expense and *Sisa* don't change, because the money is still the owner's. Buying the ticket is the expense.
- Money can be taken out again, but never more than was saved.
- The percentage is rounded down, so 100% means reached.
- At most 50 targets per book. All members of the book see and use them.

**The plan.** From start to deadline the target grows evenly, in steps of 30 days. It uses steps of 7 days for targets under 60 days, and daily steps under 14 days. Steps mean that someone who saves on payday is not late the week before it. *Behind* is what is missing from the plan so far. The amount per month is what is still missing, spread over the time left.

**Alerts.** The bot writes first in these cases:

| Case | How often |
|---|---|
| Behind the plan | Once a week, until it is caught up |
| The deadline passed and the target is not reached | Once |
| No deadline, and nothing saved for 30 days | Once a month |

- Between 09:00 and 20:00 in the book's time zone, checked every 15 minutes. All due targets of a book are in one message.
- To every active member of the book with an allowed contact that has written to the bot before, in the chat used last. If that fails, the next chat is tried. If nobody was reached, the next check tries again.
- Each person can switch them off: `stop alert` and `mulai alert` in chat, or in the panel under **Akun**.
- Changing the amount or deadline starts the alerts anew.

---

## 6. Slips

"Slip" means any uploaded image: a transfer slip, a receipt or an invoice.

### 6.1 Life of a slip

```mermaid
stateDiagram-v2
    [*] --> queued: upload
    queued --> processing: worker takes it
    processing --> waiting: read
    processing --> queued: OCR did not answer, retry later
    processing --> failed: not readable, or 8 tries
    waiting --> recorded: income or expense
    waiting --> discarded: buang
    failed --> recorded: typed in by hand
    failed --> discarded: buang
    failed --> queued: baca ulang
    waiting --> queued: baca ulang
    queued --> discarded: buang
    recorded --> waiting: transaction deleted
```

### 6.2 Upload

- JPG, PNG or WebP, up to 10 MB. The content decides the type, not the file name. PDF is refused with advice to send a screenshot.
- The same image (SHA-256) in the same book is not read again. The person is told what happened to the first one. Discarded and failed ones don't count, so they can be sent again.
- From WhatsApp, the photo is fetched from WAHA at once, since WAHA deletes it after 3 minutes by default. Stickers are ignored.
- Images are stored unchanged under `/data/<book>/<year-month>/`.

### 6.3 Reading

The `ocr-for-transaction` service (`POST /extract`) returns amount, fee, total, date, reference, sender, receiver, merchant, provider and **items** (name, quantity, price of the line). The full answer is kept as JSON.

| Situation | What happens |
|---|---|
| Service down, slow, or wrong key | Tried again after 10 s, 20 s, 40 s and so on, at most 10 minutes apart, 8 tries in total |
| Image refused | *Failed* at once. Can be typed in by hand |
| API restarted while reading | Taken up again after 2 minutes |
| Item without quantity and price | Dropped: usually a stray word |

### 6.4 Which amount is recorded

| | Amount used |
|---|---|
| **Income** | The transferred amount. If only a total is printed, total minus fee. The receiver never got the bank's fee |
| **Expense** | The total. If none is printed, amount plus fee. The payer paid the fee too |

Example: Rp50.000 with a fee of Rp2.500 is Rp50.000 income or Rp52.500 expense. Both figures are on the buttons in the panel.

### 6.5 Which date is recorded

The date on the slip, if it is not in the future and at most 366 days old. Otherwise today, with a warning.

### 6.6 Warnings

| Warning | When |
|---|---|
| Reference already sent | Another waiting or recorded slip in the book has the same reference (6 characters or more) |
| Amount not readable | No amount found; the person must give one |
| Amounts don't add up | Amount plus fee is not the total |
| Dates differ | The date inside a BCA reference is not the slip's date |
| Part may be missing | The OCR did not read the start of a value |
| Date far away | See 6.5 |

The OCR also flags every provider it was not verified on. That is not shown, since it would be on almost every receipt.

---

## 7. The bot

One assistant for WhatsApp (WAHA), Telegram and Discord. It answers private chats only.

### 7.1 Whitelist

1. A message arrives. The sender is looked up by the platform's permanent ID.
2. Telegram and Discord entries may be user names. At the first message, the entry is tied to that account's ID. Someone who takes over the name later does not get in.
3. Not found, blocked, or the account is switched off: **no answer**. Nothing is downloaded. Senders who are not on the list appear in the panel, with a button to allow them.
4. Found: the message is handled once. A repeated delivery is ignored, and messages of one contact are handled in order.

**Hidden numbers.** WhatsApp often shows a sender as an `@lid` ID instead of a phone number. SlipLedger asks WAHA for the number, so the whitelist works with numbers. If WAHA does not know it, the sender appears in the panel as `lid:…` and can be allowed like that.

A contact belongs to one user and records in one book. The person changes the book with `buku 2` or a button.

### 7.2 Commands

| Send | Result |
|---|---|
| `bantuan`, `halo` | Help and the active book |
| `beli kopi 25rb`, `gaji 5jt` | Records an entry |
| `jual 3 kaos @75rb`, `kopi 2x15rb` | Multiplies: Rp225.000, Rp30.000 |
| `beli kopi 25rb dan roti 10rb` | Two entries |
| `kemarin bensin 30rb` | Dated yesterday |
| `laporan`, `laporan minggu ini`, `berapa pengeluaran hari ini?` | Report. Without a period: this month |
| A photo | Reads it, then asks. With *masuk* or *keluar* in the caption it is recorded directly, unless there is a warning |
| `1` or `masuk`, `2` or `keluar`, `3` or `buang` | Answers the question |
| `masuk K7Q` | Answers for the slip with that code |
| `keluar 52rb` | Gives the amount that could not be read |
| `tunggu` | What still waits in this chat |
| `batal` | Drops an open text question, else takes back the last thing from this chat within 24 hours: an entry, money for a target, or a new target |
| `buku`, `buku 2`, `buku Pribadi` | Lists or switches books |
| `target ke Jepang 25jt des 2027` | Makes a target. Also understands `31-12-2027`, `dalam 6 bulan`, `tahun depan`, `sebelum maret`, or no deadline |
| `nabung 500rb jepang`, `ambil tabungan 200rb jepang` | Saves for a target, or takes out. The name can be left out if there is only one |
| `target`, `berapa persen target jepang?` | How far the targets are |
| `stop alert`, `mulai alert` | Alerts off or on |
| `english`, `indonesia` | Changes the language of bot and panel |

The English forms are `help`, `bought coffee 25k`, `sold 3 shirts @75k`, `in 50k …`, `out 20k …`, `report this week`, `in`, `out`, `discard`, `pending`, `undo`, `books`, `book 2`, `goal go to Japan 25jt dec 2027`, `saved 500k japan`, `goals` and `stop alerts`.

Telegram and Discord show buttons. WhatsApp shows a poll for the question (7.5) and otherwise what to type, because buttons are unreliable on linked devices.

### 7.3 Understanding text

Rules come first. They are free, instant and predictable.

- **Amounts:** `25rb`, `25k`, `1,5jt`, `2 juta`, `Rp 25.000`, `25000`, `25.000,-`. Not amounts: small bare numbers, years, dates, phone and account numbers.
- **Kind:** the first word that decides wins, so `bayar gaji karyawan 2jt` is an expense. `+` and `-` work too.
- **No such word:** in a personal book, `kopi 25rb` is an expense. In a shop it could be a sale or a purchase, so the bot asks.
- **Questions, plans and denials** (`mau`, `kalau`, `ga jadi`, `?`) are never recorded without a yes.
- **Several amounts that cannot be separated:** the bot asks for one at a time.
- **More than one thing waiting:** a bare `1` is ambiguous, so the bot lists the codes instead of choosing.

### 7.4 Language model (optional)

Used only when the rules are not sure, and for small talk. It can propose entries, a report, undo, or a reply.

- An entry is recorded only if its amount is written in the message and its kind is clear. Otherwise the bot asks.
- Report figures come from the database, never from the model.
- It receives the message, the person's language, up to 8 recent messages from the last 30 minutes, the book's name and kind, this month's totals per category, and the book's targets. Never images.
- If it is off or fails, the rules answer.

### 7.5 What the bot says

```
🧾 Slip BCA · Rp52.500              ✅ Tercatat di 🟦 Toko Maju
ANI → BUDI                          ⬇️ Pemasukan Rp50.000 · Transfer
Rp50.000 + admin Rp2.500            Transfer dari ANI
29 Des 2026 · kode K7Q              Tanggal: 29 Des 2026
                                    Salah? Balas: batal
K7Q ini pemasukan atau pengeluaran?
 ○ ⬇️ Pemasukan
 ○ ⬆️ Pengeluaran
 ○ 🗑 Buang
```

The question names the amount too, if it is the same for both sides: `Rp100.000 (K7Q) ini …`.

**On WhatsApp the question is a poll**, sent after the details. The first line is bold.

- A vote counts like a tapped button. The first one counts; `batal` takes it back.
- Typing `1`, `masuk` or `keluar K7Q` works as well.
- If a vote cannot be decrypted, the bot says so and asks to type the answer.
- If WAHA does not send votes here, or a poll cannot be sent, the bot asks by text: `Balas 1 = pemasukan, 2 = pengeluaran, 3 = buang.`
- Votes on other polls of the same number are ignored.

---

## 8. Screens

| Path | Name | Content |
|---|---|---|
| `/masuk` | Login | Engraving and one sentence beside the form, language choice |
| `/` | Ringkasan | Period, the sheet, waiting slips, the two nearest targets, chart, categories, products |
| `/transaksi` | Transaksi | Totals of the period, entries by day with a total per day, search, kind, CSV. Tap an entry to change or delete it |
| `/dokumen` | Slip | Upload (several at once, drag and drop, camera), list, and the selected slip: image, facts, question, editable values and items |
| `/target` | Target | All targets, making and changing them, saving, history. On phones it opens from Ringkasan |
| `/akun` | Akun | Language, alerts, password, log out. On phones also the way to the admin pages |
| `/admin/pengguna` | Pengguna | Accounts |
| `/admin/buku` | Buku | Books, colors, limits, members |
| `/admin/bot` | Bot & whitelist | Contacts, senders not on the list, connections |

**Everywhere:** the book tile and the **Catat** button. On phones Catat is in the middle of the bottom bar.

**Dropdowns** are our own (`web/components/select.tsx`), so they look the same on every device. `Select` chooses one of a few; books show their color. `Suggest` is a text field with suggestions, used for the category. Both open above or below the field, wherever there is room, and work with arrow keys, Enter, Escape and by typing the first letters. Dates use the picker of the device.

```
Desktop                                       Phone
┌────────────┬──────────────────────────┐     ┌──────────────────┐
│ SlipLedger │ (Hari ini)(Bulan ini)…   │     │ ▓ Toko Maju ⇅    │
│ ▓▓▓▓▓▓▓▓▓▓ │ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓ ┌───────┐ │     │ (Bulan ini)…     │
│ ▓Toko Maju▓│ ▓Toko Maju   ◎▓ │Target │ │     │ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓ │
│ ( + Catat )│ ▓Rp9.095.690  ▓ │  39%  │ │     │ ▓Toko Maju   ◎ ▓ │
│ Ringkasan  │ ▓[Masuk][Keluar]└───────┘ │     │ ▓Rp9.095.690   ▓ │
│ Transaksi  │ 4 slip belum…   ┌───────┐ │     │ ▓[Masuk][Keluar] │
│ Slip     4 │ ┌─────────────┐ │Keluar │ │     │ 4 slip belum…    │
│ Target     │ │   chart     │ │untuk  │ │     │ Target 39%       │
│ Akun       │ └─────────────┘ │apa    │ │     │ (▭  ≡  +  ▯  ○)  │
│ Admin …    │ Masuk dari mana └───────┘ │     │                  │
└────────────┴──────────────────────────┘     └──────────────────┘
```

**States.** A page keeps its last figures, dimmed, while new ones load. Errors appear where the action was. While a slip is being read the list refreshes every 1.5 seconds, otherwise every 15; the summary every 20. The chosen book is remembered in the browser.

---

## 9. Architecture

```mermaid
flowchart LR
    P[Browser] -->|HTTPS| N[Cloudflare Tunnel] --> W[web: Next.js]
    W -->|/api/v1| A[api: Go]
    WA[WhatsApp] <--> E[WAHA]
    E -->|signed webhook| A
    A -->|send, get media| E
    A <-->|long polling| T[Telegram]
    A <-->|gateway| D[Discord]
    A --> DB[(PostgreSQL)]
    A --> F[(images)]
    A -->|/extract| O[transaction-ocr]
    A -.->|optional| L[language model]
```

- **One Go process** runs the API, the bots and the slip queue. Run a single instance: message order and bot connections are held in memory.
- **PostgreSQL is the queue.** Slips are taken with `FOR UPDATE SKIP LOCKED`; one is read at a time.
- **The browser talks only to Next.js**, which passes `/api/v1/*` on. The API needs no public address.
- **If a part fails**, the rest goes on. Without the OCR, slips wait in the queue. Without Telegram or Discord, the bot keeps reconnecting. Without the model, the rules answer.

| Path | Content |
|---|---|
| `api/internal/core/domain` | Rules: money, dates, books, slips |
| `api/internal/core/service` | Use cases, the assistant, and the ports they need. Standard library only, checked by a test |
| `api/internal/adapter` | HTTP, chat channels, PostgreSQL, OCR, language model, files, passwords |
| `api/db` | Migrations (goose) and queries (sqlc) |
| `api/test` | Scenarios on a real PostgreSQL |
| `web/app`, `web/components`, `web/lib` | Pages, shared parts, API types and formats |
| `web/app/globals.css` | The design tokens of section 2 |
| `web/components/guilloche.tsx` | The engraving |

---

## 10. Data

```mermaid
erDiagram
    users ||--o{ sessions : has
    users ||--o{ members : ""
    workspaces ||--o{ members : ""
    workspaces ||--o{ transactions : ""
    workspaces ||--o{ documents : ""
    users ||--o{ contacts : "writes as"
    contacts }o--|| workspaces : "records in"
    workspaces ||--o{ goals : "saves for"
    goals ||--o{ goal_entries : ""
    documents ||--o{ document_items : ""
    documents |o--o| transactions : "becomes"
```

In the database and code a book is a `workspace` and a slip is a `document`.

| Table | Key columns | Notes |
|---|---|---|
| `goals` | name, target, started_on, deadline, alerted_on | The view `goal_totals` adds what is saved |
| `goal_entries` | goal_id, amount | Negative is money taken out |
| `users` | email, phone, password_hash, is_admin, active, language, alerts_off | Email and phone unique; one is required |
| `sessions` | token_hash, user_id, expires_at | Only the hash of the cookie |
| `workspaces` | name, kind, color, timezone, daily_doc_limit | |
| `members` | workspace_id, user_id | |
| `contacts` | channel, handle, external_id, chat_id, user_id, workspace_id, active, draft | The whitelist. `draft` is the open question, valid 24 hours |
| `unknown_senders` | channel, external_id, name, message_count | |
| `inbound_messages` | channel, message_id | Kept 14 days, against repeated deliveries |
| `polls` | id, options | WhatsApp polls and what each option stands for. Kept 90 days |
| `documents` | code, status, sha256, file_path, amount, fee, total, doc_date, reference, review_reasons, duplicate_of, raw, attempts, run_after | Also the queue |
| `document_items` | name, qty, price | `price` is for the whole line |
| `transactions` | kind, amount, category, description, occurred_on, source, document_id | `document_id` unique |

Amounts are `bigint` in whole rupiah. IDs are UUIDv7, so they sort by time. Times are UTC; `occurred_on` is a plain date in the book's time zone.

---

## 11. HTTP API

For the panel. Base path `/v1` on the API, `/api/v1` through the panel. JSON, session cookie.

Errors: `{"error":{"code":"invalid","message":"…","request_id":"…"}}`. The message is meant for people, in the language of the `X-Language` header (`id` or `en`).

| Code | Status | Meaning |
|---|---|---|
| `invalid` | 400 | Wrong input |
| `unauthorized` | 401 | Not logged in, or wrong login |
| `forbidden` | 403 | Admins only, or the request came from another site |
| `not_found` | 404 | Does not exist, or not yours |
| `conflict` | 409 | Taken, or already decided |
| `rate_limited` | 429 | Too many requests, or the daily limit |

| Method and path | Purpose |
|---|---|
| `POST /auth/login` · `POST /auth/logout` | `{login, password}`; sets or clears the cookie |
| `GET /me` · `POST /me/password` · `PUT /me/language` · `PUT /me/alerts` | User, books, categories; `{current, next}`; `{language}`; `{alerts}` |
| `GET /workspaces/{ws}/report?from&to` | Section 5.2. Default: this month |
| `GET /workspaces/{ws}/transactions?from&to&kind&category&q&cursor` | 50 per page; `next` is the next cursor |
| `GET /workspaces/{ws}/transactions.csv` | Same filters |
| `POST /workspaces/{ws}/transactions` · `PUT`, `DELETE …/{id}` | `{kind, amount, category, description, date}` |
| `GET, POST /workspaces/{ws}/goals` · `PUT`, `DELETE …/{id}` | `{name, target, deadline, saved}`. Answers include `percent`, `status`, `expected`, `behind` and `per_month` |
| `GET, POST …/goals/{id}/entries` · `DELETE …/{entry}` | `{amount}`; negative takes money out |
| `GET /workspaces/{ws}/documents?status&cursor` | `status` is a comma-separated list |
| `POST /workspaces/{ws}/documents` | Form with `file` and `caption`. 201 new, 200 the same image existed |
| `GET …/documents/{id}` · `GET …/{id}/image` | `suggested` holds amount, description and date for each answer |
| `POST …/documents/{id}/record` | Transaction fields and optional `items`. Empty fields come from the slip |
| `POST …/documents/{id}/discard` · `…/retry` | |
| `GET, POST /admin/users` · `PUT …/{id}` · `POST …/{id}/password` | |
| `GET, POST /admin/workspaces` · `PUT …/{id}` · `PUT, DELETE …/{id}/members/{user}` | Includes `color` |
| `GET, POST /admin/contacts` · `PUT, DELETE …/{id}` | |
| `GET /admin/unknown-senders` · `DELETE …/{channel}/{id}` | |
| `GET /admin/channels` · `POST /admin/channels/whatsapp/webhook` | Connections; adds this API to the webhooks of the WAHA session, for messages and poll votes |

Without login: `GET /livez`, `GET /readyz`, `POST /webhooks/waha` (needs `X-Webhook-Hmac`).

---

## 12. Security and privacy

| Topic | Rule |
|---|---|
| Passwords | argon2id (19 MiB, 2 passes). An unknown login takes as long as a wrong password and gets the same answer |
| Cookie | HttpOnly, SameSite=Lax, Secure on HTTPS. The database holds only a hash |
| Requests from other sites | Refused unless they come from `PUBLIC_URL` |
| Rate limits | 10 login tries per account name in 10 minutes; 600 requests a minute per address |
| Webhook | HMAC-SHA512 over the body, compared in constant time; other sessions, groups, own messages and messages older than a day are ignored |
| Discord downloads | Only from Discord's own servers, over HTTPS |
| Tokens | The Telegram token is removed from error messages |
| Spreadsheet export | Cells cannot start a formula |
| Images | Only for members, through the API |

**What leaves the server:** messages through WhatsApp, Telegram and Discord themselves, and, if a language model is set, the data in 7.4. Slips are read on your own server.

**Personal data:** slips hold names and account numbers. They stay until deleted from the server; there is no automatic deletion yet.

---

## 13. Settings

Set in `.env` (see `.env.example`) or as Komodo variables.

| Variable | Default | Meaning |
|---|---|---|
| `PUBLIC_URL` | required | The panel's exact address |
| `POSTGRES_PASSWORD` | required | |
| `ADMIN_LOGIN`, `ADMIN_PASSWORD` | | The first admin |
| `OCR_URL`, `OCR_API_KEY` | `http://transaction-ocr:8000` | The OCR service |
| `WAHA_URL`, `WAHA_API_KEY` | off | WhatsApp |
| `WAHA_SESSION` | `default` | The WAHA session with the bot's number |
| `WAHA_WEBHOOK_SECRET` | | Signs the webhook. At least 16 characters |
| `WAHA_WEBHOOK_URL` | `http://slipledger-api:8080/webhooks/waha` | This API as the WAHA server reaches it |
| `WAHA_NETWORK` | `private_net` | Komodo only: Docker network of the WAHA container |
| `TUNNEL_NETWORK` | `homeserver` | Komodo only: Docker network of the cloudflared container |
| `TELEGRAM_BOT_TOKEN`, `DISCORD_BOT_TOKEN` | off | |
| `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` | off | Any OpenAI-style API |

---

## 14. Running it

- **Deploy:** the README has the steps for a laptop and for Komodo. No ports are published on the homeserver. The panel is public through the existing Cloudflare Tunnel, whose `cloudflared` container reaches it on `homeserver`. The API is not public; it shares `private_net` with WAHA, for messages and webhooks both ways.
- **Database changes** are applied when the API starts.
- **Back up** the `postgres` and `images` volumes together.
- **WhatsApp risk:** WAHA is an unofficial gateway and WhatsApp can ban the number. Use a separate number. The bot replies, and writes first only for alerts (5.3), which people can switch off.

### 14.1 What is tested

| Test | Covers |
|---|---|
| Rules | Amounts, phone numbers, periods, which amount and date to use |
| Scenarios on PostgreSQL | Whitelist, user name takeover, asking, codes, duplicates, undo, repeated webhooks and double taps at the same moment, the daily limit under load, OCR outage, separation of books, login, language model, switching books, the bot in English, targets, and alerts (not repeated, not at night, retried, switched off) |
| Languages | Every text has English with the same placeholders. Every page was searched for leftover Indonesian in English mode |
| Channels | WAHA and Telegram message formats, against stand-in servers |
| By hand | WhatsApp flow and panel with the real OCR code, on generated slips, on desktop and phone size |

**Not tested yet:** a live WAHA server, live Telegram and Discord bots, a real language model, and real slips from providers other than those in the OCR's own README.

---

## 15. Not built yet

| Item | Note |
|---|---|
| Several reference numbers per slip | Wanted. The OCR returns one, so its API must change first |
| Failed or pending transfers | The OCR does not report a "Gagal" slip as such. The person must notice it |
| Commercial plans and quotas | Today: one daily limit per book, set by an admin |
| API keys for merchants' own systems | |
| Password reset by code | Today an admin sets a new password |
| Corrections as training data | The full OCR answer is already stored; what people changed is not marked |
| Roles inside a book | Owner and staff |
| Sales targets and spending limits, recurring entries, reminders | |
| Automatic deletion of old images | |
| PDF and HEIC files | |
| Dark mode, install as an app | |
| Audit log of admin actions | |

---

## 16. Decisions

| Decision | Choice | Why |
|---|---|---|
| Design concept | Warna Uang: a banknote color per book | Prevents recording in the wrong book, and belongs to the subject |
| Green and red books | Not offered | They mean income and expense |
| Income or expense of a slip | Always asked | The slip does not say; a wrong guess doubles the error |
| Fee | Out of income, in expense | It matches the money that really moved |
| Date | The one on the slip, within a year | Slips are often sent days later |
| Duplicates | Same image: not recorded. Same reference: warned | A misread reference must not block a real slip |
| Money for a target | Not an expense | It is still the owner's; counting it would make *Sisa* wrong, and the purchase would count twice |
| Alerts | Weekly at most, one message per book | A reminder that nags gets muted, and unasked messages raise the WhatsApp ban risk |
| Waiting slips | Not in the totals, but shown | Totals stay trustworthy |
| WhatsApp gateway | WAHA, instead of Evolution API since 2026-12-30 | Chosen by the owner. Webhooks are signed, and one session can serve several apps. It sits behind an adapter, so it can be replaced |
| Languages | Per person, not per book | A family or shop can share a book in two languages |
| Text understanding | Rules, then a language model | Cost, speed, and no invented amounts |
| Admins and book contents | No access unless they are members | Personal money is private |
| Login | Session cookie in the database | Can be ended at once; simpler than tokens |
| Queue | PostgreSQL | One service less than Redis or Kafka |
| Amounts | Whole rupiah | No cents in daily use, no rounding errors |

---

## 17. Progress tracker

<!-- bars -->
```
Built   ████████████████████ 100% (20 of 20)
Tested  ██████████████████░░ 90% (18 of 20)
Live    ████████░░░░░░░░░░░░ 40% (8 of 20)
Later   ░░░░░░░░░░░░░░░░░░░░ 0% (0 of 12)
```
<!-- /bars -->

The bars count the boxes below. After ticking one, run `node scripts/progress.mjs`; it redraws them.

- **Built:** the code is there.
- **Tested:** it passed here, by an automated test or by hand. Stand-ins for outside services count.
- **Live:** it worked on the real server with real accounts.

### 17.1 Version 1

<!-- v1 -->
| Part | Section | Built | Tested | Live |
|---|---|---|---|---|
| Login, accounts and sessions | 3 | ✅ | ✅ | ✅ |
| Books, members and colors | 4 | ✅ | ✅ | ⬜ |
| Panel design *Warna Uang* | 2 | ✅ | ✅ | ⬜ |
| Indonesian and English | 3.1 | ✅ | ✅ | ⬜ |
| Reading slips with the OCR | 6.3 | ✅ | ✅ | ✅ |
| Income or expense, amounts and dates | 6.4 | ✅ | ✅ | ✅ |
| Duplicates and warnings | 6.6 | ✅ | ✅ | ⬜ |
| Daily slip limit | 4 | ✅ | ✅ | ⬜ |
| Transactions | 5.1 | ✅ | ✅ | ✅ |
| Reports and CSV | 5.2 | ✅ | ✅ | ⬜ |
| Targets with percentage | 5.3 | ✅ | ✅ | ⬜ |
| Target alerts | 5.3 | ✅ | ✅ | ⬜ |
| Whitelist | 7.1 | ✅ | ✅ | ✅ |
| Chat commands and text | 7.2 | ✅ | ✅ | ⬜ |
| WhatsApp through WAHA | 7 | ✅ | ✅ | ✅ |
| Telegram | 7 | ✅ | ✅ | ⬜ |
| Discord | 7 | ✅ | ⬜ | ⬜ |
| Language model | 7.4 | ✅ | ⬜ | ⬜ |
| Docker images | 14 | ✅ | ✅ | ✅ |
| Komodo deployment | 14 | ✅ | ✅ | ✅ |
<!-- /v1 -->

### 17.2 Next, to turn *Live* green

1. Fill in `.env`, start the app, log in and make a book.
2. Upload one real slip in the panel. This checks the deployed OCR.
3. Connect WhatsApp, allow your own number, then send a slip and `beli kopi 25rb`.
4. Make a target with a deadline in chat. Its first alert can only come once it is behind the plan.
5. Telegram, Discord and the language model, if you want them.

### 17.3 Later

Ideas, not promises. Details are in [section 15](#15-not-built-yet).

<!-- later -->
| Part | Built |
|---|---|
| Several reference numbers per slip | ⬜ |
| Failed or pending transfers | ⬜ |
| Commercial plans and quotas | ⬜ |
| API keys for merchants' own systems | ⬜ |
| Password reset by code | ⬜ |
| Corrections as training data | ⬜ |
| Roles inside a book | ⬜ |
| Sales targets, spending limits, recurring entries, reminders | ⬜ |
| Automatic deletion of old images | ⬜ |
| PDF and HEIC files | ⬜ |
| Dark mode, install as an app | ⬜ |
| Audit log of admin actions | ⬜ |
<!-- /later -->
