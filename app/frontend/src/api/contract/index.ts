import type { IArenaAPI } from "./arena.contract"
import type { IAuthAPI } from "./auth.contract"
import type { ICurationAPI } from "./curation.contract"
import type { IDictionaryAPI } from "./dictionary.contract"
import type { IGovernanceAPI } from "./governance.contract"
import type { IMasteryAPI } from "./mastery.contract"
import type { IMediaAPI } from "./media.contract"
import type { IStudioAPI } from "./studio.contract"

export type { IArenaAPI } from "./arena.contract"
export type { IAuthAPI } from "./auth.contract"
export type { ICurationAPI } from "./curation.contract"
export type { IDictionaryAPI } from "./dictionary.contract"
export type { IGovernanceAPI } from "./governance.contract"
export type { IMasteryAPI } from "./mastery.contract"
export type { IMediaAPI, MediaCategory } from "./media.contract"
export type { IStudioAPI } from "./studio.contract"

export interface IPalabrarioAPI {
  readonly arena: IArenaAPI
  readonly auth: IAuthAPI
  readonly curation: ICurationAPI
  readonly dictionary: IDictionaryAPI
  readonly governance: IGovernanceAPI
  readonly mastery: IMasteryAPI
  readonly media: IMediaAPI
  readonly studio: IStudioAPI
}
