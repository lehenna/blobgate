import { useInfiniteQuery, useQueryClient } from '@tanstack/react-query';
import { CloudUpload, Trash2 } from 'lucide-react';
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router';
import { api, enc, objectPath } from '../../lib/api';
import { ask, toast } from '../../lib/feedback';
import { baseName, count } from '../../lib/format';
import type { App, FileObject, Listing } from '../../lib/types';
import { enqueue } from '../../lib/uploads';
import { useAction } from '../../lib/useAction';
import { Button, Empty, Loading, Problem, t } from '../../ui';
import { Breadcrumbs } from './Breadcrumbs';
import { FileTable } from './FileTable';
import { Preview } from './Preview';
import { UploadActions } from './UploadActions';
import { useDropZone } from './useDropZone';

export function Files({ app }: { app: App }) {
  const client = useQueryClient();
  const [params, setParams] = useSearchParams();
  const folder = params.get('path') ?? ''; // "" or "a/b/"
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [preview, setPreview] = useState<FileObject>();
  const { read, write } = app.perm;

  useEffect(() => setSelected(new Set()), [folder]);
  const open = (path: string) => setParams(path ? { path } : {});

  const list = useInfiniteQuery({
    queryKey: ['files', app.slug, folder],
    queryFn: ({ pageParam }) => api.get<Listing>(`/apps/${enc(app.slug)}/files?path=${enc(folder)}&cursor=${enc(pageParam)}`),
    initialPageParam: '',
    getNextPageParam: (last) => last.next_cursor,
    enabled: read,
  });
  const folders = list.data?.pages.flatMap((p) => p.folders) ?? [];
  const objects = list.data?.pages.flatMap((p) => p.objects) ?? [];

  const remove = useAction({
    run: async (paths: string[]) => {
      // Even if it fails halfway, the list must reflect what was deleted.
      try {
        for (const p of paths) await api.delete(objectPath(app.slug, p));
      } finally {
        setSelected(new Set());
        void client.invalidateQueries({ queryKey: ['files', app.slug] });
      }
    },
    done: (_, paths) => toast(paths.length === 1 ? t('File deleted') : t('{n} files deleted', { n: paths.length })),
  });
  const askRemove = async (paths: string[]) => {
    const what = paths.length === 1 ? `“${baseName(paths[0]!)}”` : count(paths.length, 'file');
    if (await ask({ title: t('Delete files'), text: t('This will delete {what}. It cannot be undone.', { what }), action: t('Delete') })) remove.mutate(paths);
  };

  const add = async (files: { path: string; file: File }[]) => {
    if (files.length === 0) return;
    const names = new Set(objects.map((o) => o.path));
    const repeated = files.filter((f) => names.has(folder + f.path)).length;
    if (repeated && !(await ask({ title: t('Already exist'), text: t('This will overwrite {what} in this folder.', { what: count(repeated, 'file') }), action: t('Overwrite') }))) return;
    enqueue(app.slug, files.map((f) => ({ ...f, path: folder + f.path })));
  };
  const drop = useDropZone(write, add);

  const content = () => {
    if (!read) return <Empty title={t('You can upload files here')}><p>{t('You do not have permission to see the contents of the app.')}</p></Empty>;
    if (list.isPending) return <Loading />;
    if (list.error) return <Problem error={list.error} retry={list.refetch} />;
    if (folders.length + objects.length === 0) {
      return (
        <Empty title={folder ? t('This folder is empty') : t('No files yet')}>
          {write && <p>{t('Drag files or folders here. Folders are saved once they contain a file.')}</p>}
        </Empty>
      );
    }
    return <FileTable app={app} folders={folders} objects={objects} selected={selected} onSelect={setSelected} onOpen={open} onPreview={setPreview} onDelete={askRemove} />;
  };

  return (
    <div className="relative" {...drop.handlers}>
      <div className="mb-4 flex min-h-11 flex-wrap items-center justify-between gap-3">
        {selected.size > 0 ? (
          <>
            <p className="text-sm font-bold">{t('{n} selected', { n: selected.size })}</p>
            <div className="flex gap-2">
              <Button variant="ghost" small onClick={() => setSelected(new Set())}>{t('Clear selection')}</Button>
              <Button variant="danger" small busy={remove.isPending} onClick={() => askRemove([...selected])}><Trash2 className="size-4" /> {t('Delete')}</Button>
            </div>
          </>
        ) : (
          <>
            <Breadcrumbs folder={folder} onOpen={open} />
            {write && <UploadActions onFiles={add} onFolder={(name) => open(`${folder}${name}/`)} />}
          </>
        )}
      </div>

      {content()}
      {list.hasNextPage && (
        <div className="mt-5 text-center">
          <Button variant="outline" busy={list.isFetchingNextPage} onClick={() => list.fetchNextPage()}>{t('Load more')}</Button>
        </div>
      )}

      {drop.dragging && (
        <div className="pointer-events-none absolute -inset-3 z-10 flex min-h-48 flex-col items-center justify-center gap-2 rounded-3xl border-2 border-dashed border-brand bg-paper/90 dark:bg-night/90">
          <CloudUpload className="size-10 text-brand" aria-hidden />
          <p className="font-extrabold">{t('Drop to upload to {name}', { name: baseName(folder) || app.name })}</p>
        </div>
      )}
      {preview && <Preview app={app} file={preview} onClose={() => setPreview(undefined)} />}
    </div>
  );
}
