# Deploying positivnetz under sootcase.org/positivnetz

For whoever runs the sootcase.org server (the `sootcase-deploy` setup).
This repository only publishes a container image; it does not touch the
deployment repository.

## What you get

- Image: `ghcr.io/majidkabir/positivnetz:latest` (also tagged with each commit
  SHA). Rebuilt on every push to `main`, which includes the weekly data refresh
  (Monday night, `network` workflow).
- One process, listens on port **8080**, no database, no volumes, no secrets.
  About 30 MB RAM.
- Health check: `GET /healthz` returns `ok` (the image is distroless and has
  no shell or curl, so check it from the proxy or the host, not inside the
  container).
- The app expects the path prefix to be **stripped** by the reverse proxy: it
  serves `/`, `/data/...`, `/vendor/...` and uses relative links only.
- It logs method, path and duration only. No IP addresses, no query strings.

If `docker pull ghcr.io/majidkabir/positivnetz:latest` is refused, the package
is still private: either the owner sets it to public (GitHub → Packages →
positivnetz → Package settings → Change visibility), or the server logs in once
with `docker login ghcr.io` using a token that has only `read:packages`.

## 1. Add the service (Docker Compose)

```yaml
  positivnetz:
    image: ghcr.io/majidkabir/positivnetz:latest
    restart: unless-stopped
    environment:
      # Links shown in the page footer.
      LEGAL_URL: "https://sootcase.org/privacy"
      IMPRINT_URL: "https://sootcase.org/impressum"
    expose:
      - "8080"
```

Put it on the same Docker network as the reverse proxy. Do not publish port
8080 on the host.

## 2. Route /positivnetz/ to it

Caddy:

```caddy
sootcase.org {
	redir /positivnetz /positivnetz/ 308
	handle_path /positivnetz/* {
		reverse_proxy positivnetz:8080
	}
	# ... existing Sootcase routes stay as they are
}
```

nginx:

```nginx
location = /positivnetz { return 308 /positivnetz/; }
location /positivnetz/ {
    proxy_pass http://positivnetz:8080/;   # trailing slash strips the prefix
    proxy_set_header Host $host;
}
```

If the proxy sets its own `Content-Security-Policy` for the whole site, it
must still allow `https://tiles.openfreemap.org` in `img-src` and
`connect-src`, and `blob:` in `worker-src`, or the base map will not load.
The app sends a suitable CSP itself.

## 3. Updates

Pull and restart to get new data, e.g. a weekly job on Tuesday morning:

```sh
docker compose pull positivnetz && docker compose up -d positivnetz
```

To pin a version instead, use `ghcr.io/majidkabir/positivnetz:<commit-sha>`.

## 4. Check

```sh
curl -fsS https://sootcase.org/positivnetz/healthz          # ok
curl -fsS https://sootcase.org/positivnetz/data/meta.json   # regulation and OSM date
curl -sI  https://sootcase.org/positivnetz/ | head -1       # 200
```

Then open https://sootcase.org/positivnetz/ in a browser: the map should show
green and orange lines, and clicking one should show the regulation row.

## Before it is announced publicly (owner's decision)

- The page footer shows the privacy (`LEGAL_URL`) and imprint (`IMPRINT_URL`)
  links when they are set.
- The privacy page should mention that the map loads tiles from
  OpenFreeMap (`tiles.openfreemap.org`), which sees visitors' IP addresses.
- Reverse-proxy access logs, if kept, are the only place visitor IPs are
  recorded.
