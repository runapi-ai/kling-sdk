import type { HttpClient, RequestOptions, PollingOptions } from '@runapi.ai/core';
import { compactParams } from '@runapi.ai/core';
import { pollUntilComplete } from '@runapi.ai/core/internal';
import type { ReferenceToVideoParams, ReferenceToVideoResponse, TaskCreateResponse } from '../types';

const ENDPOINT = '/api/v1/kling/reference_to_video';

/** Generate video from Kling 4.0 image, video, subject, and voice references. */
export class ReferenceToVideo {
  constructor(private readonly http: HttpClient) {}

  async run(params: ReferenceToVideoParams, options?: RequestOptions & PollingOptions): Promise<ReferenceToVideoResponse> {
    const { id } = await this.create(params, options);
    return pollUntilComplete<ReferenceToVideoResponse>(() => this.get(id, options), {
      maxWaitMs: options?.maxWaitMs,
      pollIntervalMs: options?.pollIntervalMs,
    });
  }

  async create(params: ReferenceToVideoParams, options?: RequestOptions): Promise<TaskCreateResponse> {
    return this.http.request<TaskCreateResponse>('POST', ENDPOINT, { body: compactParams(params), ...options });
  }

  async get(id: string, options?: RequestOptions): Promise<ReferenceToVideoResponse> {
    return this.http.request<ReferenceToVideoResponse>('GET', `${ENDPOINT}/${id}`, { ...options });
  }
}
