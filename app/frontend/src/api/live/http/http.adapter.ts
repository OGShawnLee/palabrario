import type {
  IArenaAPI,
  IAuthAPI,
  ICurationAPI,
  IDictionaryAPI,
  IGovernanceAPI,
  IMasteryAPI,
  IMediaAPI,
  IPalabrarioAPI,
  IStudioAPI,
} from "@/api/contract"
import { HTTPArenaAdapter } from "./arena.http"
import { HTTPAuthAdapter } from "./auth.http"
import { HTTPCurationAdapter } from "./curation.http"
import { HTTPDictionaryAdapter } from "./dictionary.http"
import { HTTPGovernanceAdapter } from "./governance.http"
import { HTTPMasteryAdapter } from "./mastery.http"
import { HTTPMediaAdapter } from "./media.http"
import { HTTPStudioAdapter } from "./studio.http"

export class HTTPAdapter implements IPalabrarioAPI {
  readonly arena: IArenaAPI = new HTTPArenaAdapter()
  readonly auth: IAuthAPI = new HTTPAuthAdapter()
  readonly curation: ICurationAPI = new HTTPCurationAdapter()
  readonly dictionary: IDictionaryAPI = new HTTPDictionaryAdapter()
  readonly governance: IGovernanceAPI = new HTTPGovernanceAdapter()
  readonly mastery: IMasteryAPI = new HTTPMasteryAdapter()
  readonly media: IMediaAPI = new HTTPMediaAdapter()
  readonly studio: IStudioAPI = new HTTPStudioAdapter()
}
