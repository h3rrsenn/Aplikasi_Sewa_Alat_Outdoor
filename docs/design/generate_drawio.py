"""Generates erd.drawio (editable in https://app.diagrams.net) from the same table definitions as erd.svg.
Run: python3 generate_drawio.py   (writes erd.drawio next to this file)"""
import os
from xml.sax.saxutils import escape
from generate_design import T, CONCEPT

HERE = os.path.dirname(os.path.abspath(__file__))
TW, HEAD, ROW = 300, 34, 26

# (one-side table.column, many-side table.column, start arrow, end arrow, label)
RELATIONS = [
    ("users.id", "avatars.user_id", "ERmandOne", "ERzeroToOne", "0..1 foto profil"),
    ("users.id", "sessions.user_id", "ERmandOne", "ERzeroToMany", "N sesi"),
    ("users.id", "rentals.customer_id", "ERmandOne", "ERzeroToMany", "menyewa"),
    ("rentals.id", "payments.rental_id", "ERmandOne", "ERzeroToOne", "0..1 pembayaran"),
    ("rentals.id", "rental_items.rental_id", "ERmandOne", "ERoneToMany", "berisi"),
    ("gears.id", "rental_items.gear_id", "ERmandOne", "ERzeroToMany", "M:N rentals↔gears"),
    ("categories.id", "gears.category_id", "ERmandOne", "ERzeroToMany", "mengelompokkan"),
    ("gears.id", "reviews.gear_id", "ERmandOne", "ERzeroToMany", "diulas"),
    ("gears.id", "gear_images.gear_id", "ERmandOne", "ERzeroToOne", "0..1 foto alat"),
    ("users.id", "reviews.user_id", "ERmandOne", "ERzeroToMany", "menulis"),
    ("reviews.id", "review_images.review_id", "ERmandOne", "ERzeroToMany", "0..3 foto"),
]

def cid(table, col=None): return f"{table}" if col is None else f"{table}.{col}"

def build():
    cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>']
    cells.append('<mxCell id="title" value="SewaGear — Entity Relationship Diagram" style="text;html=1;fontSize=22;fontStyle=1;align=left;" vertex="1" parent="1">'
                 '<mxGeometry x="60" y="10" width="700" height="30" as="geometry"/></mxCell>')
    cells.append('<mxCell id="subtitle" value="11 tabel · warna header = concept pemilik tabel (1 tabel = 1 concept) · antar-concept hanya referensi ID" '
                 'style="text;html=1;fontSize=12;fontColor=#6B7280;align=left;" vertex="1" parent="1"><mxGeometry x="60" y="40" width="900" height="20" as="geometry"/></mxCell>')
    for name, (x, y, concept, rows) in T.items():
        color = CONCEPT[concept]
        h = HEAD + ROW * len(rows)
        head = f'&lt;b&gt;{escape(name)}&lt;/b&gt;  &lt;font style=&quot;font-size:10px&quot;&gt;concept: {escape(concept)}&lt;/font&gt;'
        cells.append(
            f'<mxCell id="{name}" value="{head}" style="swimlane;fontStyle=0;childLayout=stackLayout;horizontal=1;startSize={HEAD};horizontalStack=0;'
            f'resizeParent=1;resizeParentMax=0;resizeLast=0;collapsible=0;marginBottom=0;html=1;fillColor={color};strokeColor={color};fontColor=#FFFFFF;'
            f'fontSize=14;rounded=1;arcSize=6;swimlaneFillColor=#FFFFFF;" vertex="1" parent="1">'
            f'<mxGeometry x="{x}" y="{y + 60}" width="{TW}" height="{h}" as="geometry"/></mxCell>')
        for i, (key, col, typ) in enumerate(rows):
            style = ("text;html=1;strokeColor=none;fillColor=none;align=left;verticalAlign=middle;spacingLeft=8;spacingRight=8;overflow=hidden;"
                     "rotatable=0;points=[[0,0.5],[1,0.5]];portConstraint=eastwest;fontSize=12;" + ("fontStyle=1;" if "PK" in key else ""))
            label = (f'&lt;font color=&quot;{color}&quot; style=&quot;font-size:10px&quot;&gt;{escape(key) or "&amp;nbsp;"}&lt;/font&gt;'
                     f'&amp;nbsp;&amp;nbsp;{escape(col)}  &lt;font color=&quot;#6B7280&quot;&gt;: {escape(typ)}&lt;/font&gt;')
            cells.append(f'<mxCell id="{cid(name, col)}" value="{label}" style="{style}" vertex="1" parent="{name}">'
                         f'<mxGeometry y="{HEAD + ROW * i}" width="{TW}" height="{ROW}" as="geometry"/></mxCell>')
    for i, (src, dst, a, b, label) in enumerate(RELATIONS):
        style = (f"edgeStyle=entityRelationEdgeStyle;html=1;rounded=0;startArrow={a};endArrow={b};startFill=0;endFill=0;"
                 "startSize=12;endSize=12;strokeWidth=1.6;strokeColor=#475569;fontSize=11;fontColor=#475569;fontStyle=2;")
        cells.append(f'<mxCell id="rel{i}" value="{escape(label)}" style="{style}" edge="1" parent="1" source="{src}" target="{dst}">'
                     f'<mxGeometry relative="1" as="geometry"/></mxCell>')
    legend = ("Legenda&lt;br&gt;PK = primary key · FK = foreign key · UK = unique&lt;br&gt;"
              "rentals.status = pending | approved | rejected | picked_up | returned | cancelled&lt;br&gt;"
              "payments.method = transfer | ewallet | cash | qris · payments.status = pending | paid | refunded&lt;br&gt;"
              "rentals.pickup_time 08:00–17:00 · rentals.status_changed_at = awal batas bayar setelah approved&lt;br&gt;"
              "payments.qris_payload = string QRIS dinamis (hanya method qris)&lt;br&gt;"
              "Constraint: reviews UNIQUE (gear_id, user_id) · payments UNIQUE (rental_id) · rental_items PK (rental_id, gear_id)&lt;br&gt;"
              "review_images: maks. 3 foto per ulasan · UNIQUE (review_id, position) · ON DELETE CASCADE · JPEG/PNG/WebP ≤ 512 KiB&lt;br&gt;"
              "gear_images: 1 foto per alat (PK gear_id) · gears.image_version = 0 tanpa foto, naik tiap unggah (cache buster)")
    cells.append(f'<mxCell id="legend" value="{legend}" style="text;html=1;align=left;verticalAlign=top;whiteSpace=wrap;fontSize=12;fillColor=#FEF9C3;strokeColor=#EAB308;spacing=10;rounded=1;" vertex="1" parent="1">'
                 '<mxGeometry x="60" y="1190" width="860" height="170" as="geometry"/></mxCell>')
    legend_y = 1360
    for j, (cn, cc) in enumerate(CONCEPT.items()):
        cells.append(f'<mxCell id="lg{j}" value="{cn}" style="rounded=1;fillColor={cc};strokeColor={cc};fontColor=#FFFFFF;fontSize=11;" vertex="1" parent="1">'
                     f'<mxGeometry x="{60 + j * 110}" y="{legend_y}" width="100" height="24" as="geometry"/></mxCell>')
    return ('<mxfile host="app.diagrams.net"><diagram id="sewagear-erd" name="ERD SewaGear">'
            '<mxGraphModel dx="1400" dy="900" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" fold="1" page="1" '
            'pageScale="1" pageWidth="1800" pageHeight="1650" math="0" shadow="0"><root>' + "".join(cells) + '</root></mxGraphModel></diagram></mxfile>')

if __name__ == "__main__":
    open(os.path.join(HERE, "erd.drawio"), "w", encoding="utf-8").write(build())
    print("erd.drawio written")
