# Security policy

## Supported versions

Only the [latest release](https://github.com/ixismail/nukeport/releases/latest) receives security fixes. Please update before reporting.

## Reporting a vulnerability

**Please don't report security problems in public issues.**

Report them privately through GitHub: **[Report a vulnerability](https://github.com/ixismail/nukeport/security/advisories/new)**. Only the maintainer can see the report.

Please include:

- What the problem is, and what an attacker could do with it
- Steps to reproduce it, or a proof of concept
- The affected version (`nuke --version`) and your operating system

## What happens next

| Step | When |
|---|---|
| We confirm we received your report | Within 7 days |
| We tell you whether we can reproduce it, and our plan | Within 14 days |
| Fix released, for confirmed issues | Usually within 30 days |

We'll keep you updated, agree a disclosure date with you, and credit you in the release notes unless you'd rather stay anonymous.

## What counts

**In scope**, for example:

- Nukeport stopping a process other than the one listening on the requested port
- User input reaching a shell or being run as a command
- Weaknesses in the install scripts (`install.sh`, `install.ps1`) or in how releases are built and published

**Not security issues** (please open a normal issue instead):

- Needing `sudo` or an Administrator terminal to stop another user's process. That's by design.
- Windows Smart App Control or SmartScreen warning about the binary. The binaries aren't code-signed yet, as the README explains.
