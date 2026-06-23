# SSH Terminal Demo

A multi-user SSH terminal app built with [Wish](https://github.com/charmbracelet/wish) and [Bubbletea](https://github.com/charmbracelet/bubbletea).

All connected sessions share a global foreground and background color. Only an **admin** — identified by an SSH certificate signed by the server's CA key — can change the colors. Every other session sees updates in real time via a pub-sub broadcast.

---

## Architecture

```mermaid
graph TD
    subgraph Server["SSH Server (main.go)"]
        W[Wish + Bubbletea middleware]
        A[auth.go\nPublicKeyAuthHandler]
        W -->|"per connection"| A
        A -->|"cert accepted → NewModel checks PublicKey"| M
    end

    subgraph Session["Per-Session (model.go)"]
        M[NewModel\nBubbletea Model]
        M -->|"admin: arrow keys"| CS
        M -->|"subscribes"| CS
    end

    subgraph Global["Shared State (colors.go)"]
        CS[globalColorState\nfg / bg + subscribers map]
        CS -->|"broadcast colorChangedMsg"| CH1[session A chan]
        CS -->|"broadcast colorChangedMsg"| CH2[session B chan]
        CS -->|"broadcast colorChangedMsg"| CHn[session N chan]
    end

    CH1 -->|"waitForColorChange cmd"| M1[model A re-render]
    CH2 -->|"waitForColorChange cmd"| M2[model B re-render]
    CHn -->|"waitForColorChange cmd"| Mn[model N re-render]

    subgraph Auth["CA Auth (auth.go)"]
        CA[ca_key\nED25519 CA keypair]
        CA -->|"signs"| CERT[admin-cert.pub]
        CERT -->|"presented on connect"| A
    end
```

---

## First Start

```bash
go run .
```

On first run the server generates `ca_key` (the CA private key) and `.ssh/term_demo_host_key` (the SSH host key) if they don't exist.

---

## Create an Admin Key

An admin is any user who connects with an SSH **certificate** signed by `ca_key`.

```bash
# 1. Generate a user keypair in the local directory
ssh-keygen -t ed25519 -f ./admin_key -N ""

# 2. Sign the public key with the CA to create a certificate
ssh-keygen -s ca_key -I admin -n admin ./admin_key.pub
#   -s ca_key      use the server's CA as the signing key
#   -I admin       certificate identity (label)
#   -n admin       valid principal name
#   -N ""          no passphrase

# This produces: ./admin_key-cert.pub
```

---

## Connect

**As admin** (can change colors with arrow keys):

```bash
ssh -i ./admin_key -p 2222 localhost
```

The server rejects plain keys — only certificates are accepted via pubkey auth. The
SSH client automatically falls back to the CA-signed cert (`admin_key-cert.pub`)
after the plain key is rejected.

**As viewer** (read-only, sees color changes in real time):

```bash
ssh -p 2222 localhost
```

Plain key attempts are rejected; the client falls back to keyboard-interactive auth
which the server accepts without a challenge.

### Controls

| Key | Admin | Viewer |
|-----|-------|--------|
| `↑` / `↓` | Cycle text color | — |
| `←` / `→` | Cycle background color | — |
| `q` / `Ctrl+C` | Quit | Quit |

---

## Problem Resolution

### Stale host key fingerprint

When the host key is regenerated the fingerprint changes and SSH refuses to connect. Remove the old entry:

```bash
# List known hosts with fingerprints
ssh-keygen -l -f ~/.ssh/known_hosts

# Remove the stale entry
ssh-keygen -R '[localhost]:2222'
```
