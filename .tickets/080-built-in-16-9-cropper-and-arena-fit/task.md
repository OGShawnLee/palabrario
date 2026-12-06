# Ticket 080 — Built-In 16:9 Image Cropper, Server-Side 16:9 Normalization & Arena Grid Fit

## Context
Dictionary images (`word` and `sense` categories) are displayed exclusively in the Multiplayer Arena's `WORD_TO_IMAGE` 2×2 grid (which uses `aspect-video` / 16:9 tiles) and in editor previews. Currently:
- Users can upload arbitrary aspect ratios (portrait/tall/square), causing letterboxing or awkward framing in Arena's 16:9 grid.
- `image-service/internal/processor/processor.go` bounding-box resizes `word` and `sense` up to `800×800` without enforcing 16:9.
- Arena image tiles use `object-contain` in `ArenaRoundResult.vue` and `MatchReplayDialog.vue` (leaving gray bars).

We want **both**:
1. A reusable, zero-dependency monochrome **16:9 pan-and-zoom cropper modal** (`ImageCropDialog.vue`) on the frontend so editors frame the exact subject before upload (mouse + touch/PWA).
2. **Server-side 16:9 center-crop (`800×450` max)** in `image-service` for `word` and `sense` categories as a hard integrity guarantee (keeping `credentials` uncropped up to `800×800` and `avatar` at `400×400`).

## Scope
### Allowed files
- `image-service/internal/processor/processor.go`
- `image-service/internal/processor/processor_test.go`
- `app/frontend/src/components/ui/ImageCropDialog.vue` (new)
- `app/frontend/src/components/editor/LexiconProposalForm.vue`
- `app/frontend/src/components/dictionary/EditWordDialog.vue`
- `app/frontend/src/components/dictionary/EditSenseDialog.vue`
- `app/frontend/src/components/arena/ArenaQuestionStage.vue`
- `app/frontend/src/components/arena/ArenaRoundResult.vue`
- `app/frontend/src/components/arena/MatchReplayDialog.vue`
- `.tickets/080-built-in-16-9-cropper-and-arena-fit/changelog.md`

### Out of scope
- Do NOT add any npm/bun packages (use native HTML5 `<canvas>` + Pointer Events).
- Do NOT edit `core-service/`, `SCHEMA_FINAL.sql`, `app/frontend/uno.config.ts`, or `e2e/e2e_test.go`.
- Do NOT use `window.confirm`, `window.alert`, or `uppercase` CSS classes.
- Do NOT run `git commit` or `git push`.

## Requirements

### 1. Server-Side 16:9 Normalization (`image-service/internal/processor/processor.go`)
- For categories `"word"` and `"sense"`:
  - Center-crop the decoded `image.Image` to exact **16:9** aspect ratio before resizing (compute largest centered 16:9 sub-rect inside `img.Bounds()`, at least `1×1`).
  - Scale down to at most `800×450` (if the cropped 16:9 rect is wider than `800` or taller than `450`, resize to `800×450`; if smaller, preserve its cropped 16:9 size without upscaling).
- Keep `"avatar"` (`400×400` max bounding-box) and `"credentials"` / `"default"` (`800×800` max bounding-box) **unchanged** so academic credentials are never cropped.
- Add unit tests in `processor_test.go` verifying:
  - A tall portrait image (`600×1200`) uploaded with category `"sense"` or `"word"` outputs exact 16:9 dimensions (`600×337` or `<= 800×450` with `abs(w/h - 16/9) < 0.02`).
  - A large landscape image (`1600×1200`) uploaded with category `"sense"` outputs exact `800×450`.
  - A tall portrait image uploaded with category `"credentials"` preserves its original portrait aspect ratio (not cropped to 16:9).

### 2. Reusable 16:9 Monochrome Cropper (`app/frontend/src/components/ui/ImageCropDialog.vue`)
- Built on `AppDialog` (`size="md"`, `title="Crop Image (16:9)"`), strict monochrome (`rounded-none`, `#FAFAFA`/`#FFFFFF`/`#000000`, Sentence case, zero `uppercase`).
- Props:
  - `open` (`defineModel<boolean>("open")`)
  - `file: File | null`
- Emits:
  - `cropped: [payload: { filename: string; bytes: number[] }]`
- Behavior:
  - Loads the selected `File` via `URL.createObjectURL(file)` (revoking object URLs cleanly on close/unmount to avoid memory leaks).
  - Displays a fixed **16:9 (`aspect-video`)** monochrome-bordered crop viewport (`touch-none select-none cursor-grab active:cursor-grabbing`).
  - Supports **pointer drag to pan** (`pointerdown` / `pointermove` / `pointerup` with `setPointerCapture` so mouse + mobile touch both work smoothly) and a **Zoom slider (`1.0` to `3.0`, step `0.05`)** + a `Reset` button.
  - Clamps pan offsets so the image always covers the entire 16:9 frame (no empty gaps/whitespace edges).
  - On **`Crop & Upload`**: draws the exact visible 16:9 region onto an offscreen `<canvas>` (`800×450`, or proportional if source is smaller), exports via `canvas.toBlob(..., "image/jpeg", 0.9)` (or PNG if PNG), converts to `number[]` (`Array.from(new Uint8Array(await blob.arrayBuffer()))`), emits `cropped`, and closes.
  - Shows a clean inline error if the image fails to decode.

### 3. Wire `ImageCropDialog.vue` into All 3 Uploaders
- **`LexiconProposalForm.vue`**, **`EditWordDialog.vue`**, and **`EditSenseDialog.vue`**:
  - When the user picks a file for `"word"` or `"sense"` (after existing size/empty checks), open `<ImageCropDialog>` with that `File` instead of uploading immediately.
  - On `@cropped`, call `api.media.uploadImage(category, payload.filename, payload.bytes)` as before.
  - Update the preview thumbnails in all 3 components to `aspect-video object-cover` so the preview matches the Arena 16:9 tile accurately.

### 4. Arena 16:9 Grid Fit (`object-cover`)
- Update Arena `WORD_TO_IMAGE` image elements in:
  - `app/frontend/src/components/arena/ArenaQuestionStage.vue`
  - `app/frontend/src/components/arena/ArenaRoundResult.vue`
  - `app/frontend/src/components/arena/MatchReplayDialog.vue`
  so all `aspect-video` tiles use `w-full h-full object-cover` (no letterboxing bars).

## Deliverables
- Updated `image-service/` processor + tests, new `ImageCropDialog.vue`, updated uploaders & Arena tiles.
- `.tickets/080-built-in-16-9-cropper-and-arena-fit/changelog.md`.
