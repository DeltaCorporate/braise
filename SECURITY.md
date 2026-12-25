# Security policy

**Do not open a public issue for a vulnerability.** Use the **Security** tab of this repository, then « Report a vulnerability ». Your report stays private until a fix is published.

Say which version you use, what an attacker needs, what they obtain, and how to reproduce it. Use fake values only.

Only the latest version receives fixes. Braise is maintained on free time: there is no guaranteed delay and no bounty.

What Braise protects, and what it does not, is described in the [threat model](docs/SECURITY.md) (French). In short: root on the machine of an application reads its values, root on the machine of the vault reads everything, and the vault must never be exposed to the Internet.
