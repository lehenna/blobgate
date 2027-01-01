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
import { cx, Feedback, IconButton, Loading, Problem, t, ThemeToggle } from './ui';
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
    <div className="page-problem">
      <Problem error={session.error} retry={session.refetch} />
    </div>
  );
}

const linkClass = ({ isActive: on }: { isActive: boolean }) => cx('nav-link', on && 'nav-link--active');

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
      <Arches at="corner" />
      <header className="topbar">
        <div className="topbar__inner">
          <NavLink to="/" className="brand">
            <img src={logo} alt="" className="brand__logo" />
            Blobgate
          </NavLink>
          {user.admin && (
            <nav aria-label={t('Main')} className="topbar__nav">
              <NavLink to="/" end={!pathname.startsWith('/apps')} className={({ isActive: on }) => linkClass({ isActive: on || pathname.startsWith('/apps') })}>
                <Boxes className="icon" /> {t('Apps')}
              </NavLink>
              <NavLink to="/users" className={linkClass}>
                <Users className="icon" /> {t('Users')}
              </NavLink>
              <NavLink to="/cdns" className={linkClass}>
                <Globe className="icon" /> {t('CDN')}
              </NavLink>
              <NavLink to="/buckets" className={linkClass}>
                <Database className="icon" /> {t('Buckets')}
              </NavLink>
              <NavLink to="/settings" className={linkClass}>
                <Settings className="icon" /> {t('Settings')}
              </NavLink>
            </nav>
          )}
          <div className="topbar__account">
            <NavLink to="/account" className={linkClass} data-tip={t('My account')}>
              {user.username}
            </NavLink>
            <ThemeToggle />
            <IconButton label={t('Sign out')} onClick={leave} disabled={logout.isPending}>
              <LogOut className="icon" />
            </IconButton>
          </div>
        </div>
      </header>
      <main className="page">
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
