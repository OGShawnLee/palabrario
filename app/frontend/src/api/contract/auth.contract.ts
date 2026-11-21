import type {
  ChangePasswordRequest,
  PublicUserProfile,
  SignInRequest,
  SignUpRequest,
  UpdateProfileRequest,
  UserProfile,
} from "@bindings/palabrario/pkg/models/index.js"

export interface IAuthAPI {
  signIn(req: SignInRequest): Promise<UserProfile>
  signUp(req: SignUpRequest): Promise<UserProfile>
  signOut(): Promise<void>
  getMe(): Promise<UserProfile | null>
  getPublicProfileByUsername(username: string): Promise<PublicUserProfile | null>
  updateProfile(req: UpdateProfileRequest): Promise<UserProfile>
  changePassword(req: ChangePasswordRequest): Promise<void>
  onSessionExpired(callback: (reason: string) => void): () => void
}
