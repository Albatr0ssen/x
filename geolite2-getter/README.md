# geolite2-getter

Downloads and keeps MaxMind MMDB files up to date.

## Quick Start

```bash
# Start the updater (runs every 24h by default)
docker-compose up -d

# Or run once
docker-compose run --rm -e RUN_ONCE=true geolite2-getter
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `CITY_DB_URL` | Yes | - | URL to City MMDB file |
| `ASN_DB_URL` | Yes | - | URL to ASN MMDB file |
| `DB_DIR` | No | `db` | Directory to store databases |
| `STATE_DIR` | No | `DB_DIR` | Directory for state file |
| `CHECK_INTERVAL` | No | `24h` | Check interval (e.g., `1h`, `30m`) |
| `RUN_ONCE` | No | `false` | Run once and exit |

## Consuming from Another Container

### Option 1: Same docker-compose

Add another service in your docker-compose that mounts the same `./db` directory:

```yaml
services:
  geolite2-getter:
    build: .
    volumes:
      - ./db:/app/db
    environment:
      - CITY_DB_URL=...
      - ASN_DB_URL=...

  my-app:
    image: my-app
    volumes:
      - ./db:/app/geoip  # same host path
```

### Option 2: Hardlink on host

For better isolation, hardlink the files to a separate directory:

```bash
# After geolite2-getter has downloaded the files
mkdir -p /data/geoip
ln db/GeoLite2-City.mmdb /data/geoip/
ln db/GeoLite2-ASN.mmdb /data/geoip/
```

Then mount `/data/geoip` in your consumer container:

```yaml
services:
  my-app:
    image: my-app
    volumes:
      - /data/geoip:/app/geoip
```

## Verify Downloads

```bash
go run lookup.go 8.8.8.8
```

## Example URLs

Free GeoLite2 databases from GitHub:
- City: `https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-City.mmdb`
- ASN: `https://github.com/P3TERX/GeoLite.mmdb/raw/download/GeoLite2-ASN.mmdb`
