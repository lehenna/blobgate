import { t } from '../ui/i18n';
import { downloadURL, errorFrom } from './api';
import { createStore } from './store';

export interface Upload {
  id: number;
  app: string;
  path: string;
  size: number;
  sent: number;
  state: 'waiting' | 'sending' | 'done' | 'error';
  error?: string;
}

interface Pending {
  id: number;
  file: File;
  xhr?: XMLHttpRequest;
}

/** Global queue: uploads go on even when the screen changes. */
export const uploads = createStore<Upload[]>([]);
const pending = new Map<number, Pending>();
const parallel = 3;
let nextId = 1;
let onDone: (app: string) => void = () => {};
export const onUploadDone = (fn: (app: string) => void) => (onDone = fn);

const change = (id: number, patch: Partial<Upload>) =>
  uploads.set(uploads.get().map((u) => (u.id === id ? { ...u, ...patch } : u)));

export function enqueue(app: string, files: { path: string; file: File }[]) {
  const items = files.map(({ path, file }) => {
    const id = nextId++;
    pending.set(id, { id, file });
    return { id, app, path, size: file.size, sent: 0, state: 'waiting' as const };
  });
  uploads.set([...uploads.get(), ...items]);
  pump();
}

function pump() {
  const list = uploads.get();
  const free = parallel - list.filter((u) => u.state === 'sending').length;
  for (const u of list.filter((x) => x.state === 'waiting').slice(0, Math.max(0, free))) send(u);
}

function send(u: Upload) {
  const job = pending.get(u.id);
  if (!job) return;
  const xhr = new XMLHttpRequest();
  job.xhr = xhr;
  change(u.id, { state: 'sending', sent: 0, error: undefined });
  xhr.open('PUT', downloadURL(u.app, u.path));
  xhr.setRequestHeader('Content-Type', job.file.type || 'application/octet-stream');
  let last = 0;
  xhr.upload.onprogress = (e) => {
    if (e.timeStamp - last < 100) return;
    last = e.timeStamp;
    change(u.id, { sent: e.loaded });
  };
  xhr.onload = () => {
    finish(u, xhr);
    pump();
  };
  xhr.onerror = () => {
    change(u.id, { state: 'error', error: t('Connection interrupted.') });
    pump();
  };
  xhr.send(job.file);
}

function finish(u: Upload, xhr: XMLHttpRequest) {
  if (xhr.status !== 201) {
    change(u.id, { state: 'error', error: errorFrom(xhr.status, xhr.responseText).message });
    return;
  }
  pending.delete(u.id);
  change(u.id, { state: 'done', sent: u.size });
  onDone(u.app);
}

export function retry(id: number) {
  change(id, { state: 'waiting' });
  pump();
}

/** Cancels the pending ones and empties the list. */
export function clearUploads() {
  for (const j of pending.values()) j.xhr?.abort();
  pending.clear();
  uploads.set([]);
}

export const isActive = (list: Upload[]) => list.some((u) => u.state === 'waiting' || u.state === 'sending');

window.addEventListener('beforeunload', (e) => {
  if (isActive(uploads.get())) e.preventDefault();
});

/** Reads dragged files and folders, keeping their structure. */
export async function readDrop(data: DataTransfer): Promise<{ path: string; file: File }[]> {
  // Entries must be requested before the first await: afterwards the browser empties `items`.
  const entries = [...data.items].map((i) => i.webkitGetAsEntry()).filter((e) => e !== null);
  const out: { path: string; file: File }[] = [];
  const walk = async (entry: FileSystemEntry): Promise<void> => {
    if (entry.isFile) {
      const file = await new Promise<File>((ok, no) => (entry as FileSystemFileEntry).file(ok, no));
      out.push({ path: entry.fullPath.replace(/^\//, ''), file });
      return;
    }
    const reader = (entry as FileSystemDirectoryEntry).createReader();
    for (;;) {
      const batch = await new Promise<FileSystemEntry[]>((ok, no) => reader.readEntries(ok, no));
      if (batch.length === 0) return;
      for (const e of batch) await walk(e);
    }
  };
  for (const e of entries) await walk(e);
  return out;
}
