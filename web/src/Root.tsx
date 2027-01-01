import { useQuery, useQueryClient, type UseQueryResult } from '@tanstack/react-query';
import { Boxes, Database, Globe, LogOut, Settings, Users } from 'lucide-react';
import { lazy, Suspense, useEffect } from 'react';
import { Navigate, NavLink, Route, Routes, useLocation } from 'react-router';
import { api, ApiError } from './lib/api';
import { ask } from './lib/feedback';
import { keys } from './lib/queries';
import { setSession } from './lib/session';
import type { User } from './lib/types';
import { clearUploads, isActive, uploads } from './lib/uploads';
import { useAction } from './lib/useAction';
import { AppPage } from './pages/apps/AppPage';
import { AppsPage } from './pages/apps/AppsPage';
import { Login } from './pages/Login';
import { Feedback, IconButton, Loading, Problem, t, ThemeToggle } from './ui';
import { ErrorBoundary } from './ui/ErrorBoundary';
import { Arches, logo } from './ui/identity';
import { UploadTray } from './UploadTray';

const UsersPage = lazy(() => import('./pages/users/UsersPage').then((m) => ({ default: m.UsersPage })));
const UserPage = lazy(() => import('./pages/users/UserPage').then((m) => ({ default: m.UserPage })));
const BucketsPage = lazy(() => import('./pages/buckets/BucketsPage').then((m) => ({ default: m.BucketsPage })));
const CdnsPage = lazy(() => import('./pages/cdns/CdnsPage').then((m) => ({ default: m.CdnsPage })));
const SettingsPage = lazy(() => import('./pages/settings/SettingsPage').then((m) => ({ default: m.SettingsPage })));
const AccountPage = lazy(() => import('./pages/Account').then((m) => ({ default: m.AccountPage })));

export function Root() {
  const session = useQuery({
    queryKey: keys.session,
    queryFn: () =>
      api.get<User>('/session').catch((e: unknown) => {
        if (e instanceof ApiError && e.status === 401) return null;
        throw e;
      }),
    staleTime: 60_000,
  });
  return (
    <>
      <Gate session={session} />
      <Feedback />
    </>
  );
}

function Gate({ session }: { session: UseQueryResult<User | null> }) {
  if (session.isPending) return <Loading />;
  if (session.data) return <Shell user={session.data} />;
  if (!session.error) return <Login />;
  return (
    <div className="mx-auto max-w-lg p-6">
      <Problem error={session.error} retry={session.refetch} />
    </div>
  );
}

const linkClass = ({ isActive: on }: { isActive: boolean }) =>
  `inline-flex items-center gap-2 rounded-full px-3.5 py-2 text-xs font-semibold tracking-wider whitespace-nowrap transition-colors ${
    on
      ? 'bg-ink-900 text-white dark:bg-ink-100 dark:text-ink-900'
      : 'text-ink-600 hover:bg-ink-200/70 hover:text-ink-900 dark:text-ink-300 dark:hover:bg-ink-800 dark:hover:text-white'
  }`;

function Shell({ user }: { user: User }) {
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo(0, 0); // without returning it: in some browsers it is a promise
  }, [pathname]);
  const client = useQueryClient();
  const logout = useAction({
    run: () => api.post('/logout'),
    done: () => {
      clearUploads();
      setSession(client, null);
    },
  });
  const leave = async () => {
    if (isActive(uploads.get()) && !(await ask({ title: t('Uploads in progress'), text: t('If you sign out now, they will be canceled.'), action: t('Sign out') }))) return;
    logout.mutate();
  };
  return (
    <>
      <Arches className="-top-[560px] left-full -translate-x-1/2 opacity-60" />
      <header className="sticky top-0 z-40 border-b border-ink-200/80 bg-paper/90 backdrop-blur-md dark:border-ink-800/90 dark:bg-night/90">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-x-4 gap-y-2 px-4 py-3 sm:px-6">
          <NavLink to="/" className="flex items-center gap-2.5 font-display text-xl font-extrabold tracking-tight">
            <img src={logo} alt="" className="size-7 dark:rounded-lg dark:ring-1 dark:ring-ink-700" />
            Blobgate
          </NavLink>
          {user.admin && (
            <nav aria-label={t('Main')} className="order-last flex w-full gap-1 overflow-x-auto sm:order-none sm:w-auto">
              <NavLink to="/" end={!pathname.startsWith('/apps')} className={({ isActive: on }) => linkClass({ isActive: on || pathname.startsWith('/apps') })}>
                <Boxes className="size-4" /> {t('Apps')}
              </NavLink>
              <NavLink to="/users" className={linkClass}>
                <Users className="size-4" /> {t('Users')}
              </NavLink>
              <NavLink to="/cdns" className={linkClass}>
                <Globe className="size-4" /> {t('CDN')}
              </NavLink>
              <NavLink to="/buckets" className={linkClass}>
                <Database className="size-4" /> {t('Buckets')}
              </NavLink>
              <NavLink to="/settings" className={linkClass}>
                <Settings className="size-4" /> {t('Settings')}
              </NavLink>
            </nav>
          )}
          <div className="flex items-center gap-1">
            <NavLink to="/account" className={linkClass} data-tip={t('My account')}>
              {user.username}
            </NavLink>
            <ThemeToggle />
            <IconButton label={t('Sign out')} onClick={leave} disabled={logout.isPending}>
              <LogOut className="size-4" />
            </IconButton>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 pt-8 pb-32 sm:px-6">
        <ErrorBoundary key={pathname}>
        <Suspense fallback={<Loading />}>
          <Routes>
            <Route path="/" element={<AppsPage user={user} />} />
            <Route path="/apps/:slug/:tab?" element={<AppPage user={user} />} />
            <Route path="/account" element={<AccountPage user={user} />} />
            {user.admin && (
              <>
                <Route path="/users" element={<UsersPage />} />
                <Route path="/users/:id" element={<UserPage me={user} />} />
                <Route path="/cdns" element={<CdnsPage />} />
                <Route path="/buckets" element={<BucketsPage />} />
                <Route path="/settings" element={<SettingsPage />} />
              </>
            )}
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Suspense>
        </ErrorBoundary>
      </main>
      <UploadTray />
    </>
  );
}
