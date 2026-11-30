import type { AsyncTaskResponse } from './tasks';
import type { modelValues } from '../contract_gen';

export type KlingTextToImageModel =
  (typeof modelValues.textToImage)[keyof typeof modelValues.textToImage];

export interface KlingImageElement {
  name: string;
  image_urls: string[];
  description?: string;
  tag?: 'character' | 'animal' | 'prop' | 'costume' | 'scene' | 'effect' | 'others';
}

interface ImageCommonParams {
  prompt: string;
  callback_url?: string;
}

interface StandardImageParams extends ImageCommonParams {
  model: typeof modelValues.textToImage.KLING_V4_IMAGE;
  source_image_urls?: string[];
  elements?: KlingImageElement[];
  output_resolution?: '2k' | '4k' | '8k';
  aspect_ratio?: 'auto' | '9:16' | '2:3' | '3:4' | '1:1' | '4:3' | '3:2' | '16:9' | '21:9';
}

export type TextToImageParams =
  | (StandardImageParams & { mode?: 'default'; output_count?: number })
  | (StandardImageParams & { mode: 'series'; output_count: number })
  | (ImageCommonParams & {
      model: typeof modelValues.textToImage.KLING_V4_LONG_IMAGE;
      skill: 'ecommerce';
      source_image_urls: string[];
      length?: 'short' | 'medium' | 'long';
      output_resolution?: '1k' | '2k';
    })
  | (ImageCommonParams & {
      model: typeof modelValues.textToImage.KLING_V4_LONG_IMAGE;
      skill: 'webpage';
      style_image_url?: string;
      subject_image_url?: string;
      output_resolution?: '1k' | '2k';
    });

export interface ImageMetadata { url: string }
export interface TextToImageResponse extends AsyncTaskResponse {
  images?: ImageMetadata[];
  error?: string;
  [key: string]: unknown;
}
export type CompletedTextToImageResponse = TextToImageResponse & {
  status: 'completed';
  images: ImageMetadata[];
};
