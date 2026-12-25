import { type ReactNode } from 'react'
import {
  BrowserRouter,
  Link,
  Navigate,
  Outlet,
  Route,
  NavLink,
  Routes,
  useLocation,
  useNavigate,
} from 'react-router-dom'

import { AuthProvider, useAuth } from '@/auth/AuthProvider'
import { MeubleSprite } from '@/components/MapHeraldry'
import { ReleaseNotesDialog } from '@/components/ReleaseNotesDialog'
import { Seal } from '@/components/Seal'
import { Alert } from '@/components/ui/alert'
import { FinishPage, ProfilePage, SignInPage } from '@/online/AuthPages'
import { GamePage } from '@/online/GamePage'
import { AdminPage } from '@/online/AdminPage'
import { HomePage } from '@/online/HomePage'
import { JoinPage } from '@/online/JoinPage'
import { InfoPage, type InfoPageKind } from '@/components/InfoPage'
import { BugReportButton } from '@/components/BugReportDialog'
import { DiscordLink } from '@/components/DiscordLink'
import { GithubLink } from '@/components/GithubLink'
import { LanguageSwitcher } from '@/components/LanguageSwitcher'
import { VersionBadge } from '@/components/VersionBadge'
import { Button } from '@/components/ui/button'
import { useLanguage } from '@/i18n/LanguageContext'
import { firebaseConfigured } from '@/lib/firebase'
import { useIsDesktop } from '@/lib/use-media-query'

function OnlineHeader() {
  const { isAdmin, profile, signOut, status } = useAuth()
  const signedIn = status === 'signed-in'
  // While the session restores, show neither button: a signed-in visitor would
  // otherwise see "Sign in" flash on a reload of a public page.
  const signedOut = status === 'signed-out'
  const { t } = useLanguage()
  const navigate = useNavigate()

  const handleSignOut = async () => {
    await signOut()
    navigate('/signin', { replace: true })
  }

  return (
    <header className="z-30 shrink-0 border-b border-line/60 bg-paper-50/95 px-3 py-2 shadow-sm backdrop-blur-sm sm:px-6 lg:sticky lg:top-0">
      <div className="mx-auto flex max-w-[1500px] flex-wrap items-center justify-between gap-2 sm:gap-4">
        <Link to="/" className="flex items-center gap-2.5" aria-label="Crown & Borough">
          <Seal className="size-9 sm:size-11" />
          <span>
            <span className="block font-display text-base font-semibold tracking-tight sm:text-xl">
              Crown &amp; Borough
            </span>
            <span className="hidden text-2xs label-caps text-ink-500 min-[420px]:block">
              {t('app.tagline')}
            </span>
            <VersionBadge />
          </span>
        </Link>
        <div className="flex flex-wrap items-center gap-2 sm:gap-3">
          <nav aria-label={t('nav.primary')} className="flex items-center gap-1">
            <NavLink
              to="/rules"
              className={({ isActive }) =>
                `rounded-md px-2.5 py-1.5 text-sm font-semibold transition ${isActive ? 'bg-paper-100 text-brass-700 shadow-sm' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`
              }
            >
              {t('nav.rules')}
            </NavLink>
            <NavLink
              to="/codex"
              className={({ isActive }) =>
                `rounded-md px-2.5 py-1.5 text-sm font-semibold transition ${isActive ? 'bg-paper-100 text-brass-700 shadow-sm' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`
              }
            >
              {t('nav.codex')}
            </NavLink>
            <NavLink
              to="/faq"
              className={({ isActive }) =>
                `rounded-md px-2.5 py-1.5 text-sm font-semibold transition ${isActive ? 'bg-paper-100 text-brass-700 shadow-sm' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`
              }
            >
              {t('nav.faq')}
            </NavLink>
            <NavLink
              to="/credits"
              className={({ isActive }) =>
                `rounded-md px-2.5 py-1.5 text-sm font-semibold transition ${isActive ? 'bg-paper-100 text-brass-700 shadow-sm' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`
              }
            >
              {t('nav.credits')}
            </NavLink>
            {isAdmin && (
              <NavLink
                to="/admin"
                className={({ isActive }) =>
                  `rounded-md px-2.5 py-1.5 text-sm font-semibold transition ${isActive ? 'bg-paper-100 text-brass-700 shadow-sm' : 'text-ink-500 hover:bg-paper-100 hover:text-ink-900'}`
                }
              >
                {t('admin.nav')}
              </NavLink>
            )}
          </nav>
          {signedIn && profile && (
            <Link
              to="/profile"
              className="max-w-32 truncate rounded-md px-2 py-1 text-sm font-medium text-ink-700 underline-offset-4 hover:text-brass-700 hover:underline sm:max-w-none"
            >
              {profile.displayName || profile.email}
            </Link>
          )}
          <LanguageSwitcher />
          {signedIn && <BugReportButton />}
          <DiscordLink />
          <GithubLink />
          {signedIn && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => void handleSignOut()}
            >
              {t('auth.signOut')}
            </Button>
          )}
          {signedOut && (
            <Button asChild variant="outline" size="sm">
              <Link to="/signin">{t('auth.signIn')}</Link>
            </Button>
          )}
        </div>
      </div>
    </header>
  )
}

export function OnlineFrame({ children }: { children: ReactNode }) {
  const { language } = useLanguage()
  const location = useLocation()
  const isGame = /^\/games\//.test(location.pathname)
  const desktop = useIsDesktop()
  return (
    <div
      lang={language}
      className={`flex flex-col bg-paper-200 text-ink-900 ${
        isGame ? 'h-dvh overflow-hidden' : 'min-h-dvh'
      }`}
    >
      <MeubleSprite />
      {/* On phones a game keeps a single bar: its own (charte § Téléphone). */}
      {(!isGame || desktop) && <OnlineHeader />}
      <main
        className={
          isGame
            ? 'flex w-full min-h-0 flex-1 flex-col overflow-hidden'
            : 'mx-auto flex w-full min-h-0 max-w-[1500px] flex-1 flex-col p-3 sm:p-4 lg:p-6'
        }
      >
        {children}
      </main>
    </div>
  )
}

function RequireAuth() {
  const { status, authError } = useAuth()
  const { t } = useLanguage()
  const location = useLocation()

  if (status === 'loading') {
    return (
      <div className="flex min-h-screen items-center justify-center bg-paper-200 px-6 text-center">
        <p className="font-display text-lg italic text-ink-500">
          {authError ?? t('online.loading')}
        </p>
      </div>
    )
  }
  if (status !== 'signed-in') {
    const redirect = `${location.pathname}${location.search}`
    return <Navigate to={`/signin?redirect=${encodeURIComponent(redirect)}`} replace />
  }
  return <Outlet />
}

function RequireProfile() {
  const { profile, profileLoading, profileError } = useAuth()
  const location = useLocation()

  if (profileLoading) {
    return (
      <OnlineFrame>
        <p className="py-20 text-center font-display text-lg italic text-ink-500">
          Loading profile...
        </p>
      </OnlineFrame>
    )
  }
  if (profileError && !profile) {
    return (
      <OnlineFrame>
        <Alert role="alert" className="mx-auto max-w-xl">
          {profileError}
        </Alert>
      </OnlineFrame>
    )
  }
  if (!profile?.displayName.trim()) {
    const redirect = `${location.pathname}${location.search}`
    return <Navigate to={`/profile?redirect=${encodeURIComponent(redirect)}`} replace />
  }
  return (
    <>
      <Outlet />
      <ReleaseNotesDialog />
    </>
  )
}

function ProfileRoute() {
  return (
    <OnlineFrame>
      <ProfilePage />
    </OnlineFrame>
  )
}

function SignInRoute() {
  return (
    <div className="min-h-screen bg-paper-200 px-4 py-8 text-ink-900 sm:px-6 sm:py-16">
      <SignInPage />
    </div>
  )
}

function FinishRoute() {
  return (
    <div className="min-h-screen bg-paper-200 px-4 py-8 text-ink-900 sm:px-6 sm:py-16">
      <FinishPage />
    </div>
  )
}

function JoinRoute() {
  return (
    <OnlineFrame>
      <JoinPage />
    </OnlineFrame>
  )
}

function GameRoute() {
  return (
    <OnlineFrame>
      <GamePage />
    </OnlineFrame>
  )
}

function InfoRoute({ kind }: { kind: InfoPageKind }) {
  return (
    <OnlineFrame>
      <InfoPage kind={kind} />
    </OnlineFrame>
  )
}

export function OnlineRoutes() {
  return (
    <Routes>
      <Route path="/signin" element={<SignInRoute />} />
      <Route path="/finish" element={<FinishRoute />} />
      <Route path="/rules" element={<InfoRoute kind="rules" />} />
      <Route path="/codex" element={<InfoRoute kind="codex" />} />
      <Route path="/faq" element={<InfoRoute kind="faq" />} />
      <Route path="/credits" element={<InfoRoute kind="credits" />} />
      <Route element={<RequireAuth />}>
        <Route path="/profile" element={<ProfileRoute />} />
        <Route element={<RequireProfile />}>
          <Route
            path="/"
            element={
              <OnlineFrame>
                <HomePage />
              </OnlineFrame>
            }
          />
          <Route path="/join" element={<JoinRoute />} />
          <Route
            path="/admin"
            element={
              <OnlineFrame>
                <AdminPage />
              </OnlineFrame>
            }
          />
          <Route path="/games/:gameId" element={<GameRoute />} />
        </Route>
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export function OnlineApp() {
  const { t } = useLanguage()
  if (!firebaseConfigured) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-paper-200 px-6 text-center text-ink-900">
        <div className="max-w-md space-y-3">
          <h1 className="font-display text-3xl font-semibold">
            {t('online.configTitle')}
          </h1>
          <p className="text-sm text-ink-500">{t('online.configDescription')}</p>
        </div>
      </div>
    )
  }
  return (
    <AuthProvider>
      <BrowserRouter>
        <OnlineRoutes />
      </BrowserRouter>
    </AuthProvider>
  )
}
