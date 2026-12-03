import type { IMediaAPI, MediaCategory } from "@/api/contract/media.contract"
import type { ImageUploadResponse } from "@bindings/palabrario/pkg/models/index.js"
import { requestJSON } from "./http.client"

const VALID_CATEGORIES = new Set<MediaCategory>(["avatar", "credentials", "word", "sense"])

export class HTTPMediaAdapter implements IMediaAPI {
  async uploadImage(
    category: MediaCategory,
    filename: string,
    bytes: number[],
  ): Promise<ImageUploadResponse> {
    const trimmedCategory = category.trim() as MediaCategory
    if (!VALID_CATEGORIES.has(trimmedCategory)) {
      throw new Error("Invalid category; must be 'avatar', 'credentials', 'word', or 'sense'.")
    }

    const cleanFilename = filename.trim() || "image.webp"
    const uint8 = new Uint8Array(bytes)
    const blob = new Blob([uint8])

    const formData = new FormData()
    formData.append("category", trimmedCategory)
    formData.append("file", blob, cleanFilename)

    return requestJSON<ImageUploadResponse>("/api/v1/images/upload", {
      baseUrl: "image",
      method: "POST",
      body: formData,
    })
  }
}
