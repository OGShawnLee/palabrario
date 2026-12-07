import type { IMediaAPI, MediaCategory } from "@/api/contract/media.contract"
import * as Wails from "@bindings/palabrario/app/app.js"
import type { ImageUploadResponse } from "@bindings/palabrario/pkg/models/index.js"

function bytesToBase64(bytes: number[]): string {
  const uint8 = new Uint8Array(bytes)
  const chunkSize = 0x8000
  let binary = ""
  for (let i = 0; i < uint8.length; i += chunkSize) {
    const slice = uint8.subarray(i, i + chunkSize)
    binary += String.fromCodePoint(...slice)
  }
  return btoa(binary)
}

export class WailsMediaAdapter implements IMediaAPI {
  async uploadImage(
    category: MediaCategory,
    filename: string,
    bytes: number[],
  ): Promise<ImageUploadResponse> {
    const res = await Wails.UploadImage(category, filename, bytesToBase64(bytes))
    if (!res) {
      throw new Error("Could not upload image.")
    }
    return res
  }
}
