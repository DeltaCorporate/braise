# Security

Braise is made for a private network. **Never expose it to the Internet.** To report a vulnerability, follow [SECURITY.md](../../../SECURITY.md), not a public issue.

## What is protected

| Attacker | What stops them |
| --- | --- |
| A machine of the private network, without an account | TLS, a password then a TOTP code, limited tries, allowed networks and host names |
| A malicious web page open in your browser | Strict cookies, origin checks (WebSocket included), a CSRF token, no inline script |
| Someone who steals the database or a backup | Values encrypted with XChaCha20-Poly1305 and tied to their place. Tokens and sessions are kept as hashes |
| Someone who steals a session | A code to read a value, to export or to create a token, and a recent code for any change |
| A compromised application, or its stolen token | It reads the globals of one environment and its own variables, and not even the names of the others. The token can be revoked at once |

A value never appears in a log, a server error, an address or the browser history. Tests check it at each change.

## What is not

- **Root on the machine of an application** can read its values: they are in its memory.
- **Root on the machine of the vault** can read everything: the database and the master key are both there.
- **The database alone shows names**: projects, variables, applications, dates and IP addresses, but no value.
- **A session stolen within fifteen minutes of a code** can change variables, which means it can take over an application.
- **Restoring a backup** brings back the tokens revoked since, and the old password.

## Your part

1. Never publish the port on the Internet.
2. Keep the master key away from the backups.
3. Without a proxy, get `ca.pem` from the machine of the vault.
4. Take the backups out of the machine.

The code was reviewed before version 1.0.0, with attempted attacks, and the defects found were fixed. It was not audited by an outside company. The [full threat model and the findings](../../SECURITY.md) are in French.
