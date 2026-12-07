import type { IAuthAPI } from "@/api/contract/auth.contract"
import type {
  AuthResponse,
  ChangePasswordRequest,
  PublicUserProfile,
  SignInRequest,
  SignUpRequest,
  UpdateProfileRequest,
  UserProfile,
} from "@bindings/palabrario/pkg/models/index.js"
import {
  clearSessionTokens,
  getAccessToken,
  getRefreshToken,
  HTTPAPIError,
  refreshSessionSingleFlight,
  requestJSON,
  subscribeSessionExpired,
  updateSessionTokens,
} from "./http.client"

type UpdateProfileResponse =
  | UserProfile
  | {
      user: UserProfile
      token?: string
      access_token?: string
      refresh_token?: string
    }

function isAuthEnvelope(
  payload: UpdateProfileResponse,
): payload is {
  user: UserProfile
  token?: string
  access_token?: string
  refresh_token?: string
} {
  return (
    typeof payload === "object" &&
    payload !== null &&
    "user" in payload &&
    payload.user !== undefined
  )
}

export class HTTPAuthAdapter implements IAuthAPI {
  async signIn(req: SignInRequest): Promise<UserProfile> {
    const authResp = await requestJSON<AuthResponse>("/api/v1/auth/sign-in", {
      method: "POST",
      body: JSON.stringify(req),
      skipAuth: true,
      retryOnUnauthorized: false,
    })
    await updateSessionTokens(authResp.token ?? "", authResp.refresh_token ?? "")
    return authResp.user
  }

  async signUp(req: SignUpRequest): Promise<UserProfile> {
    const authResp = await requestJSON<AuthResponse>("/api/v1/auth/sign-up", {
      method: "POST",
      body: JSON.stringify(req),
      skipAuth: true,
      retryOnUnauthorized: false,
    })
    await updateSessionTokens(authResp.token ?? "", authResp.refresh_token ?? "")
    return authResp.user
  }

  async signOut(): Promise<void> {
    const refreshToken = await getRefreshToken()
    try {
      if (refreshToken) {
        await requestJSON<void>("/api/v1/auth/sign-out", {
          method: "POST",
          body: JSON.stringify({ refresh_token: refreshToken }),
          skipAuth: true,
          retryOnUnauthorized: false,
        })
      }
    } catch {
      // Sign-out revocation is best-effort; local tokens are always cleared.
    } finally {
      await clearSessionTokens()
    }
  }

  private async fetchMeProfile(): Promise<UserProfile | null> {
    try {
      return await requestJSON<UserProfile>("/api/v1/auth/me", {
        method: "GET",
      })
    } catch (err) {
      if (err instanceof HTTPAPIError && (err.status === 401 || err.status === 403)) {
        return null
      }
      throw err
    }
  }

  async getMe(): Promise<UserProfile | null> {
    const access = getAccessToken()
    const refresh = await getRefreshToken()
    if (!access && !refresh) {
      return null
    }

    if (!access && refresh) {
      try {
        const authResp = await refreshSessionSingleFlight("")
        if (authResp?.user) {
          return authResp.user
        }
      } catch (err) {
        if (err instanceof HTTPAPIError && (err.status === 401 || err.status === 403)) {
          return null
        }
        throw err
      }
    }

    return this.fetchMeProfile()
  }

  async getPublicProfileByUsername(username: string): Promise<PublicUserProfile | null> {
    try {
      return await requestJSON<PublicUserProfile>(
        `/api/v1/users/u/${encodeURIComponent(username)}`,
        {
          method: "GET",
        },
      )
    } catch (err) {
      if (err instanceof HTTPAPIError && err.status === 404) {
        return null
      }
      throw err
    }
  }

  async updateProfile(req: UpdateProfileRequest): Promise<UserProfile> {
    const payload = await requestJSON<UpdateProfileResponse>("/api/v1/users/me", {
      method: "PUT",
      body: JSON.stringify(req),
    })

    if (isAuthEnvelope(payload)) {
      const nextAccess = payload.token ?? payload.access_token ?? getAccessToken()
      const nextRefresh = payload.refresh_token ?? (await getRefreshToken())
      await updateSessionTokens(nextAccess, nextRefresh)
      return payload.user
    }

    // Rotate access token after profile updates so JWT claims (e.g. AnchorDialect) stay in sync.
    if (await getRefreshToken()) {
      try {
        await refreshSessionSingleFlight()
      } catch {
        // Best-effort rotation; profile update already succeeded.
      }
    }

    return payload
  }

  async changePassword(req: ChangePasswordRequest): Promise<void> {
    await requestJSON<void>("/api/v1/users/me/password", {
      method: "PUT",
      body: JSON.stringify(req),
    })
  }

  onSessionExpired(callback: (reason: string) => void): () => void {
    return subscribeSessionExpired(callback)
  }
}
