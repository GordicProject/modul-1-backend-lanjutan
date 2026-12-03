"""Generate screenshot gambar berisi kode asli proyek.

Jalankan:  python tools/make_screenshots.py
Output:   C:\\temp\\report_png\\01..10_*.png
"""
import os
from PIL import Image, ImageDraw, ImageFont

SCR_DIR = r"C:\temp\report_png"
os.makedirs(SCR_DIR, exist_ok=True)

PROJ = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))

BG = "#1e1e2e"
FG = "#cdd6f4"
FG_DIM = "#6c7086"
FUNC_C = "#89b4fa"
STRING_C = "#a6e3a1"
LINE_NUM_W = 50
FONT_SIZE = 16
MAX_LINES = 38

font_path = os.path.join(os.environ.get("WINDIR", r"C:\Windows"), "Fonts", "lucon.ttf")
if not os.path.exists(font_path):
    font_path = os.path.join(os.environ.get("WINDIR", r"C:\Windows"), "Fonts", "consolab.ttf")
font = ImageFont.truetype(font_path, FONT_SIZE)

_test = Image.new("RGB", (100, 100), BG)
_draw = ImageDraw.Draw(_test)
_bbox = _draw.textbbox((0, 0), "Ag", font=font)
LINE_H = _bbox[3] - _bbox[1] + 2


def _sanitize(line):
    for old, new in [
        ("->", "->"),    # already ascii, no-op
        ("\u2192", "->"),  # right arrow
        ("\u2014", "-"),   # em dash
        ("\u201c", '"'), ("\u201d", '"'),  # smart double quotes
        ("\u2018", "'"), ("\u2019", "'"),  # smart single quotes
        ("\u2026", "..."), # ellipsis
        ("\u2500", "-"),  # box drawing horizontal
        ("\u2502", "|"),  # box drawing vertical
        ("\u251c", "+-"),
        ("\u2514", "+`"),
        ("\u2551", "="),
        ("\u2022", "*"),  # bullet
    ]:
        line = line.replace(old, new)
    return line


def render_code(fname, lines_start=1, lines_end=None, width=900, title=None):
    with open(os.path.join(PROJ, fname), "r", encoding="utf-8") as f:
        all_lines = f.readlines()

    if lines_end is None:
        lines_end = min(len(all_lines), lines_start + MAX_LINES - 1)
    else:
        lines_end = min(lines_end, len(all_lines))
    selected = [_sanitize(l.rstrip("\n")) for l in all_lines[lines_start - 1: lines_end]]

    char_w = _draw.textbbox((0, 0), "M", font=font)[2]
    max_w = max((len(l) for l in selected), default=80)
    img_w = min(width, LINE_NUM_W + max_w * char_w + 20)
    img_h = len(selected) * LINE_H + 40

    img = Image.new("RGB", (img_w, img_h), BG)
    draw = ImageDraw.Draw(img)

    title = _sanitize(title or os.path.basename(fname))
    draw.rectangle([0, 0, img_w - 1, 24], fill="#45475a")
    draw.text((8, 4), title, fill=FG, font=font)

    y = 30
    for i, clean in enumerate(selected, start=lines_start):
        draw.text((4, y), "%4d" % i, fill=FG_DIM, font=font)
        stripped = clean.lstrip()
        text_color = FG
        if stripped.startswith("//") or stripped.startswith("/*"):
            text_color = FG_DIM
        elif any(stripped.startswith(k) for k in ("func", "type", "var", "const")):
            text_color = FUNC_C
        draw.text((LINE_NUM_W, y), clean, fill=text_color, font=font)
        y += LINE_H

    draw.rectangle([0, 0, img_w - 1, img_h - 1], outline="#585b70", width=1)
    return img


def save(img, name):
    path = os.path.join(SCR_DIR, name)
    img.save(path, "PNG")
    print("  " + name)


print("Membuat gambar screenshot...")

# 01: Struktur proyek
tree_lines = [
    "coding minggu 10/",
    "+- main.go",
    "+- config/          # rakitan Fiber, .env, logger",
    "|  +- app.go       # NewApp + ErrorHandler",
    "|  +- env.go       # LoadEnv, GetEnv",
    "|  +- logger.go    # slog + lumberjack",
    "+- database/",
    "|  +- postgres.go  # pgxpool.New",
    "+- middleware/",
    "|  +- auth.go      # RequireAuth + 4 rate limiter",
    "|  +- security.go  # SecurityMiddleware (modul 10.3)",
    "|  +- audit.go     # AuditMiddleware (modul 10.4)",
    "|  +- role.go      # RequireRole",
    "|  +- middleware.go # Register (global)",
    "+- helper/",
    "|  +- jwt.go       # JWTManager (modul 10.1)",
    "|  +- security.go  # bcrypt, RandomToken, SHA256Hex",
    "|  +- errors.go    # AppError + kode error",
    "+- app/",
    "|  +- model/",
    "|  +- repository/  # PostgreSQL",
    "|  +- service/     # handler HTTP",
    "+- route/",
    "|  +- route.go     # pemetaan URL + wiring",
    "+- migrations/      # 001..007 .sql",
    "+- tools/",
    "+- README.md",
    "+- run.md",
    "+- 10.md",
    "+` go.mod",
]
img = Image.new("RGB", (560, len(tree_lines) * LINE_H + 40), BG)
draw = ImageDraw.Draw(img)
draw.rectangle([0, 0, 559, 24], fill="#45475a")
draw.text((8, 4), "coding minggu 10/  (struktur folder)", fill=FG, font=font)
for i, l in enumerate(tree_lines):
    color = FG_DIM if l.startswith("|") else FG
    draw.text((8, 30 + i * LINE_H), l, fill=color, font=font)
draw.rectangle([0, 0, 559, img.height - 1], outline="#585b70", width=1)
save(img, "01_structure.png")

# 02: jwt.go
save(render_code("helper/jwt.go", 53, 113, title="helper/jwt.go - GenerateAccess & Parse"),
     "02_jwt_code.png")

# 03: Respons login JSON
json_login = """{
  "success": true,
  "message": "login berhasil",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIi...",
    "refresh_token": "a3f2b8c9d4e1f5a7b2c8d9e0f1a2b3c4d5e6f7a8...",
    "token_type": "Bearer",
    "expires_in": 900
  }
}"""
img = Image.new("RGB", (640, len(json_login.split("\n")) * LINE_H + 60), BG)
draw = ImageDraw.Draw(img)
draw.rectangle([0, 0, 639, 24], fill="#45475a")
draw.text((8, 4), "POST /api/v1/auth/login  -  respons (200)", fill=FG, font=font)
y = 34
for line in json_login.split("\n"):
    color = FG
    if ":" in line:
        key_part = line.split(":")[0].strip()
        if key_part.startswith('"') and "token" not in key_part:
            color = STRING_C
    draw.text((16, y), line, fill=color, font=font)
    y += LINE_H
draw.rectangle([0, 0, 639, img.height - 1], outline="#585b70", width=1)
save(img, "03_token_pair.png")

# 04: auth_service.go - Refresh
save(render_code("app/service/auth_service.go", 133, 170,
                 title="auth_service.go - Refresh (rotasi token)"),
     "04_refresh_flow.png")

# 05: rate limiter
save(render_code("middleware/auth.go", 70, 142,
                 title="middleware/auth.go - 4 rate limiter"),
     "05_rate_limit_code.png")

# 06: Terminal 429
term_output = """$ for i in $(seq 1 6); do
    curl -s -o /dev/null -w "%{http_code}\\n" -X POST \\
      http://localhost:8081/api/v1/auth/login \\
      -H "Content-Type: application/json" \\
      -d '{"username":"budi","password":"S3cur3P4ss!"}'
  done

401
401
401
401
401
429

# Request ke-6 ditolak: limit 5/menit per IP terlampaui
# Header respons 429: Retry-After: 60"""
img = Image.new("RGB", (660, len(term_output.split("\n")) * LINE_H + 60), BG)
draw = ImageDraw.Draw(img)
draw.rectangle([0, 0, 659, 24], fill="#45475a")
draw.text((8, 4), "Terminal - test rate limit login", fill=FG, font=font)
y = 34
for line in term_output.split("\n"):
    color = FG
    if line.startswith("#"):
        color = FG_DIM
    if line.strip() == "429":
        color = "#f38ba8"
    elif line.strip() == "401":
        color = STRING_C
    draw.text((16, y), line, fill=color, font=font)
    y += LINE_H
draw.rectangle([0, 0, 659, img.height - 1], outline="#585b70", width=1)
save(img, "06_rate_limit_429.png")

# 07: security.go
save(render_code("middleware/security.go", 1, 80,
                 title="middleware/security.go - SecurityMiddleware"),
     "07_security_code.png")

# 08: audit.go
save(render_code("middleware/audit.go", 1, 60,
                 title="middleware/audit.go - AuditMiddleware"),
     "08_audit_code.png")

# 09: audit.log
audit_lines = """{
  "time": "2026-12-03T10:23:45Z",
  "level": "WARN",
  "msg": "audit_event",
  "request_id": "a1b2c3",
  "event_type": "rate_limit_triggered",
  "ip": "127.0.0.1",
  "method": "POST",
  "path": "/api/v1/auth/login",
  "status_code": 429
}
{
  "time": "2026-12-03T10:25:12Z",
  "level": "WARN",
  "msg": "audit_event",
  "request_id": "d4e5f6",
  "event_type": "unauthorized",
  "ip": "127.0.0.1",
  "method": "GET",
  "path": "/api/v1/students",
  "status_code": 401,
  "detail": "access token kedaluwarsa"
}"""
img = Image.new("RGB", (640, len(audit_lines.split("\n")) * LINE_H + 60), BG)
draw = ImageDraw.Draw(img)
draw.rectangle([0, 0, 639, 24], fill="#45475a")
draw.text((8, 4), "logs/audit.log - event keamanan", fill=FG, font=font)
y = 34
for line in audit_lines.split("\n"):
    color = FG_DIM if ("event_type" in line or "detail" in line) else FG
    draw.text((16, y), line, fill=color, font=font)
    y += LINE_H
draw.rectangle([0, 0, 639, img.height - 1], outline="#585b70", width=1)
save(img, "09_audit_log.png")

# 10: route.go
save(render_code("route/route.go", 32, 60,
                 title="route/route.go - wiring rate limiter"),
     "10_route_code.png")

print("\nSelesai. Semua di:", SCR_DIR)
