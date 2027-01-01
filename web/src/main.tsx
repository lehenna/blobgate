import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, HashRouter } from 'react-router';
import { ApiError } from './lib/api';
import { setSession } from './lib/session';
import { onUploadDone } from './lib/uploads';
import { Root } from './Root';
import { useLanguage } from './ui/i18n';
import './style.css';

// If the session expires on any request, go back to the sign-in screen.
const onError = (e: Error, key?: unknown) => {
  if (e instanceof ApiError && e.status === 401 && key !== 'login') setSession(client, null);
};
const client: QueryClient = new QueryClient({
  queryCache: new QueryCache({ onError: (e) => onError(e) }),
  mutationCache: new MutationCache({ onError: (e, _v, _r, m) => onError(e, m.options.mutationKey?.[0]) }),
  defaultOptions: {
    queries: { staleTime: 10_000, retry: (n, e) => n < 2 && !(e instanceof ApiError && e.status >= 400) },
  },
});
onUploadDone((app) => client.invalidateQueries({ queryKey: ['files', app] }));

// Root is created here, so a change of language repaints all of it without losing what is on screen.
function Localized() {
  useLanguage();
  return <Root />;
}

// The demo lives on a static site, with no server that understands the routes.
const Router = import.meta.env.MODE === 'demo' ? HashRouter : BrowserRouter;

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <Router>
        <Localized />
      </Router>
    </QueryClientProvider>
  </StrictMode>,
);
