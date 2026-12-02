import {
  browserLocalPersistence,
  isSignInWithEmailLink,
  onAuthStateChanged,
  sendSignInLinkToEmail,
  setPersistence,
  signInWithEmailLink,
  signOut as firebaseSignOut,
  type User,
} from 'firebase/auth'
import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useCallback,
  useState,
  type ReactNode,
} from 'react'

import { useLanguage } from '@/i18n/LanguageContext'
import { ApiError, apiRequest, type TokenProvider } from '@/lib/api'
import { errorText } from '@/lib/api-error'
import { firebaseConfigured, getFirebaseServices } from '@/lib/firebase'
import type { NotificationsUpdate, ProfileData, ReleaseNotesUpdate } from '@/types'

const EMAIL_STORAGE_KEY = 'crown-and-borough.sign-in-email'
const MISSING_EMAIL_ERROR = 'the email used to request the sign-in link is missing'

export type AuthStatus = 'loading' | 'signed-out' | 'signed-in' | 'unconfigured'

interface AuthContextValue extends TokenProvider {
  status: AuthStatus
  user: User | null
  profile: ProfileData | null
  profileLoading: boolean
  profileError: string | null
  authError: string | null
  /**
   * Whether the verified ID token carries the `admin` claim; null while the
   * claims are being read, so a screen can wait instead of bouncing the user.
   */
  isAdmin: boolean | null
  sendSignInLink: (email: string, redirectPath?: string) => Promise<void>
  completeSignIn: (href?: string, email?: string) => Promise<boolean>
  updateProfile: (displayName: string) => Promise<ProfileData>
  updateReleaseNotes: (update: ReleaseNotesUpdate) => Promise<ProfileData>
  updateNotifications: (update: NotificationsUpdate) => Promise<ProfileData>
  refreshProfile: () => Promise<ProfileData | null>
  signOut: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

function redirectPathFromHref(href: string): string | null {
  try {
    return new URL(href).searchParams.get('redirect')
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const services = getFirebaseServices()
  const { t } = useLanguage()
  // The latest translator, read when an error lands: a language switch must not
  // refetch the profile.
  const translator = useRef(t)
  translator.current = t
  const errorMessage = useCallback(
    (error: unknown) =>
      errorText(error, translator.current, translator.current('error.authFailed')),
    [],
  )
  const [user, setUser] = useState<User | null>(null)
  const [authReady, setAuthReady] = useState(!services)
  const [authError, setAuthError] = useState<string | null>(null)
  const [profile, setProfile] = useState<ProfileData | null>(null)
  const [profileLoading, setProfileLoading] = useState(Boolean(services))
  const [profileError, setProfileError] = useState<string | null>(null)
  const [isAdmin, setIsAdmin] = useState<boolean | null>(null)

  useEffect(() => {
    if (!services) return

    let active = true
    let unsubscribe: () => void = () => undefined
    void setPersistence(services.auth, browserLocalPersistence)
      .then(() => {
        if (!active) return
        unsubscribe = onAuthStateChanged(services.auth, (nextUser) => {
          if (!active) return
          setUser(nextUser)
          setAuthReady(true)
        })
      })
      .catch((error: unknown) => {
        if (!active) return
        setAuthError(errorMessage(error))
        setAuthReady(true)
      })

    return () => {
      active = false
      unsubscribe()
    }
  }, [errorMessage, services])

  // The admin claim only unlocks the screen: every admin route checks it again
  // on the server. It is read from the cached token, so a claim granted
  // while signed in shows up after the token renews.
  useEffect(() => {
    let active = true
    setIsAdmin(null)
    if (!user || typeof user.getIdTokenResult !== 'function') {
      setIsAdmin(false)
      return
    }
    void user
      .getIdTokenResult()
      .then((result) => {
        if (active) setIsAdmin(result.claims.admin === true)
      })
      .catch(() => {
        if (active) setIsAdmin(false)
      })
    return () => {
      active = false
    }
  }, [user])

  const getIdToken = useCallback(async () => {
    if (!user) return null
    return user.getIdToken()
  }, [user])

  const refreshProfile = useCallback(async (): Promise<ProfileData | null> => {
    if (!user) {
      setProfile(null)
      return null
    }
    setProfileLoading(true)
    setProfileError(null)
    try {
      const response = await apiRequest<{ player: ProfileData }>(
        { getIdToken },
        '/api/auth/me',
      )
      setProfile(response.player)
      return response.player
    } catch (error) {
      setProfileError(errorMessage(error))
      if (error instanceof ApiError && error.status === 401 && services) {
        await firebaseSignOut(services.auth).catch(() => undefined)
      }
      throw error
    } finally {
      setProfileLoading(false)
    }
  }, [errorMessage, getIdToken, services, user])

  useEffect(() => {
    if (!authReady) return
    if (!user) {
      setProfile(null)
      setProfileLoading(false)
      return
    }
    void refreshProfile().catch(() => undefined)
  }, [authReady, refreshProfile, user])

  const sendSignInLink = useCallback(
    async (email: string, redirectPath?: string) => {
      if (!services) throw new Error('Firebase is not configured')
      const destination =
        redirectPath ?? `${window.location.pathname}${window.location.search}`
      const continuation = new URL('/finish', window.location.origin)
      if (destination && destination !== '/') {
        continuation.searchParams.set('redirect', destination)
      }
      await sendSignInLinkToEmail(services.auth, email, {
        url: continuation.toString(),
        handleCodeInApp: true,
      })
      window.localStorage.setItem(EMAIL_STORAGE_KEY, email)
      window.sessionStorage.setItem(EMAIL_STORAGE_KEY, email)
    },
    [services],
  )

  const completeSignIn = useCallback(
    async (href = window.location.href, emailOverride?: string): Promise<boolean> => {
      if (!services || !isSignInWithEmailLink(services.auth, href)) return false
      const email =
        emailOverride?.trim() ||
        window.sessionStorage.getItem(EMAIL_STORAGE_KEY) ||
        window.localStorage.getItem(EMAIL_STORAGE_KEY)
      if (!email) throw new Error(MISSING_EMAIL_ERROR)
      const credential = await signInWithEmailLink(services.auth, email, href)
      // Custom claims are assigned outside the browser. Force the first token
      // refresh so a newly granted game_creator claim is used immediately.
      await credential.user.getIdToken(true)
      window.localStorage.removeItem(EMAIL_STORAGE_KEY)
      window.sessionStorage.removeItem(EMAIL_STORAGE_KEY)
      return true
    },
    [services],
  )

  const updateProfile = useCallback(
    async (displayName: string): Promise<ProfileData> => {
      const response = await apiRequest<{ player: ProfileData }>(
        { getIdToken },
        '/api/auth/me',
        {
          method: 'PUT',
          body: JSON.stringify({ displayName }),
        },
      )
      setProfile(response.player)
      setProfileError(null)
      return response.player
    },
    [getIdToken],
  )

  const updateReleaseNotes = useCallback(
    async (update: ReleaseNotesUpdate): Promise<ProfileData> => {
      const response = await apiRequest<{ player: ProfileData }>(
        { getIdToken },
        '/api/auth/me/release-notes',
        {
          method: 'PUT',
          body: JSON.stringify(update),
        },
      )
      setProfile(response.player)
      return response.player
    },
    [getIdToken],
  )

  const updateNotifications = useCallback(
    async (update: NotificationsUpdate): Promise<ProfileData> => {
      const response = await apiRequest<{ player: ProfileData }>(
        { getIdToken },
        '/api/auth/me/notifications',
        {
          method: 'PUT',
          body: JSON.stringify(update),
        },
      )
      setProfile(response.player)
      return response.player
    },
    [getIdToken],
  )

  const signOut = useCallback(async () => {
    if (!services) return
    await firebaseSignOut(services.auth)
    setProfile(null)
  }, [services])

  const value = useMemo<AuthContextValue>(
    () => ({
      status: !firebaseConfigured
        ? 'unconfigured'
        : !authReady
          ? 'loading'
          : user
            ? 'signed-in'
            : 'signed-out',
      user,
      profile,
      profileLoading,
      profileError,
      authError,
      isAdmin,
      getIdToken,
      sendSignInLink,
      completeSignIn,
      updateProfile,
      updateReleaseNotes,
      updateNotifications,
      refreshProfile,
      signOut,
    }),
    [
      authError,
      authReady,
      completeSignIn,
      getIdToken,
      isAdmin,
      profile,
      profileError,
      profileLoading,
      refreshProfile,
      sendSignInLink,
      signOut,
      updateNotifications,
      updateProfile,
      updateReleaseNotes,
      user,
    ],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth must be used inside AuthProvider')
  return context
}

export { MISSING_EMAIL_ERROR, redirectPathFromHref }
