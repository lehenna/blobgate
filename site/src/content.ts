/* The texts of the page, apart from how they look. */
export const repo = 'https://github.com/lehenna/blobgate';
export const install = 'sh -c "$(curl -fsSL https://raw.githubusercontent.com/lehenna/blobgate/main/install.sh)"';

export const features = [
  { icon: 'lock', title: 'One token per app', text: 'Each app reaches only its own space and never sees the bucket credentials. Read, write and delete are granted one by one.' },
  { icon: 'folder', title: 'A panel for people', text: 'Apps, files, users, permissions, tokens, buckets and CDNs, without opening the console of your provider.' },
  { icon: 'external', title: 'Public CDN, only what you choose', text: 'Publish folders without a token, with your own domain, cache rules, request limits and CORS.' },
  { icon: 'upload', title: 'Plain REST API', text: 'Upload and download with any HTTP client. Files stream through and are never stored on the server.' },
  { icon: 'copy', title: 'Any S3', text: 'OVHcloud, AWS, MinIO and other compatible providers, several buckets side by side.' },
  { icon: 'check', title: 'Small to run', text: 'One Go process with SQLite in one container. The installer handles Compose, Swarm or plain Docker.' },
];

export const steps = [
  { title: 'Register your bucket', text: 'Paste its endpoint and keys, then test the connection. Secrets are stored encrypted.' },
  { title: 'Create an app', text: 'Give it a prefix inside the bucket. Prefixes can never overlap.' },
  { title: 'Hand out a token', text: 'Your application talks to Blobgate with it. Revoke it at any time.' },
];

const auth = 'curl -H "Authorization: Bearer $BLOBGATE_TOKEN"';
const object = '"$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png"';
export const examples = [
  { id: 'upload', label: 'Upload', content: `${auth} -H "Content-Type: image/png" \\\n  -T photo.png ${object}` },
  { id: 'download', label: 'Download', content: `${auth} \\\n  ${object} -o photo.png` },
  { id: 'delete', label: 'Delete', content: `${auth} -X DELETE \\\n  ${object}` },
];

export const docs = [
  { label: 'Installation', href: `${repo}/blob/main/docs/installation.md` },
  { label: 'REST API', href: `${repo}/blob/main/docs/api.md` },
  { label: 'CDN', href: `${repo}/blob/main/docs/cdn.md` },
  { label: 'Configuration', href: `${repo}/blob/main/docs/configuration.md` },
  { label: 'License: MIT', href: `${repo}/blob/main/LICENSE` },
];
