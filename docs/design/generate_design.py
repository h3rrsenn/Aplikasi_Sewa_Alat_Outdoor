"""Generates ERD + wireframes as SVG (importable into Figma by drag & drop).
Run: python3 generate_design.py   (outputs next to this file)"""
import os
from xml.sax.saxutils import escape

HERE = os.path.dirname(os.path.abspath(__file__))
FONT = "Inter, Arial, Helvetica, sans-serif"
INK, MUTE, LINE, BG, CARD = "#1F2937", "#6B7280", "#CBD5E1", "#F1F5F9", "#FFFFFF"
GREEN, GREENL, NAV, AMB, RED = "#25613A", "#E7F3EA", "#14351F", "#B45309", "#B91C1C"

def svg_doc(w, h, body):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}" '
            f'font-family="{FONT}">{body}</svg>')

# ======================= ERD =======================
CONCEPT = {"user": "#2F7A47", "session": "#2563EB", "category": "#D97706", "gear": "#7C3AED",
           "rental": "#0F766E", "payment": "#DB2777", "review": "#A16207"}
T = {  # name: (x, y, concept, [(key, column, type)])
 "avatars": (60, 70, "user", [("PK FK", "user_id", "bigint"), ("", "content_type", "text"), ("", "data", "bytea"), ("", "updated_at", "timestamptz")]),
 "users": (60, 340, "user", [("PK", "id", "bigint"), ("UK", "email", "text"), ("", "name", "text"), ("", "password_hash", "text"),
                              ("", "role", "text"), ("", "avatar_version", "bigint"), ("", "created_at", "timestamptz")]),
 "sessions": (60, 690, "session", [("PK", "token_hash", "text"), ("FK", "user_id", "bigint"), ("", "expires_at", "timestamptz"), ("", "created_at", "timestamptz")]),
 "payments": (520, 70, "payment", [("PK", "id", "bigint"), ("FK UK", "rental_id", "bigint"), ("", "amount", "bigint"), ("", "method", "text"),
                                    ("", "status", "text"), ("", "qris_payload", "text"), ("", "created_at", "timestamptz")]),
 "rentals": (520, 380, "rental", [("PK", "id", "bigint"), ("FK", "customer_id", "bigint"), ("", "start_date", "date"), ("", "end_date", "date"),
                                   ("", "status", "text"), ("", "total_price", "bigint"), ("", "pickup_time", "text HH:MM"),
                                   ("", "notes", "text ≤300"), ("", "status_changed_at", "timestamptz"), ("", "created_at", "timestamptz")]),
 "rental_items": (520, 740, "rental", [("PK FK", "rental_id", "bigint"), ("PK FK", "gear_id", "bigint"), ("", "gear_name", "text"),
                                        ("", "quantity", "bigint"), ("", "unit_price", "bigint")]),
 "categories": (980, 410, "category", [("PK", "id", "bigint"), ("UK", "name", "text"), ("", "description", "text")]),
 "gears": (980, 650, "gear", [("PK", "id", "bigint"), ("FK", "category_id", "bigint"), ("", "name", "text"), ("", "description", "text"),
                               ("", "daily_price", "bigint"), ("", "stock", "bigint"), ("", "active", "boolean"), ("", "created_at", "timestamptz"), ("", "image_version", "bigint")]),
 "gear_images": (1360, 650, "gear", [("PK FK", "gear_id", "bigint"), ("", "content_type", "text"), ("", "data", "bytea ≤512 KiB"), ("", "updated_at", "timestamptz")]),
 "reviews": (980, 1000, "review", [("PK", "id", "bigint"), ("FK", "gear_id", "bigint"), ("FK", "user_id", "bigint"), ("", "author_name", "text"),
                                   ("", "rating", "bigint 1..5"), ("", "comment", "text"), ("", "created_at", "timestamptz")]),

 "review_images": (980, 1330, "review", [("PK", "id", "bigint"), ("FK", "review_id", "bigint"), ("", "position", "bigint 1..3"), ("", "content_type", "text"),
                                          ("", "data", "bytea ≤512 KiB"), ("", "created_at", "timestamptz")]),
}
TW, HH, RH = 300, 44, 26

def trow(name, col):
    x, y, _, rows = T[name]
    i = [r[1] for r in rows].index(col)
    return y + HH + RH * i + RH / 2

def tbottom(name): x, y, _, rows = T[name]; return y + HH + RH * len(rows)

def erd():
    o = [f'<rect width="1700" height="1560" fill="#FFFFFF"/>',
         f'<text x="60" y="34" font-size="24" font-weight="700" fill="{INK}">SewaGear — Entity Relationship Diagram</text>',
         f'<text x="60" y="56" font-size="13" fill="{MUTE}">11 tabel · warna header = concept pemilik tabel (1 tabel = 1 concept) · antar-concept hanya referensi ID · termasuk reservasi (jam ambil, catatan), QRIS, foto ulasan &amp; foto alat</text>']
    def line(pts, label=None, lp=None, a="1", b="N", pa=None, pb=None):
        o.append(f'<polyline points="{" ".join(f"{x},{y}" for x, y in pts)}" fill="none" stroke="#475569" stroke-width="1.6"/>')
        for txt, p in ((a, pa), (b, pb)):
            if txt and p:
                o.append(f'<rect x="{p[0]-13}" y="{p[1]-10}" width="26" height="20" rx="10" fill="#fff" stroke="#475569"/>'
                         f'<text x="{p[0]}" y="{p[1]+4}" font-size="11" font-weight="700" text-anchor="middle" fill="{INK}">{txt}</text>')
        if label and lp:
            o.append(f'<text x="{lp[0]}" y="{lp[1]}" font-size="11" font-style="italic" fill="{MUTE}" text-anchor="middle">{label}</text>')
    r = lambda n: T[n][0] + TW
    # users 1—0..1 avatars ; users 1—N sessions
    line([(210, tbottom("avatars")), (210, T["users"][1])], "user_id", (255, 300), "0..1", "1", (210, tbottom("avatars") + 20), (210, T["users"][1] - 18))
    line([(210, tbottom("users")), (210, T["sessions"][1])], "user_id", (252, 664), "1", "N", (210, tbottom("users") + 18), (210, T["sessions"][1] - 18))
    # users 1—N rentals (customer_id)
    y = trow("rentals", "customer_id")
    line([(r("users"), y), (T["rentals"][0], y)], "customer_id", (440, y - 8), "1", "N", (r("users") + 22, y), (T["rentals"][0] - 22, y))
    # rentals 1—0..1 payments ; rentals 1—N rental_items
    line([(670, tbottom("payments")), (670, T["rentals"][1])], "rental_id", (712, 342), "0..1", "1", (670, tbottom("payments") + 20), (670, T["rentals"][1] - 18))
    line([(670, tbottom("rentals")), (670, T["rental_items"][1])], "rental_id", (712, 716), "1", "N", (670, tbottom("rentals") + 18), (670, T["rental_items"][1] - 18))
    # rental_items N—1 gears (many-to-many rentals<->gears)
    y = trow("rental_items", "gear_id")
    line([(r("rental_items"), y), (T["gears"][0], y)], "gear_id", (900, y - 12), "N", "1", (r("rental_items") + 18, y), (T["gears"][0] - 22, y))
    o.append(f'<text x="900" y="{y+30}" font-size="11" font-weight="700" fill="{CONCEPT["rental"]}" text-anchor="middle">M:N rentals ↔ gears</text>'
             f'<text x="900" y="{y+44}" font-size="11" fill="{MUTE}" text-anchor="middle">(lewat rental_items)</text>')
    # categories 1—N gears ; gears 1—N reviews
    line([(1130, tbottom("categories")), (1130, T["gears"][1])], "category_id", (1180, 600), "1", "N", (1130, tbottom("categories") + 18), (1130, T["gears"][1] - 18))
    line([(1130, tbottom("gears")), (1130, T["reviews"][1])], "gear_id", (1170, 972), "1", "N", (1130, tbottom("gears") + 18), (1130, T["reviews"][1] - 18))
    # gears 1—0..1 gear_images (foto alat)
    y = trow("gears", "id")
    line([(r("gears"), y), (T["gear_images"][0], y)], None, None, "1", "0..1", (r("gears") + 20, y), (T["gear_images"][0] - 24, y))
    # reviews 1—0..3 review_images (foto ulasan)
    line([(1130, tbottom("reviews")), (1130, T["review_images"][1])], "review_id", (1180, 1284), "1", "0..3", (1130, tbottom("reviews") + 18), (1130, T["review_images"][1] - 18))
    # users 1—N reviews (elbow)
    ry = trow("reviews", "user_id"); uy = T["users"][1] + HH + RH * 6 + RH / 2
    line([(T["reviews"][0], ry), (440, ry), (440, uy + 0), (r("users"), uy)], "user_id", (700, ry - 8), "N", "1", (T["reviews"][0] - 22, ry), (r("users") + 22, uy))
    for name, (x, y, concept, rows) in T.items():
        c = CONCEPT[concept]; h = HH + RH * len(rows)
        o.append(f'<g id="{name}"><rect x="{x}" y="{y}" width="{TW}" height="{h}" rx="10" fill="#fff" stroke="{c}" stroke-width="2"/>'
                 f'<path d="M{x},{y+10} a10,10 0 0 1 10,-10 h{TW-20} a10,10 0 0 1 10,10 v{HH-10} h-{TW} z" fill="{c}"/>'
                 f'<text x="{x+14}" y="{y+20}" font-size="15" font-weight="700" fill="#fff">{name}</text>'
                 f'<text x="{x+14}" y="{y+36}" font-size="11" fill="#fff" opacity="0.9">concept: {concept}</text>')
        for i, (key, col, typ) in enumerate(rows):
            ry_ = y + HH + RH * i
            if i: o.append(f'<line x1="{x}" y1="{ry_}" x2="{x+TW}" y2="{ry_}" stroke="#E2E8F0"/>')
            if key: o.append(f'<text x="{x+12}" y="{ry_+17}" font-size="10" font-weight="700" fill="{c}">{key}</text>')
            o.append(f'<text x="{x+62}" y="{ry_+17}" font-size="13" fill="{INK}" font-weight="{600 if "PK" in key else 400}">{col}</text>'
                     f'<text x="{x+TW-12}" y="{ry_+17}" font-size="12" fill="{MUTE}" text-anchor="end">{typ}</text>')
        o.append('</g>')
    lx = 520
    for i, (cn, cc) in enumerate(CONCEPT.items()):
        o.append(f'<rect x="{60+i*0}" y="{1180+i*18}" width="12" height="12" rx="3" fill="{cc}"/><text x="80" y="{1191+i*18}" font-size="12" fill="{INK}">{cn}</text>')
    o.append(f'<text x="60" y="1168" font-size="12" font-weight="700" fill="{INK}">Legenda</text>'
             f'<text x="260" y="1191" font-size="12" fill="{INK}">PK = primary key · FK = foreign key · UK = unique</text>'
             f'<text x="260" y="1209" font-size="12" fill="{INK}">1 / N / 0..1 / 0..3 = kardinalitas (satu, banyak, nol-atau-satu, nol sampai tiga)</text>'
             f'<text x="260" y="1227" font-size="12" fill="{INK}">Constraint: reviews UNIQUE (gear_id, user_id) · payments UNIQUE (rental_id) · rental_items PK (rental_id, gear_id)</text>'
             f'<text x="260" y="1245" font-size="12" fill="{INK}">Nilai: rentals.status = pending|approved|rejected|picked_up|returned|cancelled</text>'
             f'<text x="260" y="1263" font-size="12" fill="{INK}">payments.method = transfer|ewallet|cash|qris · payments.status = pending|paid|refunded</text>'
             f'<text x="260" y="1281" font-size="12" fill="{INK}">rentals.pickup_time 08:00–17:00 · rentals.status_changed_at = awal batas bayar setelah approved</text>'
             f'<text x="260" y="1299" font-size="12" fill="{INK}">payments.qris_payload = string QRIS dinamis (hanya method qris)</text>'
             f'<text x="260" y="1317" font-size="12" fill="{INK}">review_images: foto ulasan, maks. 3 per ulasan · UNIQUE (review_id, position) · ON DELETE CASCADE</text>'
             f'<text x="260" y="1335" font-size="12" fill="{INK}">JPEG/PNG/WebP ≤ 512 KiB per foto (sama seperti avatars)</text>'
             f'<text x="260" y="1353" font-size="12" fill="{INK}">gear_images: 1 foto per alat (PK gear_id) · image_version 0 = tanpa foto</text>')
    return svg_doc(1700, 1560, "".join(o))

# ======================= WIREFRAMES =======================
class F:
    def __init__(s, name, w, h, bg=BG): s.name, s.w, s.h, s.o = name, w, h, [f'<rect width="{w}" height="{h}" fill="{bg}"/>']
    def rect(s, x, y, w, h, fill=CARD, stroke=LINE, r=8, sw=1, dash=False):
        s.o.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"{" stroke-dasharray=\"6 4\"" if dash else ""}/>')
    def t(s, x, y, txt, size=14, weight=400, fill=INK, anchor="start"):
        s.o.append(f'<text x="{x}" y="{y}" font-size="{size}" font-weight="{weight}" fill="{fill}" text-anchor="{anchor}">{escape(txt)}</text>')
    def line(s, x1, y1, x2, y2, c=LINE): s.o.append(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{c}"/>')
    def btn(s, x, y, w, h, label, kind="primary"):
        fill, stroke, fg = {"primary": (GREEN, GREEN, "#fff"), "ghost": ("#fff", "#94A3B8", INK), "danger": (RED, RED, "#fff"), "amber": (AMB, AMB, "#fff")}[kind]
        s.rect(x, y, w, h, fill, stroke, 8); s.t(x + w / 2, y + h / 2 + 5, label, 14, 600, fg, "middle")
    def inp(s, x, y, w, label, val="", h=40, ph=False):
        if label: s.t(x, y + 14, label, 13, 600, "#374151")
        by = y + (22 if label else 0); s.rect(x, by, w, h, "#fff", "#94A3B8", 8)
        if val: s.t(x + 12, by + h / 2 + 5, val, 14, 400, MUTE if ph else INK)
        return by + h
    def sel(s, x, y, w, label, val, h=40):
        b = s.inp(x, y, w, label, val, h); by = b - h; s.t(x + w - 20, by + h / 2 + 5, "▾", 13, 400, MUTE, "middle"); return b
    def img(s, x, y, w, h, label="gambar alat"):
        s.rect(x, y, w, h, "#E5E7EB", "#CBD5E1", 10); s.line(x, y, x + w, y + h, "#CBD5E1"); s.line(x + w, y, x, y + h, "#CBD5E1")
        s.t(x + w / 2, y + h / 2 + 5, label, 13, 400, MUTE, "middle")
    def chip(s, x, y, label, active=False):
        w = len(label) * 8 + 32; s.rect(x, y, w, 36, GREEN if active else "#fff", GREEN if active else "#94A3B8", 8)
        s.t(x + w / 2, y + 23, label, 14, 600, "#fff" if active else INK, "middle"); return w
    def badge(s, x, y, label, fill="#FEF3C7", fg="#92400E"):
        w = len(label) * 7 + 24; s.rect(x, y, w, 26, fill, fill, 13); s.t(x + w / 2, y + 18, label, 12, 600, fg, "middle"); return w
    def note(s, x, y, w, txt):
        s.rect(x, y, w, 30 + 18 * txt.count("\n"), "#FEF9C3", "#EAB308", 6)
        for i, ln in enumerate(txt.split("\n")): s.t(x + 10, y + 20 + 18 * i, ln, 12, 500, "#713F12")
    def card(s, x, y, w, h, dash=False): s.rect(x, y, w, h, "#fff", GREEN if dash else LINE, 14, 2 if dash else 1, dash)
    def avatar(s, x, y, r, txt="BP"):
        s.o.append(f'<circle cx="{x}" cy="{y}" r="{r}" fill="#FCD34D"/>'); s.t(x, y + r * 0.3, txt, r * 0.85, 800, NAV, "middle")
    def nav(s, mode="guest", active=""):
        W = s.w; s.rect(0, 0, W, 64, NAV, NAV, 0); s.t(40, 40, "SewaGear", 22, 800, "#fff")
        x = 170
        links = ["Katalog"] + (["Keranjang (2)", "Sewa Saya"] if mode == "customer" else ["Semua Sewa", "Kelola"] if mode == "staff" else [])
        for l in links:
            s.t(x, 38, l, 14, 600 if l == active else 400, "#fff"); x += len(l) * 8 + 36
        if mode == "guest":
            s.t(W - 200, 38, "Masuk", 14, 400, "#fff"); s.btn(W - 130, 16, 90, 32, "Daftar", "amber")
        else:
            s.rect(W - 230, 12, 190, 40, NAV, "#7E9886", 20); s.avatar(W - 207, 32, 14); s.t(W - 182, 37, "Budi Pendaki" if mode == "customer" else "Petugas", 13, 400, "#fff"); s.t(W - 56, 37, "▾", 12, 400, "#fff", "middle")
    def title(s, x, y, txt): s.t(x, y, txt, 30, 800)
    def svg(s): return svg_doc(s.w, s.h, "".join(s.o))

W = 1280
def home():
    f = F("01-home-katalog", W, 1390); f.nav("customer", "Katalog")
    f.rect(80, 96, 1120, 210, GREEN, GREEN, 24); f.t(120, 160, "Sewa alat outdoor, tanpa ribet.", 38, 800, "#fff")
    f.t(120, 192, "Tenda, carrier, kompor, sleeping bag — pilih tanggal, booking, ambil, dan berangkat.", 15, 400, "#DCECDE")
    f.rect(120, 220, 560, 48, "#fff", "#fff", 8); f.t(140, 250, "Cari tenda, carrier, headlamp…", 14, 400, MUTE); f.btn(692, 220, 90, 48, "Cari", "amber")
    x = 80
    for i, c in enumerate(["Semua", "Tenda", "Carrier & Tas", "Perlengkapan Masak", "Penerangan", "Tidur"]): x += f.chip(x, 330, c, i == 0) + 10
    names = ["Tenda Dome 2 Orang", "Tenda Dome 4 Orang", "Carrier 60L", "Daypack 25L", "Kompor Portable", "Nesting Set 4 in 1", "Headlamp 300 Lumen", "Sleeping Bag Polar", "Matras Gulung"]
    for i, n in enumerate(names):
        cx, cy = 80 + (i % 3) * 382, 392 + (i // 3) * 300; f.card(cx, cy, 356, 280)
        f.img(cx + 16, cy + 16, 324, 110); f.t(cx + 16, cy + 150, "KATEGORI", 11, 700, GREEN); f.t(cx + 16, cy + 174, n, 17, 700)
        f.t(cx + 16, cy + 196, "Deskripsi singkat alat, maksimal dua baris…", 12, 400, MUTE); f.t(cx + 16, cy + 230, "Rp 45.000 / hari", 16, 700, GREEN); f.t(cx + 16, cy + 252, "Stok total: 6", 12, 400, MUTE)
    f.btn(420, 1310, 140, 40, "← Sebelumnya", "ghost"); f.t(640, 1336, "Halaman 1", 14, 400, MUTE, "middle"); f.btn(720, 1310, 140, 40, "Berikutnya →", "ghost")
    f.note(900, 1300, 300, "Pagination dari API (limit/offset)\n9 alat per halaman + search + filter\nHanya terbuka setelah masuk (tanpa sesi → /login)")
    return f

def gear():
    f = F("02-detail-alat", W, 1300); f.nav("customer", "Katalog"); f.t(80, 104, "← Kembali ke katalog", 14, 600, GREEN)
    f.img(80, 124, 700, 260); f.t(80, 430, "Tenda Dome 2 Orang", 30, 800); f.t(80, 462, "Rp 45.000 / hari", 20, 700, GREEN); f.t(80, 488, "★ 4.5 (2 ulasan)", 14, 400, MUTE)
    for i in range(3): f.rect(80, 510 + i * 22, 700 - i * 60, 10, "#E5E7EB", "#E5E7EB", 5)
    f.t(80, 610, "Ulasan", 22, 700)
    # ulasan 1: dengan 2 foto
    f.card(80, 628, 700, 140); f.t(96, 654, "Andi · ★★★★★", 14, 700); f.t(96, 676, "Tenda ringan dan kedap hujan.", 13, 400, MUTE); f.t(96, 696, "2026-11-20", 11, 400, MUTE)
    f.img(96, 708, 52, 52, "foto"); f.img(156, 708, 52, 52, "foto"); f.t(224, 740, "Klik foto → tampil besar", 11, 400, MUTE)
    # ulasan 2: tanpa foto
    f.card(80, 784, 700, 80); f.t(96, 810, "Sari · ★★★★", 14, 700); f.t(96, 832, "Bagus, resleting agak seret.", 13, 400, MUTE); f.t(96, 852, "2026-11-18", 11, 400, MUTE)
    fy = 884
    f.card(80, fy, 700, 350); f.t(100, fy + 32, "Tulis ulasan (hanya untuk alat yang pernah kamu sewa & kembalikan)", 14, 700)
    f.sel(100, fy + 48, 200, "", "5 bintang"); f.rect(100, fy + 100, 660, 80, "#fff", "#94A3B8", 8); f.t(112, fy + 124, "Bagaimana pengalamanmu?", 14, 400, MUTE)
    f.t(100, fy + 204, "Foto (opsional)", 13, 600, "#374151")
    for k in range(2):
        f.img(100 + k * 84, fy + 214, 72, 72, "foto"); f.o.append(f'<circle cx="{100 + k * 84 + 68}" cy="{fy + 218}" r="10" fill="{RED}"/>'); f.t(100 + k * 84 + 68, fy + 222, "✕", 11, 700, "#fff", "middle")
    f.rect(268, fy + 214, 72, 72, "#fff", GREEN, 10, 2, True); f.t(304, fy + 246, "+", 24, 700, GREEN, "middle"); f.t(304, fy + 270, "Tambah foto", 11, 600, GREEN, "middle")
    f.t(360, fy + 244, "Maks. 3 foto · JPG, PNG, atau WebP", 12, 400, MUTE); f.t(360, fy + 262, "≤ 512 KB per foto · pratinjau sebelum kirim", 12, 400, MUTE)
    f.btn(100, fy + 302, 140, 40, "Kirim ulasan")
    f.card(820, 124, 380, 400); f.t(844, 160, "Cek ketersediaan", 18, 700); f.inp(844, 176, 160, "Mulai", "2026-12-01"); f.inp(1020, 176, 160, "Selesai", "2026-12-03")
    f.t(844, 290, "✓ Tersedia 3 unit untuk 3 hari", 14, 600, GREEN); f.inp(844, 316, 332, "Jumlah", "1"); f.btn(844, 398, 332, 44, "Tambah ke keranjang")
    f.t(844, 470, "Ditambahkan. Lihat keranjang", 13, 600, GREEN); f.note(820, 548, 380, "Guest: tombol diganti link 'Masuk untuk menyewa'\nStaff/admin: pesan 'Hanya akun pelanggan'")
    f.note(820, 630, 380, "Ulasan boleh disertai foto (maks. 3, ≤ 512 KB)\nFoto disimpan di tabel review_images (bytea)\nFormat/ukuran divalidasi di klien & server")
    return f

def qr(f, x, y, size=208):
    """Low-fi QR placeholder: three finder squares + deterministic pseudo-random modules."""
    f.rect(x, y, size, size, "#fff", LINE, 10)
    n, pad = 21, 12; c = (size - 2 * pad) / n; seed = 7
    def finder(cx, cy):
        f.rect(x + pad + cx * c, y + pad + cy * c, 7 * c, 7 * c, INK, INK, 0)
        f.rect(x + pad + (cx + 1) * c, y + pad + (cy + 1) * c, 5 * c, 5 * c, "#fff", "#fff", 0)
        f.rect(x + pad + (cx + 2) * c, y + pad + (cy + 2) * c, 3 * c, 3 * c, INK, INK, 0)
    for i in range(n):
        for j in range(n):
            if (i < 8 and j < 8) or (i > n - 9 and j < 8) or (i < 8 and j > n - 9): continue
            seed = (seed * 1103515245 + 12345) & 0x7FFFFFFF
            if (seed >> 16) % 2: f.o.append(f'<rect x="{x + pad + i * c:.1f}" y="{y + pad + j * c:.1f}" width="{c:.1f}" height="{c:.1f}" fill="{INK}"/>')
    finder(0, 0); finder(n - 7, 0); finder(0, n - 7)

def cart():
    f = F("03-keranjang", W, 800); f.nav("customer", "Keranjang (2)"); f.title(80, 120, "Keranjang & Reservasi")
    for i, (n, p) in enumerate([("Tenda Dome 2 Orang", "Rp 45.000 / hari"), ("Matras Gulung", "Rp 10.000 / hari")]):
        f.card(80, 150 + i * 96, 700, 80); f.t(104, 184 + i * 96, n, 16, 700); f.t(104, 208 + i * 96, p, 13, 400, MUTE)
        f.rect(540, 170 + i * 96, 80, 40, "#fff", "#94A3B8", 8); f.t(580, 196 + i * 96, "1", 14, 400, INK, "middle"); f.btn(640, 170 + i * 96, 120, 40, "Hapus", "ghost")
    f.card(820, 150, 380, 600)
    f.inp(844, 168, 330, "Mulai", "2026-12-01"); f.inp(844, 238, 330, "Selesai", "2026-12-03")
    f.sel(844, 308, 330, "Jam ambil di gudang", "09:00"); f.t(844, 388, "Gudang buka 08:00–17:00 (slot 30 menit).", 12, 400, MUTE); f.t(844, 405, "Alat ditahan untuk tanggal dipilih sejak pengajuan.", 12, 400, MUTE)
    f.t(844, 442, "Catatan untuk petugas (opsional)", 13, 600, "#374151"); f.rect(844, 452, 330, 84, "#fff", "#94A3B8", 8); f.t(856, 476, "Mis. mohon siapkan rain cover", 14, 400, MUTE); f.t(1162, 556, "0/300", 12, 400, MUTE, "end")
    f.t(844, 592, "3 hari", 13, 400, MUTE); f.t(844, 628, "Estimasi: Rp 165.000", 22, 800, GREEN); f.btn(844, 648, 330, 46, "Ajukan penyewaan"); f.t(844, 722, "Harga akhir & stok diverifikasi server saat pengajuan.", 12, 400, MUTE)
    f.note(80, 360, 400, "Keranjang kosong → 'Keranjang kosong. Cari alat'\nError server tampil sebagai pesan merah\nBerhasil → pindah ke detail reservasi (SG-000012)")
    return f

def rentals():
    f = F("04-daftar-sewa", W, 760); f.nav("customer", "Sewa Saya"); f.title(80, 120, "Penyewaan Saya"); f.sel(400, 94, 220, "", "Semua status")
    for i, (id_, d, tot, b, fill, fg) in enumerate([("SG-000012", "2026-12-01 → 2026-12-03 · ambil 09:00", "Rp 165.000", "Menunggu persetujuan", "#FEF3C7", "#92400E"),
        ("SG-000009", "2026-11-20 → 2026-11-22 · ambil 10:30", "Rp 90.000", "Dikembalikan", GREENL, GREEN), ("SG-000007", "2026-11-10 → 2026-11-11 · ambil 08:00", "Rp 40.000", "Dibatalkan", "#E5E7EB", "#374151"),
        ("SG-000005", "2026-11-02 → 2026-11-04 · ambil 09:00", "Rp 120.000", "Sedang dipinjam", "#EDE9FE", "#5B21B6")]):
        y = 150 + i * 84; f.card(80, y, 1120, 68); f.t(104, y + 40, id_, 16, 800); f.t(230, y + 40, d, 14, 400, MUTE); f.t(660, y + 40, tot, 15, 700, GREEN); f.badge(1000, y + 21, b, fill, fg)
    f.btn(440, 510, 140, 40, "← Sebelumnya", "ghost"); f.t(640, 536, "Halaman 1", 14, 400, MUTE, "middle"); f.btn(700, 510, 140, 40, "Berikutnya →", "ghost")
    f.note(80, 600, 520, "Kode reservasi SG-xxxxxx dari id sewa · tiap baris = link ke detail\nStaff/admin: judul 'Semua Penyewaan' + semua pelanggan\nKosong: 'Belum ada penyewaan.'")
    return f

def rental_detail():
    f = F("05-detail-sewa", W, 880); f.nav("customer", "Sewa Saya"); f.t(280, 104, "← Daftar penyewaan", 14, 600, GREEN)
    f.card(280, 124, 720, 600); f.t(304, 168, "Reservasi SG-000012", 26, 800); f.badge(600, 146, "Disetujui", "#E0F2FE", "#075985")
    f.t(304, 200, "Tanggal sewa: ", 13, 400, MUTE); f.t(398, 200, "2026-12-01 → 2026-12-03", 13, 600); f.t(660, 200, "Jam ambil: ", 13, 400, MUTE); f.t(730, 200, "09:00", 13, 600)
    f.t(304, 222, "Catatan: ", 13, 400, MUTE); f.t(360, 222, "Mohon siapkan rain cover", 13, 400)
    for i, (n, p) in enumerate([("Tenda Dome 2 Orang × 1", "Rp 45.000 / hari"), ("Matras Gulung × 2", "Rp 20.000 / hari")]):
        f.line(304, 240 + i * 40, 976, 240 + i * 40); f.t(304, 266 + i * 40, n, 14); f.t(976, 266 + i * 40, p, 14, 400, INK, "end")
    f.line(304, 320, 976, 320); f.t(304, 358, "Total: Rp 195.000", 22, 800, GREEN)
    f.rect(304, 376, 672, 56, "#FFFBEB", "#FDE68A", 8); f.t(320, 399, "Bayar sebelum 27 Nov 2026 14.00 (5 jam 20 menit);", 13, 600, "#78350F"); f.t(320, 418, "setelah itu reservasi dibatalkan otomatis dan alat dilepas.", 13, 400, "#78350F")
    f.t(304, 466, "Aksi — Pelanggan (pemilik, status Disetujui & belum bayar):", 12, 700, MUTE); f.sel(304, 474, 190, "", "QRIS"); f.btn(510, 496, 190, 40, "Bayar dengan QRIS"); f.btn(714, 496, 120, 40, "Batalkan", "ghost")
    f.t(304, 574, "Aksi — Staff/Admin (sesuai status):", 12, 700, MUTE)
    for l, k, w, bx, by in [("Setujui", "primary", 100, 304, 584), ("Tolak", "danger", 90, 416, 584), ("Batalkan", "ghost", 110, 518, 584),
                            ("Konfirmasi pembayaran QRIS", "primary", 250, 304, 636), ("Serahkan alat", "primary", 140, 566, 636), ("Terima pengembalian", "primary", 200, 718, 636)]:
        f.btn(bx, by, w, 40, l, k)
    f.note(280, 750, 720, "Alur status: pending → approved → (bayar) → picked_up → returned   |   pending/approved → cancelled   |   pending → rejected\nTombol tampil sesuai role & status; otorisasi tetap dicek di API Go. Metode bayar: Transfer / E-wallet / Tunai / QRIS.\nSetelah dibayar banner batas bayar hilang; muncul 'Pembayaran: paid via qris'.")
    return f

def qris_payment():
    f = F("16-pembayaran-qris", W, 780); f.nav("customer", "Sewa Saya"); f.t(80, 104, "Pembayaran QRIS — tampilan pelanggan (kiri) dan staff (kanan)", 14, 700, MUTE)
    f.card(80, 124, 640, 520); f.t(104, 168, "Reservasi SG-000012", 24, 800); f.badge(400, 148, "Disetujui", "#E0F2FE", "#075985")
    f.t(104, 198, "2026-12-01 → 2026-12-03 · ambil 09:00 · Total Rp 195.000", 13, 400, MUTE)
    f.rect(104, 214, 592, 34, GREENL, GREENL, 8); f.t(120, 236, "Pembayaran: pending via qris", 13, 600, GREEN)
    f.rect(104, 264, 592, 270, GREENL, "#CFE5D4", 12); f.t(124, 296, "Scan QRIS untuk membayar", 17, 800, NAV); qr(f, 124, 312, 208)
    for i, ln in enumerate(["1. Buka e-wallet / mobile banking.", "2. Pilih bayar/scan QRIS, scan kode ini.", "3. Pastikan nominal Rp 195.000 terisi,", "    lalu konfirmasi pembayaran.", "4. Petugas memverifikasi; halaman ini", "    diperbarui otomatis tiap 10 detik."]):
        f.t(352, 340 + i * 24, ln, 13, 400, "#374151")
    f.btn(104, 558, 120, 40, "Batalkan", "ghost"); f.t(240, 584, "QR dibuat dari qris_payload (nominal = total sewa)", 12, 400, MUTE)
    f.card(760, 124, 440, 300); f.t(784, 164, "Tampilan staff / admin", 18, 800); f.badge(784, 176, "Disetujui", "#E0F2FE", "#075985")
    f.t(784, 236, "Pelanggan memilih QRIS. Konfirmasi setelah", 13, 400, "#374151"); f.t(784, 255, "dana Rp 195.000 masuk ke rekening QRIS toko.", 13, 400, "#374151")
    f.btn(784, 282, 260, 42, "Konfirmasi pembayaran QRIS"); f.btn(784, 336, 140, 42, "Serahkan alat", "ghost"); f.t(940, 362, "aktif setelah status paid", 12, 400, MUTE)
    f.note(760, 450, 440, "Alur: pelanggan pilih QRIS → payments(method=qris,\nstatus=pending, qris_payload) → QR dinamis → staff\nkonfirmasi → status paid → staff serahkan alat")
    f.note(760, 520, 440, "Approved tapi tak dibayar melewati batas bayar →\ndibatalkan otomatis (job tiap 5 menit), stok dilepas\nKonfirmasi otomatis butuh payment provider (belum ada)")
    f.note(80, 668, 640, "Polling: saat QRIS pending, halaman refresh tiap 10 detik\nQR hanya tampil untuk pemilik reservasi (bukan staff)")
    return f

def brand(f, cx, y):
    """Logo panel shown above the login/register card (dark green, white 'Sewa' + yellow 'Gear')."""
    f.rect(cx - 220, y, 440, 130, NAV, NAV, 16)
    f.t(cx, y + 52, "⛺", 40, 400, "#fff", "middle")
    f.o.append(f'<text x="{cx}" y="{y+92}" font-size="32" font-weight="800" text-anchor="middle" fill="#fff">Sewa<tspan fill="#FFD230">Gear</tspan></text>')
    f.t(cx, y + 114, "Sewa alat outdoor, tanpa ribet.", 13, 400, "#DCECDE", "middle")

def auth(kind):
    login = kind == "login"
    f = F("06-login" if login else "07-register", W, 820 if login else 760)  # tanpa bilah atas
    brand(f, 640, 60)
    top = 220; f.card(420, top, 440, 450 if login else 440); f.t(444, top + 46, "Masuk" if login else "Daftar", 26, 800)
    y = top + 66
    if login: f.rect(444, y, 392, 38, "#FEE2E2", "#FEE2E2", 8); f.t(458, y + 24, "Sesi kamu telah berakhir. Silakan masuk lagi.", 12, 600, RED); y += 50
    if login: f.rect(444, y, 392, 38, GREENL, GREENL, 8); f.t(458, y + 24, "Email berhasil diganti. Silakan masuk kembali dengan email baru.", 12, 600, GREEN); y += 50
    if not login: y = f.inp(444, y, 392, "Nama", "Nama lengkap", ph=True) + 18
    y = f.inp(444, y, 392, "Email", "nama@email.com", ph=True) + 18
    y = f.inp(444, y, 392, "Password" if login else "Password (min. 8 karakter)", "••••••••") + 22
    f.btn(444, y, 392, 46, "Masuk" if login else "Buat akun"); f.t(444, y + 76, "Belum punya akun? Daftar" if login else "Sudah punya akun? Masuk", 13, 600, GREEN)
    if login: f.note(890, 130, 370, "Halaman awal aplikasi. Tidak ada bilah atas:\nlogo di atas form, tombol Masuk/Daftar di pojok dihapus\nValidasi Zod di klien + validator di server\nError API tampil di atas form (role=alert)\nBanner merah (?expired=1) dan hijau (?email_changed=1)\nadalah dua state terpisah")
    else: f.note(890, 130, 370, "Tanpa bilah atas, logo di atas form\nValidasi Zod di klien + validator di server\nEmail yang sudah terdaftar → 409 (tampil di atas form)")
    f.note(890, 270, 370, "Berhasil masuk / daftar → katalog (/)\nSudah punya sesi lalu buka halaman ini → katalog")
    return f

def entry_flow():
    f = F("17-alur-masuk", W, 680)
    f.title(80, 80, "Alur masuk aplikasi")
    f.t(80, 110, "Pengguna tanpa sesi hanya bisa melihat Masuk dan Daftar; semua halaman lain dialihkan ke /login.", 14, 400, MUTE)
    def box(x, y, w, h, title, sub, fill="#fff", stroke=GREEN):
        f.rect(x, y, w, h, fill, stroke, 12, 2); f.t(x + w / 2, y + 34, title, 16, 700, INK, "middle"); f.t(x + w / 2, y + 58, sub, 12, 400, MUTE, "middle")
    def arrow(x1, y1, x2, y2, label="", dy=-8):
        f.line(x1, y1, x2, y2, "#475569")
        ax, ay = (-8 if x2 > x1 else 8 if x2 < x1 else 0), (-8 if y2 > y1 else 8 if y2 < y1 else 0)
        f.o.append(f'<polygon points="{x2},{y2} {x2+ax-(4 if ay else 0)},{y2+ay-(4 if ax else 0)} {x2+ax+(4 if ay else 0)},{y2+ay+(4 if ax else 0)}" fill="#475569"/>')
        if label: f.t((x1 + x2) / 2, (y1 + y2) / 2 + dy, label, 12, 600, "#475569", "middle")
    box(80, 180, 200, 80, "Buka aplikasi", "/ atau halaman mana pun", "#F8FAFC", "#94A3B8")
    box(380, 180, 200, 80, "06 Login", "/login", GREENL)
    box(380, 360, 200, 80, "07 Register", "/register", GREENL)
    box(700, 270, 220, 80, "01 Katalog alat", "/ (hanya setelah masuk)", "#fff", GREEN)
    box(1000, 270, 200, 80, "Halaman lain", "keranjang · sewa · profil", "#fff", GREEN)
    arrow(280, 220, 380, 220, "tanpa sesi")
    arrow(480, 260, 480, 360, "Daftar", 18)
    arrow(580, 220, 700, 290, "Masuk berhasil", -10)
    arrow(580, 400, 700, 330, "Daftar berhasil", 20)
    arrow(920, 310, 1000, 310)
    box(700, 470, 220, 80, "Keluar (logout)", "menu avatar → Keluar", "#FEF3C7", "#EAB308")
    box(1000, 470, 200, 80, "Sesi habis (401)", "/login?expired=1", "#FEE2E2", "#EF4444")
    arrow(810, 350, 810, 470); f.t(822, 420, "dari katalog", 12, 600, "#475569")
    f.line(700, 510, 340, 510, "#475569"); f.line(340, 510, 340, 240, "#475569"); arrow(340, 240, 380, 240)
    f.t(520, 502, "Keluar → kembali ke /login", 12, 600, "#475569", "middle")
    f.t(1100, 570, "request 401 → otomatis ke /login", 12, 600, "#EF4444", "middle")
    f.note(80, 590, 760, "Guard di klien: components/AuthGate.tsx (hanya mengatur tampilan); hak akses sebenarnya dicek API di setiap request\nBilah atas (Katalog, Keranjang, Sewa Saya, Kelola, menu avatar) hanya tampil setelah masuk")
    return f

def profile():
    f = F("08-profil", W, 1450); f.nav("customer"); f.title(280, 120, "Profil")
    f.card(280, 144, 720, 190); f.t(304, 180, "Foto profil", 20, 700); f.avatar(352, 262, 48); f.btn(430, 232, 130, 40, "Ganti foto"); f.btn(572, 232, 130, 40, "Hapus foto", "ghost")
    f.t(430, 300, "JPG, PNG, atau WebP. Dipotong persegi & dikecilkan otomatis.", 12, 400, MUTE)
    f.card(280, 354, 720, 230); f.t(304, 390, "Informasi akun", 20, 700); f.t(304, 418, "Role: customer      Bergabung: 2026-11-24", 13, 400, MUTE); f.inp(304, 436, 672, "Nama", "Budi Pendaki"); f.btn(304, 520, 140, 40, "Simpan nama")
    f.card(280, 604, 720, 290); f.t(304, 640, "Ganti email", 20, 700); f.inp(304, 656, 672, "Email", "budi@sewagear.id"); f.inp(304, 728, 672, "Konfirmasi dengan password", "••••••••"); f.btn(304, 818, 140, 40, "Simpan email"); f.t(304, 878, "Setelah email diganti, kamu keluar dari semua perangkat dan masuk kembali.", 12, 400, MUTE)
    f.card(280, 914, 720, 400); f.t(304, 950, "Ganti password", 20, 700); f.inp(304, 966, 672, "Password saat ini", "••••••••"); f.inp(304, 1038, 672, "Password baru (min. 8 karakter)", "••••••••")
    f.inp(304, 1110, 672, "Ulangi password baru", "••••••••"); f.btn(304, 1198, 150, 40, "Simpan password"); f.t(304, 1266, "Setelah password diganti, semua perangkat lain akan keluar otomatis.", 12, 400, MUTE)
    f.note(280, 1340, 720, "Ganti email & password wajib konfirmasi password saat ini (400 jika salah)\nGanti email berhasil → semua sesi ditutup & cookie dihapus → ke /login dengan email baru terisi\nFoto disimpan di tabel avatars (PostgreSQL); tanpa foto → inisial nama")
    return f

def admin_nav(f, active):
    x = 80
    for l in ["Alat", "Kategori", "Pengguna"]: x += f.chip(x, 140, l, l == active) + 10

def admin_gears():
    f = F("09-admin-alat", W, 1290); f.nav("staff", "Kelola"); f.title(80, 120, "Kelola SewaGear"); admin_nav(f, "Alat")
    f.card(80, 196, 1120, 400, True); f.t(104, 230, "Edit alat: Tenda Dome 2 Orang", 20, 700); f.t(980, 230, "(muncul saat klik Edit)", 12, 400, GREEN)
    f.inp(104, 246, 520, "Nama alat", "Tenda Dome 2 Orang"); f.sel(656, 246, 520, "Kategori alat", "Tenda"); f.inp(104, 318, 520, "Harga per hari (Rp)", "45000"); f.inp(656, 318, 520, "Stok", "6")
    # foto alat: 1 foto per alat, langsung tersimpan saat dipilih
    f.img(104, 408, 160, 112, "foto alat saat ini"); f.t(284, 424, "Foto alat", 13, 700, "#374151")
    f.btn(284, 436, 130, 38, "Ganti foto", "ghost"); f.btn(426, 436, 130, 38, "Hapus foto", "ghost")
    f.t(284, 496, "JPG, PNG, atau WebP; otomatis diperkecil (maks. 512 KiB).", 12, 400, MUTE); f.t(284, 514, "Foto langsung tersimpan tanpa menekan “Simpan perubahan”.", 12, 400, MUTE)
    f.btn(104, 538, 170, 40, "Simpan perubahan"); f.btn(288, 538, 100, 40, "Batal", "ghost")
    f.note(640, 408, 500, "Belum ada foto: tombol 'Unggah foto', katalog menampilkan ikon ⛺\nSetelah unggah: pratinjau, 'Ganti foto' dan 'Hapus foto'\nStaff dan admin bisa mengubah foto alat aktif")
    dy = 130
    f.t(80, 510 + dy, "Tambah alat", 20, 700); f.card(80, 526 + dy, 1120, 150)
    f.sel(100, 544 + dy, 300, "", "Pilih kategori"); f.inp(420, 544 + dy, 400, "", "Nama alat", ph=True); f.inp(840, 544 + dy, 160, "", "Harga/hari", ph=True); f.inp(1020, 544 + dy, 160, "", "Stok", ph=True)
    f.inp(100, 620 + dy, 900, "", "Deskripsi", h=40, ph=True); f.btn(1020, 642 + dy, 160, 40, "Tambah alat")
    f.t(80, 740 + dy, "Daftar alat", 20, 700); x = 220
    for i, l in enumerate(["Aktif", "Diarsipkan", "Semua"]): x += f.chip(x, 712 + dy, l, i == 0) + 8
    f.rect(80, 764 + dy, 1120, 44, "#E2E8F0", "#E2E8F0", 8)
    for tx, l in [(100, "Foto"), (190, "Nama"), (470, "Kategori"), (630, "Harga/hari"), (780, "Stok"), (860, "Status"), (1010, "Aksi")]: f.t(tx, 792 + dy, l, 13, 700, "#475569")
    rows = [("Tenda Dome 2 Orang", "Tenda", "Rp 45.000", "6", True, True), ("Carrier 60L", "Carrier & Tas", "Rp 40.000", "8", True, True), ("Headlamp 300 Lumen", "Penerangan", "Rp 15.000", "12", True, False), ("Tenda Lama", "Tenda", "Rp 30.000", "2", False, False)]
    for i, (n, c, p, s, act, photo) in enumerate(rows):
        y = 816 + dy + i * 64; f.rect(80, y, 1120, 56, "#fff" if act else "#F3F4F6", LINE, 8)
        if photo: f.img(98, y + 8, 64, 40, "")
        else: f.rect(98, y + 8, 64, 40, "#E7F3EA", "#E7F3EA", 8); f.t(130, y + 36, "⛺", 20, 400, INK, "middle")
        f.t(190, y + 34, n, 14, 600, INK if act else MUTE); f.t(470, y + 34, c, 14, 400, MUTE); f.t(630, y + 34, p, 14); f.t(780, y + 34, s, 14)
        f.badge(860, y + 15, "Aktif" if act else "Diarsipkan", GREENL if act else "#E5E7EB", GREEN if act else "#374151")
        if act: f.t(1010, y + 34, "Edit", 14, 700, GREEN); f.t(1070, y + 34, "Arsipkan", 14, 600, RED)
    f.note(80, 1226, 700, "Kolom Foto: thumbnail jika ada foto, ikon ⛺ jika belum")
    return f

def admin_categories():
    f = F("10-admin-kategori", W, 700); f.nav("staff", "Kelola"); f.title(80, 120, "Kelola Kategori"); admin_nav(f, "Kategori")
    f.inp(80, 200, 400, "", "Kategori baru", ph=True); f.btn(492, 222, 100, 40, "Tambah")
    for i, c in enumerate(["Tenda", "Carrier & Tas", "Perlengkapan Masak", "Penerangan", "Tidur"]):
        cx, cy = 80 + (i % 2) * 560, 300 + (i // 2) * 76; f.card(cx, cy, 540, 60); f.t(cx + 20, cy + 36, c, 15, 600); f.t(cx + 520, cy + 36, "Hapus", 13, 600, RED, "end")
    f.note(80, 560, 560, "Hapus hanya admin. Gagal (409) bila kategori masih dipakai alat.")
    return f

def admin_users():
    f = F("11-admin-pengguna", W, 640); f.nav("staff", "Kelola"); f.title(80, 120, "Daftar Pengguna"); admin_nav(f, "Pengguna")
    f.rect(80, 200, 1120, 44, "#E2E8F0", "#E2E8F0", 8)
    for tx, l in [(100, "Nama"), (520, "Email"), (980, "Role")]: f.t(tx, 228, l, 13, 700, "#475569")
    for i, (n, e, r) in enumerate([("Admin SewaGear", "admin@sewagear.id", "admin"), ("Petugas Gudang", "staff@sewagear.id", "staff"), ("Budi Pendaki", "budi@sewagear.id", "customer")]):
        y = 252 + i * 64; f.rect(80, y, 1120, 56, "#fff", LINE, 8); f.t(100, y + 34, n, 14, 600); f.t(520, y + 34, e, 14, 400, MUTE); f.t(980, y + 34, r, 14, 400)
    f.note(80, 470, 620, "Halaman khusus admin, hanya baca. Role diubah manual di database.")
    return f

def menu_state():
    f = F("12-menu-avatar", W, 460); f.nav("customer"); f.card(1024, 70, 232, 270); f.t(1044, 104, "Budi Pendaki", 15, 700); f.t(1044, 124, "budi@sewagear.id", 12, 400, MUTE); f.badge(1044, 134, "customer", GREENL, GREEN)
    f.line(1034, 176, 1246, 176)
    for i, l in enumerate(["Profil saya", "Sewa saya"]): f.t(1044, 204 + i * 36, l, 14)
    f.line(1034, 268, 1246, 268); f.t(1044, 300, "Keluar", 14, 600, RED)
    f.note(80, 120, 600, "Klik avatar (inisial / foto) → dropdown akun\nStaff/admin: ada tambahan menu 'Kelola alat'\nTutup: klik di luar atau tekan Esc · bisa diakses dengan keyboard")
    return f

def states():
    f = F("13-state-data", W, 520); f.t(60, 56, "State tampilan data (berlaku di semua halaman)", 24, 800)
    for i, (title, kind) in enumerate([("Memuat", "load"), ("Kosong", "empty"), ("Error", "err"), ("Sesi berakhir (401)", "401")]):
        x = 60 + i * 300; f.card(x, 90, 280, 260); f.t(x + 20, 124, title, 16, 700)
        if kind == "load":
            for j in range(3): f.rect(x + 20, 148 + j * 56, 240, 44, "#E5E7EB", "#E5E7EB", 8)
        if kind == "empty": f.t(x + 140, 220, "Belum ada penyewaan.", 14, 400, MUTE, "middle"); f.btn(x + 70, 250, 140, 40, "Cari alat")
        if kind == "err": f.rect(x + 20, 148, 240, 60, "#FEE2E2", "#FEE2E2", 8); f.t(x + 32, 183, "Gagal memuat: pesan dari API", 12, 600, RED); f.btn(x + 70, 240, 140, 40, "Coba lagi", "ghost")
        if kind == "401": f.t(x + 20, 160, "Request → 401", 13, 600, MUTE); f.t(x + 20, 190, "↓ redirect otomatis", 13, 400, MUTE); f.rect(x + 20, 210, 240, 50, "#FEE2E2", "#FEE2E2", 8); f.t(x + 32, 240, "/login — Sesi kamu telah berakhir", 12, 600, RED)
    f.note(60, 390, 700, "Memuat: role=status, skeleton · Kosong: teks + CTA · Error: role=alert\nSesi habis: api() mengalihkan ke /login?expired=1")
    return f

def mobile_home():
    f = F("14-mobile-katalog", 390, 1260); f.rect(0, 0, 390, 96, NAV, NAV, 0); f.t(20, 36, "SewaGear", 20, 800, "#fff"); f.avatar(350, 28, 16)
    f.t(20, 76, "Katalog", 13, 400, "#fff"); f.t(100, 76, "Keranjang (2)", 13, 400, "#fff"); f.t(220, 76, "Sewa Saya", 13, 400, "#fff")
    f.rect(16, 112, 358, 170, GREEN, GREEN, 18); f.t(32, 156, "Sewa alat outdoor,", 22, 800, "#fff"); f.t(32, 184, "tanpa ribet.", 22, 800, "#fff"); f.rect(32, 206, 230, 44, "#fff", "#fff", 8); f.t(46, 233, "Cari alat…", 13, 400, MUTE); f.btn(270, 206, 90, 44, "Cari", "amber")
    x = 16
    for i, c in enumerate(["Semua", "Tenda", "Carrier"]): x += f.chip(x, 300, c, i == 0) + 8
    for i, n in enumerate(["Tenda Dome 2 Orang", "Carrier 60L"]):
        y = 356 + i * 330; f.card(16, y, 358, 310); f.img(32, y + 16, 326, 130); f.t(32, y + 174, "TENDA", 11, 700, GREEN); f.t(32, y + 198, n, 17, 700); f.t(32, y + 222, "Deskripsi singkat…", 12, 400, MUTE); f.t(32, y + 256, "Rp 45.000 / hari", 16, 700, GREEN)
    f.btn(16, 1030, 160, 40, "← Sebelumnya", "ghost"); f.btn(214, 1030, 160, 40, "Berikutnya →", "ghost"); f.note(16, 1100, 358, "Grid 1 kolom di mobile, 2 di tablet, 3 di desktop")
    return f

def mobile_gear():
    f = F("15-mobile-detail-alat", 390, 1060); f.rect(0, 0, 390, 64, NAV, NAV, 0); f.t(20, 40, "SewaGear", 20, 800, "#fff"); f.avatar(350, 32, 16)
    f.img(16, 84, 358, 190); f.t(16, 314, "Tenda Dome 2 Orang", 24, 800); f.t(16, 344, "Rp 45.000 / hari", 18, 700, GREEN); f.t(16, 370, "★ 4.5 (2 ulasan)", 13, 400, MUTE)
    f.card(16, 396, 358, 330); f.t(36, 430, "Cek ketersediaan", 17, 700); f.inp(36, 444, 150, "Mulai", "2026-12-01"); f.inp(204, 444, 150, "Selesai", "2026-12-03"); f.t(36, 556, "✓ Tersedia 3 unit untuk 3 hari", 13, 600, GREEN)
    f.inp(36, 580, 318, "Jumlah", "1"); f.btn(36, 662, 318, 44, "Tambah ke keranjang")
    f.t(16, 770, "Ulasan", 20, 700); f.card(16, 786, 358, 150); f.t(32, 812, "Andi · ★★★★★", 14, 700); f.t(32, 834, "Tenda ringan dan kedap hujan.", 12, 400, MUTE); f.img(32, 852, 64, 64, "foto"); f.img(104, 852, 64, 64, "foto")
    return f

FRAMES = [home, gear, cart, rentals, rental_detail, lambda: auth("login"), lambda: auth("register"), profile, admin_gears, admin_categories, admin_users, menu_state, states, mobile_home, mobile_gear, qris_payment, entry_flow]

def main():
    os.makedirs(os.path.join(HERE, "wireframes"), exist_ok=True)
    open(os.path.join(HERE, "erd.svg"), "w").write(erd())
    frames = [fn() for fn in FRAMES]
    for f in frames: open(os.path.join(HERE, "wireframes", f"{f.name}.svg"), "w").write(f.svg())
    # one board with every screen (import once into Figma)
    gap, cols, x, y, rowh, body, maxx = 140, 3, 0, 120, 0, [], 0
    body.append(f'<text x="0" y="60" font-size="44" font-weight="800" fill="{INK}">SewaGear — Wireframe (low-fi, 1280px desktop + 390px mobile)</text>')
    for i, f in enumerate(frames):
        if i and i % cols == 0: x, y, rowh = 0, y + rowh + gap + 40, 0
        body.append(f'<text x="{x}" y="{y-16}" font-size="26" font-weight="700" fill="{INK}">{f.name}</text>'
                    f'<g id="{f.name}" transform="translate({x},{y})"><rect width="{f.w}" height="{f.h}" fill="#fff" stroke="#94A3B8"/>{"".join(f.o)}</g>')
        x += f.w + gap; rowh = max(rowh, f.h); maxx = max(maxx, x)
    open(os.path.join(HERE, "wireframes-board.svg"), "w").write(svg_doc(maxx, y + rowh + 80, "".join(body)))
    print(len(frames), "frames")

if __name__ == "__main__":
    main()
