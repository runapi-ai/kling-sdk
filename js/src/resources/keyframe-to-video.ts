import type { HttpClient, RequestOptions, PollingOptions } from '@runapi.ai/core';
import { compactParams } from '@runapi.ai/core';
import { pollUntilComplete } from '@runapi.ai/core/internal';
import type { KeyframeToVideoParams, KeyframeToVideoResponse, TaskCreateResponse } from '../types';

const ENDPOINT = '/api/v1/kling/keyframe_to_video';

/** Generate video from ordered Kling 4.0 keyframes. */
export class KeyframeToVideo {
  constructor(private readonly http: HttpClient) {}

  async run(params: KeyframeToVideoParams, options?: RequestOptions & PollingOptions): Promise<KeyframeToVideoResponse> {
    const { id } = await this.create(params, options);
    return pollUntilComplete<KeyframeToVideoResponse>(() => this.get(id, options), {
      maxWaitMs: options?.maxWaitMs,
      pollIntervalMs: options?.pollIntervalMs,
    });
  }

  async create(params: KeyframeToVideoParams, options?: RequestOptions): Promise<TaskCreateResponse> {
    return this.http.request<TaskCreateResponse>('POST', ENDPOINT, { body: compactParams(params), ...options });
  }

  async get(id: string, options?: RequestOptions): Promise<KeyframeToVideoResponse> {
    return this.http.request<KeyframeToVideoResponse>('GET', `${ENDPOINT}/${id}`, { ...options });
  }
}
