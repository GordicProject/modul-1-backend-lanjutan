"""Generate laporan modul 10 (DOCX) + placeholder screenshot (PNG).

Jalankan:  python tools/make_report.py
Output:
  - C:\\temp\\report_png\\  (placeholder PNG, 10 file)
  - C:\\temp\\Laporan_Modul_10.docx
"""
import os
from docx import Document
from docx.shared import Pt, Inches, Cm, RGBColor
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml.ns import qn
from PIL import Image, ImageDraw

SCR_DIR = r"C:\temp\report_png"
os.makedirs(SCR_DIR, exist_ok=True)


def make_png(fname, lines):
    """Buat placeholder PNG 800x300 dengan border + teks di tengah."""
    path = os.path.join(SCR_DIR, fname)
    img = Image.new("RGB", (800, 300), "#f5f5f5")
    draw = ImageDraw.Draw(img)
    draw.rectangle([4, 4, 795, 295], outline="#aaaaaa", width=2)
    y = 150 - len(lines) * 14
    for line in lines:
        draw.text((200, y), line, fill="#444444")
        y += 28
    img.save(path, "PNG")
    return path


pngs = {
    "structure":      make_png("01_structure.png",
        ["[SS 1: Struktur folder proyek]",
         "(screenshot file explorer / IDE folder tree)"]),
    "jwt_code":       make_png("02_jwt_code.png",
        ["[SS 2: Kode helper/jwt.go — GenerateAccess & Parse]",
         "(screenshot IDE menampilkan file jwt.go)"]),
    "token_pair":     make_png("03_token_pair.png",
        ["[SS 3: Respons POST /auth/login]",
         "(screenshot terminal: curl login, response JSON)",
         "  berisi access_token, refresh_token, expires_in)"]),
    "refresh_flow":   make_png("04_refresh_flow.png",
        ["[SS 4: Respons POST /auth/refresh]",
         "(screenshot terminal: curl refresh)",
         "  token baru + token lama dicabut)"]),
    "rate_limit_code": make_png("05_rate_limit_code.png",
        ["[SS 5: Kode middleware/auth.go — 4 rate limiter]",
         "(screenshot IDE: LoginRateLimiter, RegisterRateLimiter,",
         "  RefreshRateLimiter, GlobalRateLimiter)"]),
    "rate_limit_429": make_png("06_rate_limit_429.png",
        ["[SS 6: Respons 429 — limit login terlampaui]",
         "(screenshot terminal: for-loop 6x curl POST /auth/login,",
         "  baris ke-6 menunjukkan 429 Too Many Requests)"]),
    "security_code":  make_png("07_security_code.png",
        ["[SS 7: Kode middleware/security.go]",
         "(screenshot IDE: SecurityMiddleware,",
         "  stripUntrustedHeaders, cleanupQueryParams)"]),
    "audit_code":     make_png("08_audit_code.png",
        ["[SS 8: Kode middleware/audit.go]",
         "(screenshot IDE: AuditMiddleware)",
         "  + NewAuditLogger)"]),
    "audit_log":      make_png("09_audit_log.png",
        ["[SS 9: Isi logs/audit.log — event keamanan JSON]",
         "(screenshot Notepad/VSCode membuka file audit.log,",
         "  baris-baris JSON: rate_limit_triggered, unauthorized)"]),
    "route_code":     make_png("10_route_code.png",
        ["[SS 10: Kode route/route.go - wiring rate limiter]",
         "(screenshot IDE: auth grup /auth dengan",
         "  register->RegisterRateLimiter, login->LoginRateLimiter,",
         "  refresh->RefreshRateLimiter)"]),
}


# ════════════ BUILD DOCX ════════════
doc = Document()

# Default: Times New Roman 12pt, hitam, spasi 1.5
style = doc.styles["Normal"]
style.font.name = "Times New Roman"
style.font.size = Pt(12)
style.font.color.rgb = RGBColor(0, 0, 0)
style.paragraph_format.line_spacing = 1.5

def set_spacing(p, before=0, after=0):
    p.paragraph_format.space_before = Pt(before)
    p.paragraph_format.space_after = Pt(after)
    p.paragraph_format.line_spacing = 1.5

def add_heading(text, level=1):
    h = doc.add_heading(text, level=level)
    for r in h.runs:
        r.font.name = "Times New Roman"
        r.font.color.rgb = RGBColor(0, 0, 0)
        r.font.size = Pt({0:16, 1:14, 2:12}.get(level, 12))
    set_spacing(h, before=12, after=6)

def add_para(text, bold=False, italic=False):
    p = doc.add_paragraph()
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.font.size = Pt(12)
    r.font.bold = bold
    r.font.italic = italic
    r.font.color.rgb = RGBColor(0, 0, 0)
    set_spacing(p)
    return p

def add_screenshot(key, caption):
    p = doc.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    set_spacing(p, before=6, after=0)
    run = p.add_run()
    try:
        run.add_picture(pngs[key], width=Inches(5.5))
    except Exception:
        p.add_run(f"[ TANGKAPAN LAYAR: {key} ]").font.size = Pt(10)
    cap = doc.add_paragraph()
    cap.alignment = WD_ALIGN_PARAGRAPH.CENTER
    cr = cap.add_run(caption)
    cr.font.size = Pt(10)
    cr.font.italic = True
    cr.font.name = "Times New Roman"
    cr.font.color.rgb = RGBColor(0, 0, 0)
    set_spacing(cap, before=2, after=12)

def add_bullet(text):
    p = doc.add_paragraph(style="List Bullet")
    r = p.add_run(text)
    r.font.name = "Times New Roman"
    r.font.size = Pt(12)
    r.font.color.rgb = RGBColor(0, 0, 0)
    p.paragraph_format.left_indent = Cm(0.5)
    set_spacing(p)

def add_mono(text, indent=0.5):
    p = doc.add_paragraph()
    r = p.add_run(text)
    r.font.name = "Courier New"
    r.font.size = Pt(10)
    r.font.color.rgb = RGBColor(0, 0, 0)
    p.paragraph_format.left_indent = Cm(indent)
    p.paragraph_format.line_spacing = 1.0
    p.paragraph_format.space_before = Pt(0)
    p.paragraph_format.space_after = Pt(0)
    return p


# ── SAMPUL ──
for _ in range(6):
    add_para("")
add_para("LAPORAN PRAKTIKUM", bold=True)
add_para("PEMROGRAMAN BACKEND LANJUT", bold=True)
add_para("")
add_para("MODUL 10 — Advanced API Security", bold=True)
add_para("")
add_para("")
add_para("Nama  : [nama lengkap]")
add_para("NIM   : [NIM kamu]")
add_para("")
add_para("")
add_para("2025/2026")
doc.add_page_break()

# ── DAFTAR ISI ──
add_heading("DAFTAR ISI", level=1)
for item in ["1.  Pendahuluan",
             "2.  Struktur Proyek",
             "3.  Implementasi Modul 10",
             "    3.1  JWT & Refresh Token",
             "    3.2  Rate Limiting & Brute Force Protection",
             "    3.3  Middleware Security",
             "    3.4  Audit Trail & Logging",
             "4.  Pengujian & Hasil",
             "5.  Kesimpulan"]:
    add_para(item)
doc.add_page_break()

# ── 1. PENDAHULUAN ──
add_heading("1. PENDAHULUAN", level=1)
add_para(
    "Modul 10 membahas Advanced API Security, yaitu lapisan keamanan yang "
    "diterapkan di atas fungsionalitas dasar API untuk melindungi aplikasi "
    "dari serangan umum di lingkungan produksi. Empat submodul yang "
    "diberikan dalam praktikum ini adalah: (1) JWT & Refresh Token, "
    "(2) Rate Limiting & Brute Force Protection, (3) Middleware Security, "
    "dan (4) Audit Trail & Logging.")
add_para(
    "Penerapan keamanan API bukan satu kali selesai; ia adalah lapisan "
    "bertingkat (defense-in-depth). Setiap lapisan menangani jenis ancaman "
    "yang berbeda: JWT membatasi jendela eksploitasi token yang dicuri; "
    "rate limiting mencegah serangan volume tinggi; middleware security "
    "membuang input yang tidak dapat dipercaya; dan audit trail memberikan "
    "jejak untuk investigasi setelah insiden terjadi.")

# ── 2. STRUKTUR PROYEK ──
add_heading("2. STRUKTUR PROYEK", level=1)
add_para(
    "Proyek ini menggunakan Go (Fiber) + PostgreSQL dengan arsitektur "
    "layered: model → repository → service → route + middleware.")
for line in [
    "main.go",
    "config/          # rakitan Fiber, .env, logger",
    "database/        # pgxpool",
    "middleware/",
    "  auth.go        # RequireAuth + 4 rate limiter (modul 10.2)",
    "  security.go    # SecurityMiddleware (modul 10.3)",
    "  audit.go       # AuditMiddleware (modul 10.4)",
    "  role.go        # RequireRole",
    "helper/",
    "  jwt.go         # JWTManager (modul 10.1)",
    "  security.go    # bcrypt, RandomToken, SHA256Hex",
    "  errors.go      # AppError + kode error",
    "app/",
    "  model/         # struct domain",
    "  repository/    # PostgreSQL",
    "  service/       # handler HTTP + orkestrasi",
    "route/",
    "  route.go       # pemetaan URL + wiring middleware",
    "migrations/      # SQL",
]:
    add_mono(line)
add_screenshot("structure",
    "Gambar 2.1 — Struktur folder proyek (screenshot file explorer / IDE)")

# ── 3. IMPLEMENTASI ──
doc.add_page_break()
add_heading("3. IMPLEMENTASI MODUL 10", level=1)

# 3.1
add_heading("3.1 JWT & Refresh Token", level=2)
add_para("Sistem autentikasi memakai dua jenis token yang diterbitkan sekaligus saat login:")
add_bullet("Access Token (JWT HS256): masa berlaku 15 menit, memuat subject (user ID), username, role, issuer, iat, exp. Diverifikasi di setiap request lewat middleware RequireAuth.")
add_bullet("Refresh Token: string acak 32 byte (256 bit), disimpan di tabel refresh_tokens sebagai SHA-256 hash. Masa berlaku 7 hari. Setiap pemakaian memicu rotasi — token lama langsung dicabut.")
add_para(
    "Implementasi utama ada di helper/jwt.go (GenerateAccess, Parse) dan "
    "app/service/auth_service.go (Login, Refresh, Logout, ChangePassword). "
    "Verifikasi tanda tangan JWT menolak token dengan algoritma selain HMAC "
    "(mencegah serangan alg:none).")
add_screenshot("jwt_code", "Gambar 3.1 — Kode helper/jwt.go: GenerateAccess dan Parse")
add_screenshot("token_pair", "Gambar 3.2 — Respons POST /auth/login: pasangan access & refresh token")
add_screenshot("refresh_flow", "Gambar 3.3 — Respons POST /auth/refresh: token baru, token lama dicabut")

# 3.2
doc.add_page_break()
add_heading("3.2 Rate Limiting & Brute Force Protection", level=2)
add_para("Rate limiting diterapkan menggunakan middleware limiter bawaan Fiber. Empat level limit dipasang:")

table = doc.add_table(rows=5, cols=3)
table.style = "Table Grid"
for i, h in enumerate(["Endpoint", "Limit", "Tujuan"]):
    c = table.rows[0].cells[i]
    c.text = h
    for p in c.paragraphs:
        p.alignment = WD_ALIGN_PARAGRAPH.CENTER
        for r in p.runs:
            r.font.bold = True
            r.font.size = Pt(10)
            r.font.name = "Times New Roman"

for row_idx, row_data in enumerate([
    ["POST /auth/login", "5/menit/IP", "Mencegah brute force password"],
    ["POST /auth/register", "3/menit/IP", "Mencegah spam akun + DoS"],
    ["POST /auth/refresh", "20/menit/IP", "Mencegah abuse token refresh"],
    ["Seluruh API (global)", "100/menit/IP", "Jaring pengaman terakhir"],
], start=1):
    for col_idx, val in enumerate(row_data):
        c = table.rows[row_idx].cells[col_idx]
        c.text = val
        for p in c.paragraphs:
            for r in p.runs:
                r.font.size = Pt(10)
                r.font.name = "Times New Roman"

add_para("")
add_para(
    "Respons saat limit tercapai: HTTP 429 dengan header Retry-After: 60. "
    "Proteksi tambahan: login dengan username yang tidak ada tetap "
    "menjalankan hash bcrypt dummy agar waktu respons identik "
    "(mencegah user enumeration lewat timing attack).")
add_screenshot("rate_limit_code", "Gambar 3.4 — Kode middleware/auth.go: 4 rate limiter")
add_screenshot("rate_limit_429", "Gambar 3.5 — Respons 429 saat limit login terlampaui (6 request beruntian)")

# 3.3
doc.add_page_break()
add_heading("3.3 Middleware Security", level=2)
add_para("Middleware Security (modul 10.3) dipasang global di config/app.go, setelah helmet dan recover, sebelum route. Melaksanakan tiga pemeriksaan:")
add_bullet("Strip header tidak terpercaya: X-Forwarded-For, X-Real-IP, X-Client-IP, X-Request-ID dibuang jika dikirim client langsung. Header ini hanya valid jika diisi proxy/reverse proxy.")
add_bullet("Batasan ukuran body: 10 MB maksimum (jaringan kedua di atas BodyLimit 1 MB dari config Fiber). Respons 413 jika terlampaui.")
add_bullet("Parameter pollution protection: parameter duplikat di query string (mis. ?id=1&id=2) dibuang — hanya nilai pertama dipertahankan.")
add_screenshot("security_code", "Gambar 3.6 — Kode middleware/security.go: SecurityMiddleware")

# 3.4
doc.add_page_break()
add_heading("3.4 Audit Trail & Logging", level=2)
add_para(
    "Audit Trail (modul 10.4) mencatat event keamanan ke file terpisah "
    "logs/audit.log, dalam format JSON terstruktur (slog). Berbeda dari "
    "log aplikasi biasa (logs/app.log), audit log hanya berisi event "
    "yang relevan untuk investigasi keamanan.")
add_para("Event yang dicatat:")
add_bullet("401 Unauthorized — token tidak valid / expired / belum login")
add_bullet("403 Forbidden — role tidak cukup")
add_bullet("413 Payload Too Large — body/header melebihi batas")
add_bullet("429 Too Many Requests — rate limit triggered")
add_bullet("5xx Server Error — kegagalan sisi server")
add_para(
    "Setiap baris memuat: timestamp, request_id, event_type, IP, method, "
    "path, status_code, username/user_id/role (jika terautentikasi), detail. "
    "Rotasi otomatis: max 10 MB per file, 5 backup, 14 hari (lumberjack).")
add_screenshot("audit_code", "Gambar 3.7 ��� Kode middleware/audit.go: AuditMiddleware")
add_screenshot("audit_log", "Gambar 3.8 — Isi logs/audit.log: event keamanan dalam format JSON")
add_screenshot("route_code", "Gambar 3.9 — Kode route/route.go: wiring rate limiter di grup /auth")

# ── 4. PENGUJIAN ──
doc.add_page_break()
add_heading("4. PENGUJIAN & HASIL", level=1)

add_heading("4.1 Pengujian Rate Limiting", level=2)
add_para("Pengujian dilakukan dengan 6 request login beruntian (melebihi limit 5/menit). Hasil: 5 request pertama diterima (401 karena password salah), request ke-6 mendapat 429.")
add_para("Perintah pengujian:")
for line in [
    'for i in $(seq 1 6); do',
    '  curl -s -o /dev/null -w "%{http_code}\\n" -X POST \\',
    '    http://localhost:8081/api/v1/auth/login \\',
    '    -H "Content-Type: application/json" \\',
    '    -d \'{"username":"budi","password":"S3cur3P4ss!"}\'',
    'done',
]:
    add_mono(line)
add_para(
    "Hasil yang diharapkan: baris 1–5 → 401, baris 6 → 429. "
    "Header respons 429 mengandung Retry-After: 60.")

add_heading("4.2 Pengujian Security Middleware", level=2)
add_para(
    "Parameter pollution diuji dengan mengirim query ?id=1&id=2. "
    "Middleware membersihkan parameter duplikat sehingga hanya id=1 "
    "yang diproses. Header X-Forwarded-For yang dikirim client dibuang "
    "dan tidak mempengaruhi c.IP().")

add_heading("4.3 Pengujian Audit Trail", level=2)
add_para(
    "Setelah menjalankan skenario di atas, file logs/audit.log berisi "
    "baris-baris JSON dengan event_type yang sesuai. Contoh: saat "
    "request ke-6 login mendapat 429, baris baru muncul di audit.log "
    "dengan event_type: rate_limit_triggered.")

# ── 5. KESIMPULAN ──
doc.add_page_break()
add_heading("5. KESIMPULAN", level=1)
add_para(
    "Modul 10 menunjukkan bahwa keamanan API adalah lapisan bertingkat. "
    "JWT & refresh token membatasi dampak token yang dicuri; rate limiting "
    "mencegah serangan volume; middleware security membuang input yang "
    "tidak dapat dipercaya; dan audit trail memberikan jejak untuk "
    "investigasi pasca-insiden. Kombinasi keempatnya membentuk pertahanan "
    "yang lebih kuat dibandingkan masing-masing secara terpisah.")
add_para(
    "Implementasi di proyek ini menggunakan Go + Fiber + PostgreSQL, "
    "dengan arsitektur layered yang memisahkan concern keamanan "
    "(middleware) dari logika bisnis (service).")

# ── save ──
out = r"C:\temp\Laporan_Modul_10.docx"
doc.save(out)
print(f"Laporan: {out}")
print(f"PNG placeholder: {SCR_DIR}")
for name in sorted(os.listdir(SCR_DIR)):
    if name.endswith(".png"):
        print(f"  {name}")
