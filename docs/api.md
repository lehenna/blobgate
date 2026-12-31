# REST API

The API listens on port `2563`, separate from the panel. Every route except `/healthz` needs a token:

```
Authorization: Bearer bg_...
```

The token has the permissions of its user. Create it in the panel, on the user's page or in **My account**.

## Manage Blobgate from another program

The panel has its own API under `/api`, on the panel port. A **management token** lets another program use it. An admin creates one in **My account**, choosing its use:

| Use | What it can do |
|---|---|
| Read settings | Every `GET` of the panel, including downloading files |
| Manage | The same as its admin, except what is below |

A token can never change a password, create or promote a person, or create management tokens. It can create users without a password and file tokens for them, which is what an application needs.

```sh
curl -H "Authorization: Bearer $BLOBGATE_ADMIN_TOKEN" "$BLOBGATE_PANEL/api/apps"
```

| Method and route | |
|---|---|
| `GET /api/buckets`, `GET /api/apps` | List |
| `POST /api/apps` | `{"slug":"shop","name":"Shop","bucketId":1}` |
| `POST /api/users` | `{"username":"shop-api"}` returns its `id` |
| `PUT /api/users/{id}/grants/{app}` | `{"read":true,"write":true,"delete":true}` |
| `POST /api/users/{id}/tokens` | `{"name":"production"}` returns the token, once |
| `GET /api/system`, `PUT /api/system/settings` | Options |

Requests that change something are written to the log with the name of the token.

| Method and route | Permission | Response |
|---|---|---|
| `GET /v1/me` | valid token | User, apps and permissions |
| `GET /v1/apps/{app}/objects` | read | List of files |
| `GET /v1/apps/{app}/objects/{path}` | read | The file |
| `HEAD /v1/apps/{app}/objects/{path}` | read | Only its headers |
| `PUT /v1/apps/{app}/objects/{path}` | write | `201` |
| `DELETE /v1/apps/{app}/objects/{path}` | delete | `204` |
| `GET /healthz` | public | `{"status":"ok"}` |

`{app}` is the identifier of the app. `{path}` is relative to it, for example `photos/2026/cover.png`.

## Upload

```sh
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" -H "Content-Type: image/png" \
  -T photo.png "$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png"
```

```json
{"path":"photos/photo.png"}
```

- The body is the file itself, with no forms or base64.
- If the path already exists, **the file is overwritten**.
- Send `Content-Length` whenever you can: it allows files of up to 625 GiB. Without it, the limit is about 78 GiB.
- A transfer with no progress for 60 seconds is cut off.

## Download

```sh
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" \
  "$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png" -o photo.png
```

Supports `Range` for partial downloads, answered with `206`. Includes `Content-Type`, `Content-Length`, `ETag` and `Last-Modified`.

## List

```sh
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" \
  "$BLOBGATE_API/v1/apps/shop/objects?prefix=photos&limit=100"
```

```json
{
  "folders": ["photos/2026/"],
  "objects": [
    {"path": "photos/photo.png", "size": 270336, "etag": "9b2c...", "last_modified": "2026-12-26T17:32:00Z"}
  ],
  "next_cursor": "..."
}
```

| Parameter | |
|---|---|
| `prefix` | Folder to list. Without it, the root of the app |
| `recursive=true` | Includes the contents of subfolders |
| `limit` | From 1 to 1000. Default: 1000 |
| `cursor` | The `next_cursor` of the previous response. If it is missing, there are no more files |

## Delete

```sh
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" -X DELETE \
  "$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png"
```

## Paths

Encode each segment as in any URL: `new year.png` is `new%20year.png`. Empty segments, `.`, `..`, backslashes and control characters are not allowed.

## Errors

Always in the form `{"error":"..."}`.

| Code | Meaning |
|---|---|
| `400` | Invalid path or parameter, or interrupted upload |
| `401` | The token is missing, invalid or expired, or its user is inactive |
| `403` | The user does not have that permission in the app |
| `404` | It does not exist, or you have no access to that app |
| `413` | The file exceeds the maximum size |
| `416` | `Range` outside the file |
| `500` | Internal error. Check the logs |
| `502` | The S3 storage failed |
| `503` | Too many uploads at once. Retry in a few seconds |

## JavaScript example

```js
const path = 'photos/new year.png'.split('/').map(encodeURIComponent).join('/');
const res = await fetch(`${process.env.BLOBGATE_API}/v1/apps/shop/objects/${path}`, {
  method: 'PUT',
  headers: { Authorization: `Bearer ${process.env.BLOBGATE_TOKEN}`, 'Content-Type': 'image/png' },
  body: file, // Buffer or Blob
});
if (!res.ok) throw new Error((await res.json()).error);
```
