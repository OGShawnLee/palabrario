import type { IPalabrarioAPI } from "@/api/contract"
import { WailsArenaAdapter } from "./arena.wails"
import { WailsAuthAdapter } from "./auth.wails"
import { WailsCurationAdapter } from "./curation.wails"
import { WailsDictionaryAdapter } from "./dictionary.wails"
import { WailsGovernanceAdapter } from "./governance.wails"
import { WailsMasteryAdapter } from "./mastery.wails"
import { WailsMediaAdapter } from "./media.wails"
import { WailsStudioAdapter } from "./studio.wails"

export class WailsAdapter implements IPalabrarioAPI {
  readonly arena = new WailsArenaAdapter()
  readonly auth = new WailsAuthAdapter()
  readonly curation = new WailsCurationAdapter()
  readonly dictionary = new WailsDictionaryAdapter()
  readonly governance = new WailsGovernanceAdapter()
  readonly mastery = new WailsMasteryAdapter()
  readonly media = new WailsMediaAdapter()
  readonly studio = new WailsStudioAdapter()
}
