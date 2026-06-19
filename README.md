# 🏎️ Beerio Kart

A self-hosted scoreboard for a 16-player double-elimination Beerio Kart
tournament. Pure Go (no dependencies), with the HTML/CSS/JS embedded into the
binary. State is persisted to two JSON files; the UI renders the winners and
losers brackets side by side with connector lines and a live global
leaderboard.

## Run locally

```sh
go run .
# open http://localhost:8080
```

State files `tournament.json` and `players.json` are written to the working
directory. `ADDR` overrides the listen address (default `:8080`).

## Run with Docker

```sh
docker compose up -d --build
```

This builds a tiny static binary onto a distroless base, runs it as a non-root
user, maps host port **80 → 8080**, and stores state in the `beeriokart-data`
named volume so it survives restarts and redeploys.

## Deploy on a Hetzner VM behind Cloudflare

1. **Create the VM** (any small Hetzner Cloud instance is plenty) and install
   Docker + the Compose plugin.
2. **Copy the project** to the VM and start it:
   ```sh
   docker compose up -d --build
   ```
   The app is now serving on the VM's port 80.
3. **Point Cloudflare at it.** In your Cloudflare DNS, add an **A record** for
   your subdomain (e.g. `kart`) pointing to the VM's public IP, with the proxy
   **enabled** (orange cloud).
4. **TLS.** Set the Cloudflare SSL/TLS mode to **Flexible** — browsers reach
   Cloudflare over HTTPS and Cloudflare talks to the origin over HTTP on port
   80. Good enough to get online quickly.

> [!NOTE]
> **Security:** `/reset` and `/players` are unauthenticated POST endpoints, so
> anyone who can reach the site can reset the tournament or rename players. Fine
> for a trusted/short-lived setup. To lock it down later, put a reverse proxy
> (e.g. Caddy) in front with basic-auth and switch Cloudflare to **Full
> (strict)** for proper end-to-end TLS.

## How scoring works

- 16 players, 4 per heat, top 2 of each heat advance.
- Winners bracket: QF → SF → Winners Final → Grand Finals.
- Losers bracket catches the drop-downs; a second loss eliminates you.
- **Leaderboard** is a global tally: in an n-player heat, finishing in place `p`
  scores `n − p` points, summed across every heat you play.
