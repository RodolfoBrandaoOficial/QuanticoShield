<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Two-factor authentication (2FA)

> 🌐 [Português](../DOIS_FATORES.md) · **English** · [Español](../es/TWO_FACTOR.md)

TOTP (RFC 6238; SHA-1, 6 digits, 30 s), compatible with Google Authenticator, Microsoft Authenticator, Authy, 1Password and Bitwarden.

## Enable
- **Panel**: Settings → *Enable 2FA* → type the key into your app → confirm with the code → **save the 8 recovery codes** (shown once).
- **Terminal**: `qbshield 2fa setup`.

## How it works
The link with a token (`/?t=…`) is the 1st factor; with 2FA on, the panel also asks for the 6-digit code (`qb_2fa` HttpOnly cookie, 12 h). Each code works once (anti-replay), there is a lockout after 8 errors in 10 min, and recovery codes are stored only as SHA-256.
The API/SDK token (`Authorization: Bearer` header) does **not** ask for 2FA — it is a machine secret; protect it with `remote_allow_cidrs`/firewall.

## Lost your phone? (reset from the terminal)
```bash
qbshield 2fa reset      # turns 2FA off (needs access to the machine); then run: qbshield 2fa setup
qbshield 2fa recovery   # generates new recovery codes
qbshield 2fa status
```
The web panel deliberately has **no** "reset without a code": whoever controls the machine's terminal is already the administrator.
