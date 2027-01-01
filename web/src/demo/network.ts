/*
 * Replaces the browser's network for the API routes: the panel does not know it
 * is in a demo. Everything else passes through untouched.
 */
import type { createServer } from './server/index.ts';

type Server = ReturnType<typeof createServer>;

const apiPath = (url: string) => {
  const { pathname, search } = new URL(url, location.href);
  const at = pathname.indexOf('/api/');
  return at < 0 ? undefined : pathname.slice(at + 4) + search;
};

/** A short wait, so loading states and progress can be seen. */
const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

export function installNetwork(server: Server) {
  const real = window.fetch.bind(window);

  window.fetch = async (input, init = {}) => {
    const url = input instanceof Request ? input.url : String(input);
    const path = apiPath(url);
    if (path === undefined) return real(input, init);
    const headers = new Headers(init.headers);
    await pause(120);
    const reply = await server(init.method ?? 'GET', path, new Blob([(init.body as BlobPart | undefined) ?? '']), headers.get('Content-Type') ?? '');
    return new Response(reply.body ?? null, { status: reply.status, headers: reply.type ? { 'Content-Type': reply.type } : {} });
  };

  // Uploads use XMLHttpRequest to know the progress.
  class DemoRequest {
    status = 0;
    responseText = '';
    upload: { onprogress?: (e: { loaded: number; timeStamp: number }) => void } = {};
    onload?: () => void;
    onerror?: () => void;
    private method = 'GET';
    private path = '';
    private type = '';
    private aborted = false;

    open(method: string, url: string) {
      this.method = method;
      this.path = apiPath(url) ?? url;
    }
    setRequestHeader(name: string, value: string) {
      if (name.toLowerCase() === 'content-type') this.type = value;
    }
    async send(body: Blob) {
      for (let step = 1; step <= 8; step++) {
        await pause(90);
        if (this.aborted) return;
        this.upload.onprogress?.({ loaded: (body.size * step) / 8, timeStamp: performance.now() });
      }
      const reply = await server(this.method, this.path, body, this.type);
      this.status = reply.status;
      this.responseText = typeof reply.body === 'string' ? reply.body : '';
      this.onload?.();
    }
    abort() {
      this.aborted = true;
    }
  }
  window.XMLHttpRequest = DemoRequest as unknown as typeof XMLHttpRequest;

  // A download link would go to the server: it is served from memory.
  document.addEventListener(
    'click',
    async (e) => {
      const link = (e.target as Element).closest<HTMLAnchorElement>('a[href]');
      if (!link || apiPath(link.href) === undefined) return;
      e.preventDefault();
      const res = await window.fetch(link.href);
      if (!res.ok) return;
      const copy = document.createElement('a');
      copy.href = URL.createObjectURL(await res.blob());
      copy.download = new URL(link.href).searchParams.get('path')?.split('/').pop() ?? 'file';
      copy.click();
      setTimeout(() => URL.revokeObjectURL(copy.href), 1000);
    },
    true,
  );
}
