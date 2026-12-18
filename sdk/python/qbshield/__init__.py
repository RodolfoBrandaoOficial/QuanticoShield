# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
"""SDK Python do QuanticoShield — gerencia um servidor remoto (HTTPS + token). Só biblioteca padrão.

    from qbshield import QBShield
    qb = QBShield("https://servidor:8766", token, fingerprint="<sha256 do certificado>")
    print(qb.status()["realtime"])
    snap = qb.scan("quick", wait=True)
    for t in snap["threats"]:
        print(t["severity"], t["path"], t["name"])
"""
from __future__ import annotations

import hashlib
import json
import socket
import ssl
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, List, Optional

__all__ = ["QBShield", "QBShieldError"]
__version__ = "1.0.2"


class QBShieldError(Exception):
    def __init__(self, status: int, message: str):
        super().__init__(f"HTTP {status}: {message}")
        self.status, self.message = status, message


class QBShield:
    def __init__(self, base_url: str, token: str, fingerprint: Optional[str] = None,
                 cafile: Optional[str] = None, timeout: float = 1800):
        u = urllib.parse.urlparse(base_url)
        if u.scheme not in ("https", "http") or not u.hostname:
            raise ValueError("base_url inválida")
        if not token:
            raise ValueError("token obrigatório")
        self.base, self.token, self.timeout = base_url.rstrip("/"), token, timeout
        self.fp = fingerprint.lower().replace(":", "").replace(" ", "") if fingerprint else None
        if self.fp and len(self.fp) != 64:
            raise ValueError("fingerprint deve ser SHA-256 em hex")
        self._host, self._port = u.hostname, u.port or (443 if u.scheme == "https" else 80)
        self._ctx = None
        if u.scheme == "https":
            ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
            ctx.minimum_version = ssl.TLSVersion.TLSv1_3
            if self.fp:  # fixação do certificado (autoassinado)
                ctx.check_hostname = False
                ctx.verify_mode = ssl.CERT_NONE
            else:
                ctx.load_default_certs()
                if cafile:
                    ctx.load_verify_locations(cafile)
            self._ctx = ctx
        self._pinned = False

    def _pin(self) -> None:
        if not self.fp or self._pinned:
            return
        with socket.create_connection((self._host, self._port), timeout=15) as s:
            with self._ctx.wrap_socket(s, server_hostname=self._host) as t:
                got = hashlib.sha256(t.getpeercert(binary_form=True)).hexdigest()
        if got != self.fp:
            raise ssl.SSLError("certificado do servidor não confere com o fingerprint esperado")
        self._pinned = True

    def _req(self, method: str, path: str, body: Any = None) -> Any:
        self._pin()
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base + path, data=data, method=method)
        req.add_header("Authorization", "Bearer " + self.token)
        if data is not None:
            req.add_header("Content-Type", "application/json")
        try:
            with urllib.request.urlopen(req, context=self._ctx, timeout=self.timeout) as r:
                raw = r.read()
        except urllib.error.HTTPError as e:
            raw = e.read()
            try:
                msg = json.loads(raw).get("error", "")
            except Exception:
                msg = raw.decode(errors="replace")[:300]
            raise QBShieldError(e.code, msg) from None
        return json.loads(raw) if raw else None

    # -------- estado
    def version(self) -> str: return self._req("GET", "/api/version")["version"]
    def status(self) -> Dict[str, Any]: return self._req("GET", "/api/status")
    def events(self) -> List[Dict[str, Any]]: return self._req("GET", "/api/events") or []

    # -------- varredura
    def start_scan(self, mode: str = "quick", paths: Optional[List[str]] = None) -> str:
        return self._req("POST", "/api/scan/start", {"mode": mode, "paths": paths or []})["id"]

    def scan_status(self, scan_id: str = "") -> Dict[str, Any]:
        return self._req("GET", "/api/scan/status?id=" + urllib.parse.quote(scan_id))

    def scan(self, mode: str = "quick", paths: Optional[List[str]] = None, wait: bool = True,
             poll: float = 2.0) -> Dict[str, Any]:
        sid = self.start_scan(mode, paths)
        snap = self.scan_status(sid)
        while wait and snap["state"] == "running":
            time.sleep(poll)
            snap = self.scan_status(sid)
        return snap

    def cancel_scan(self) -> None: self._req("POST", "/api/scan/cancel", {})

    # -------- quarentena
    def quarantine(self) -> List[Dict[str, Any]]: return self._req("GET", "/api/quarantine") or []
    def quarantine_threats(self, index: int = 0, all: bool = False) -> int:
        return self._req("POST", "/api/quarantine/add", {"index": index, "all": all})["isolados"]
    def restore(self, item_id: str, force: bool = False) -> str:
        return self._req("POST", "/api/quarantine/restore", {"id": item_id, "force": force})["path"]
    def delete(self, item_id: str) -> None: self._req("POST", "/api/quarantine/delete", {"ID": item_id})

    # -------- sistema
    def audit(self) -> List[Dict[str, Any]]: return self._req("POST", "/api/audit", {})["findings"] or []
    def last_audit(self) -> List[Dict[str, Any]]: return self._req("GET", "/api/audit/last")["findings"] or []
    def network(self) -> Dict[str, Any]: return self._req("GET", "/api/net")
    def update(self) -> Dict[str, Any]: return self._req("POST", "/api/update", {})
    def set_realtime(self, on: bool) -> None: self._req("POST", "/api/realtime", {"On": bool(on)})
    def settings(self) -> Dict[str, Any]: return self._req("GET", "/api/settings")
    def save_settings(self, **patch: Any) -> Dict[str, Any]: return self._req("POST", "/api/settings/save", patch)
