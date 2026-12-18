#!/usr/bin/env python3
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
"""Gera um disco .dmg (imagem ISO9660 + Rock Ridge: nomes longos, permissões e link para Aplicativos)
a partir do Linux, sem hdiutil. O macOS monta esse arquivo com dois cliques.
Uso:  dmg_iso.py <pasta-com-QuanticoShield.app> <LEIA-ME.txt> <saida.dmg> <rotulo>
Para o DMG "oficial" (UDZO, assinatura ad-hoc) use installers/make-macos-app.sh em um Mac (ou o job do GitHub Actions)."""
import os, sys, io
import pycdlib

def main(src, readme, out, label):
    iso = pycdlib.PyCdlib()
    iso.new(interchange_level=3, rock_ridge="1.09", vol_ident=label[:30].upper().replace(" ", "_").replace(".", "_"))
    cnt = {"d": 0, "f": 0}
    def add_tree(local, parent_iso):
        for name in sorted(os.listdir(local)):
            p = os.path.join(local, name)
            if os.path.islink(p):
                continue
            if os.path.isdir(p):
                cnt["d"] += 1
                d = (parent_iso if parent_iso != "/" else "") + "/D%05d" % cnt["d"]
                iso.add_directory(d, rr_name=name, file_mode=0o040755)
                add_tree(p, d)
            else:
                cnt["f"] += 1
                f = (parent_iso if parent_iso != "/" else "") + "/F%05d.;1" % cnt["f"]
                mode = 0o100755 if os.access(p, os.X_OK) else 0o100644
                iso.add_file(p, f, rr_name=name, file_mode=mode)
    app = os.path.join(src, "QuanticoShield.app")
    cnt["d"] += 1
    root_app = "/D%05d" % cnt["d"]
    iso.add_directory(root_app, rr_name="QuanticoShield.app", file_mode=0o040755)
    add_tree(app, root_app)
    cnt["f"] += 1
    iso.add_file(readme, "/F%05d.;1" % cnt["f"], rr_name="LEIA-ME.txt", file_mode=0o100644)
    helper = os.path.join(os.path.dirname(readme), "Autorizar QuanticoShield.command")
    if os.path.exists(helper):
        cnt["f"] += 1
        iso.add_file(helper, "/F%05d.;1" % cnt["f"], rr_name="Autorizar QuanticoShield.command", file_mode=0o100755)
    cnt["f"] += 1
    iso.add_symlink("/F%05d.;1" % cnt["f"], "Applications", "/Applications")
    iso.write(out)
    iso.close()
    # confere: reabre e lista
    chk = pycdlib.PyCdlib(); chk.open(out)
    names = [e.file_identifier() for e in chk.list_children(iso_path="/")]
    chk.close()
    print("DMG (ISO) ok:", out, "-", len(names), "itens na raiz")

if __name__ == "__main__":
    if len(sys.argv) != 5:
        sys.exit(__doc__)
    main(*sys.argv[1:])
