#!/usr/bin/env python3
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Gera os recursos de ícone do Windows (.syso) que o `go build` liga ao .exe, sem ferramentas externas.
# Uso: python3 installers/make_winres.py   (lê installers/icons/QuanticoShield.ico)
import struct, os, sys
R = os.path.dirname(os.path.abspath(__file__)); OUT = os.path.join(os.path.dirname(R), "cmd", "qbshield")
ico = open(os.path.join(R, "icons", "QuanticoShield.ico"), "rb").read()
_, typ, n = struct.unpack("<HHH", ico[:6]); assert typ == 1
imgs = []
for i in range(n):
    w, h, cc, _, pl, bc, size, off = struct.unpack("<BBBBHHII", ico[6 + 16 * i: 22 + 16 * i])
    imgs.append((w, h, cc, pl, bc, ico[off:off + size]))

def build(machine, reltype):
    # ---- árvore de recursos: raiz -> tipo (3 ICON, 14 GROUP_ICON) -> id -> idioma -> dados
    grp = struct.pack("<HHH", 0, 1, n) + b"".join(struct.pack("<BBBBHHIH", w, h, cc, 0, pl, bc or 32, len(d), i + 1) for i, (w, h, cc, pl, bc, d) in enumerate(imgs))
    items = [(3, i + 1, d) for i, (_, _, _, _, _, d) in enumerate(imgs)] + [(14, 1, grp)]
    types = sorted({t for t, _, _ in items})
    def dirhdr(nid): return struct.pack("<IIHHHH", 0, 0, 0, 0, 0, nid)
    # layout: raiz | dir de cada tipo | dir de cada id | dir de cada idioma | data entries | dados
    off = 16 + 8 * len(types)
    type_dir_off = {}
    for t in types:
        type_dir_off[t] = off; off += 16 + 8 * sum(1 for x in items if x[0] == t)
    id_dir_off = {}
    for (t, i, _) in items: id_dir_off[(t, i)] = off; off += 16 + 8
    de_off = {}
    for (t, i, _) in items: de_off[(t, i)] = off; off += 16
    data_off = {}
    for (t, i, d) in items:
        off = (off + 3) & ~3; data_off[(t, i)] = off; off += len(d)
    buf = bytearray(off + 4)
    def put(o, b): buf[o:o + len(b)] = b
    put(0, dirhdr(len(types)))
    for k, t in enumerate(types): put(16 + 8 * k, struct.pack("<II", t, 0x80000000 | type_dir_off[t]))
    relocs = []
    for t in types:
        ids = sorted(i for (tt, i, _) in items if tt == t)
        put(type_dir_off[t], dirhdr(len(ids)))
        for k, i in enumerate(ids): put(type_dir_off[t] + 16 + 8 * k, struct.pack("<II", i, 0x80000000 | id_dir_off[(t, i)]))
    for (t, i, d) in items:
        put(id_dir_off[(t, i)], dirhdr(1))
        put(id_dir_off[(t, i)] + 16, struct.pack("<II", 0x0416, de_off[(t, i)]))  # idioma pt-BR
        put(de_off[(t, i)], struct.pack("<IIII", data_off[(t, i)], len(d), 0, 0))
        relocs.append(de_off[(t, i)])  # o campo OffsetToData precisa virar RVA
        put(data_off[(t, i)], d)
    raw = bytes(buf)
    # ---- COFF
    nreloc = len(relocs); ptr_raw = 20 + 40
    ptr_rel = ptr_raw + len(raw); ptr_sym = ptr_rel + 10 * nreloc
    hdr = struct.pack("<HHIIIHH", machine, 1, 0, ptr_sym, 1, 0, 0)
    sec = struct.pack("<8sIIIIIIHHI", b".rsrc\0\0\0", 0, 0, len(raw), ptr_raw, ptr_rel, 0, nreloc, 0, 0x40000040)
    rel = b"".join(struct.pack("<IIH", r, 0, reltype) for r in relocs)
    sym = struct.pack("<8sIhHBB", b".rsrc\0\0\0", 0, 1, 0, 3, 0)
    return hdr + sec + raw + rel + sym + struct.pack("<I", 4)

for arch, mach, rel in (("amd64", 0x8664, 3), ("386", 0x014c, 7), ("arm64", 0xAA64, 2)):
    p = os.path.join(OUT, f"rsrc_windows_{arch}.syso"); open(p, "wb").write(build(mach, rel)); print(p)
