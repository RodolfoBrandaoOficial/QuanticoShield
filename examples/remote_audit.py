#!/usr/bin/env python3
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
"""Audita vários servidores QuanticoShield e imprime só os críticos. Uso: QB_TOKEN=... python3 remote_audit.py host:8766:FINGERPRINT ..."""
import os, sys
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "sdk", "python"))
from qbshield import QBShield

for spec in sys.argv[1:]:
    host, port, fp = spec.split(":")
    qb = QBShield(f"https://{host}:{port}", os.environ["QB_TOKEN"], fingerprint=fp)
    crit = [f for f in qb.audit() if f["sev"] == "CRIT"]
    print(f"== {host}: {len(crit)} crítico(s)")
    for f in crit:
        print("  ", f["module"], f["title"])
