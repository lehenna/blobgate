import type { App } from '../../lib/types';
import { CodeBox, fill, t } from '../../ui';

export function ApiHelp({ app }: { app: App }) {
  const base = `$BLOBGATE_API/v1/apps/${app.slug}/objects`;
  const auth = '-H "Authorization: Bearer $BLOBGATE_TOKEN"';
  const examples: [string, string][] = [
    [t('Upload'), `curl ${auth} -H "Content-Type: image/png" \\\n  -T photo.png "${base}/photos/photo.png"`],
    [t('Download'), `curl ${auth} \\\n  "${base}/photos/photo.png" -o photo.png`],
    [t('List a folder'), `curl ${auth} \\\n  "${base}?prefix=photos"`],
    [t('Delete'), `curl ${auth} -X DELETE \\\n  "${base}/photos/photo.png"`],
  ];
  return (
    <div className="grid gap-6">
      <p className="muted max-w-2xl text-sm">
        {fill(t('{variable} is the address of the API in your network, for example {address}. The token needs permissions on this app.'), {
          variable: <code className="font-mono">BLOBGATE_API</code>,
          address: <code className="font-mono">http://blobgate:2563</code>,
        })}
      </p>
      {examples.map(([title, code]) => (
        <section key={title}>
          <h2 className="mb-2 text-sm font-bold">{title}</h2>
          <CodeBox text={code} label={t('Copy example: {title}', { title })} />
        </section>
      ))}
    </div>
  );
}
