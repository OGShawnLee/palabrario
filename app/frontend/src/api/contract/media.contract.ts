import type { ImageUploadResponse } from "@bindings/palabrario/pkg/models/index.js"

export type MediaCategory = "avatar" | "credentials" | "word" | "sense"

export interface IMediaAPI {
  uploadImage(
    category: MediaCategory,
    filename: string,
    bytes: number[],
  ): Promise<ImageUploadResponse>
}
