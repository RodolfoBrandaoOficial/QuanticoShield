# qbshield (SDK Python)

```python
from qbshield import QBShield
qb = QBShield("https://meu-servidor:8766", "TOKEN", fingerprint="SHA256_DO_CERT")   # qbshield cert / qbshield token
print(qb.status())
snap = qb.scan("custom", ["/www/wwwroot"])
qb.quarantine_threats(all=True)
for f in qb.audit():
    print(f["sev"], f["module"], f["title"])
```
Só biblioteca padrão, TLS 1.3, fixação de certificado por SHA-256. Veja `docs/API.md`.
