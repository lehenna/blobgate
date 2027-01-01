import { useQuery } from '@tanstack/react-query';
import { Download } from 'lucide-react';
import { useEffect, useState } from 'react';
import { downloadURL, errorFrom } from '../../lib/api';
import { baseName, formatBytes, formatDate } from '../../lib/format';
import type { App, FileObject } from '../../lib/types';
import { Button, Modal, Query, t } from '../../ui';
import { isImage } from './kinds';

export function Preview({ app, file, onClose }: { app: App; file: FileObject; onClose: () => void }) {
  const name = baseName(file.path);
  const image = isImage(name);
  const content = useQuery({
    queryKey: ['preview', app.slug, file.path, file.etag],
    queryFn: async ({ signal }) => {
      const res = await fetch(downloadURL(app.slug, file.path), { signal });
      if (!res.ok) throw errorFrom(res.status, await res.text());
      return image ? res.blob() : res.text();
    },
    gcTime: 0,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!(content.data instanceof Blob)) return;
    const u = URL.createObjectURL(content.data);
    setUrl(u);
    return () => URL.revokeObjectURL(u);
  }, [content.data]);
  return (
    <Modal title={name} onClose={onClose} wide>
      <Query query={content}>
        {(data) =>
          typeof data === 'string' ? (
            <pre className="max-h-[60dvh] overflow-auto rounded-xl bg-ink-100 p-4 font-mono text-xs dark:bg-ink-950">{data || t('(empty)')}</pre>
          ) : (
            url && <img src={url} alt={name} className="mx-auto max-h-[60dvh] rounded-xl object-contain" />
          )
        }
      </Query>
      <div className="mt-5 flex flex-wrap items-center justify-between gap-3">
        <p className="muted text-xs">{formatBytes(file.size)} · {formatDate(file.last_modified)}</p>
        <Button small href={downloadURL(app.slug, file.path)} download>
          <Download className="size-4" /> {t('Download')}
        </Button>
      </div>
    </Modal>
  );
}
