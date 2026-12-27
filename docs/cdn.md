# CDN

A CDN publishes folders of your apps **without a token**: anyone who knows the address can download those files. Nothing else is served, and folders are never listed.

It is not a geographic content delivery network. Every download that no cache has goes to your bucket, so set a cache in your proxy if traffic is high.

## On, off and ports

The CDN is **on by default** and serves nothing until you create one in the panel, under **CDN**. It listens on port `2564` inside the Docker network; opening it on the server is a separate choice.

| You want | Do |
|---|---|
| Stop serving for a while | Turn **CDN** off under **Settings** in the panel |
| Close the port | With the installer, **Change the settings** and answer no. Manually, `BLOBGATE_CDN_ADDR=off` |
| Open the port on the server | Answer yes in the installer, or add [deploy/compose.cdn-port.yml](../deploy/compose.cdn-port.yml) |

## Addresses

Each CDN has a list of published folders: a public path, an app and a folder of that app. With the CDN `web` publishing the folder `public/images` of `shop` at `img`:

| Request | File in `shop` |
|---|---|
| `http://blobgate:2564/web/img/logo.png` | `public/images/logo.png` |
| `http://blobgate:2564/img/logo.png` with `Host: cdn.example.com` | the same, if that is the domain of `web` |

The domain is optional. A request whose `Host` is the domain of a CDN goes to that CDN. Any other request names the CDN in the first part of the path.

An inactive app serves nothing.

## Proxy

Certificates and HTTPS belong to your proxy. **Never use the domain of the panel:** an uploaded HTML or SVG file could then act with the session of whoever opens it.

With a domain set on the CDN, the proxy must keep the `Host` header:

```nginx
server {
    server_name cdn.example.com;
    location / {
        proxy_pass http://blobgate:2564;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```

Apache needs `ProxyPreserveHost On`. Caddy and Traefik keep the header already.

Without a domain, point the proxy to the path of the CDN:

```nginx
location / {
    proxy_pass http://blobgate:2564/web/;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

## Cache

| Mode | `Cache-Control` | When changes are seen |
|---|---|---|
| For a time (default, 1 hour) | `public, max-age=3600` | When the time runs out |
| Revalidate | `public, no-cache` | Immediately |
| Immutable | `public, max-age=31536000, immutable` | Only under a new file name |

What a browser or proxy already keeps cannot be purged from Blobgate. Use **Revalidate** if changes must be seen at once.

Unchanged files are answered with `304` without downloading them from the bucket. Blobgate remembers the version of each file for one minute, and forgets it when the file is written or deleted through the API or the panel. A file changed **directly in the bucket** can take up to that minute to be noticed. Errors are never cached.

To keep files in Nginx:

```nginx
proxy_cache_path /var/cache/nginx/cdn keys_zone=cdn:10m max_size=1g inactive=7d;

# inside the location
proxy_cache cdn;
proxy_cache_revalidate on;
```

Nginx follows `max-age`, and does not keep files of a CDN in **Revalidate** mode.

## Limit requests

Each CDN can limit requests per minute and IP, with a burst. Above the limit it answers `429` with `Retry-After`. Set `BLOBGATE_TRUSTED_PROXIES` to your proxy, or all visitors count as one IP.

The limit only counts what reaches Blobgate: files served from the cache of your proxy are not counted.

## CORS

Set an origin, such as `https://example.com`, or `*`, when another website loads the files with `fetch` or uses them as fonts.
