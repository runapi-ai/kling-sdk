import { describe, expect, it, vi } from 'vitest';
import type { HttpClient } from '@runapi.ai/core';
import { KlingClient } from '../../src/client';

describe('textToImage', () => {
  it('sends series references unchanged and returns ordered JPEG/PNG images', async () => {
    const request = vi.fn().mockResolvedValueOnce({ id: 'images' }).mockResolvedValueOnce({
      id: 'images', status: 'completed', images: [{ url: 'https://file.runapi.ai/first.jpg' }, { url: 'https://file.runapi.ai/second.png' }],
    });
    const http: HttpClient = { request };
    const { TextToImage } = await import('../../src/resources/text-to-image');
    const params = {
      model: 'kling-v4-image', prompt: '@Hero beside @image_1', mode: 'series', output_count: 2, output_resolution: '8k',
      source_image_urls: ['https://cdn.runapi.ai/public/samples/image.jpg'],
      elements: [{ name: 'Hero', image_urls: ['https://cdn.runapi.ai/public/samples/portrait.jpg', 'https://cdn.runapi.ai/public/samples/image-to-video.jpg'], tag: 'character' }],
    } satisfies import('../../src/types').TextToImageParams;
    const result = await new TextToImage(http).run(params);
    expect(request).toHaveBeenNthCalledWith(1, 'POST', '/api/v1/kling/text_to_image', { body: params });
    expect(request).toHaveBeenNthCalledWith(2, 'GET', '/api/v1/kling/text_to_image/images', {});
    expect(result.images.map(image => image.url)).toEqual(['https://file.runapi.ai/first.jpg', 'https://file.runapi.ai/second.png']);
  });
  it('exposes the resource and sends webpage references without ecommerce length', async () => {
    const client = new KlingClient({ apiKey: 'test' });
    expect(client.textToImage).toBeDefined();
    const request = vi.fn().mockResolvedValue({ id: 'webpage' });
    const { TextToImage } = await import('../../src/resources/text-to-image');
    const params = { model: 'kling-v4-long-image', prompt: '@style landing page', skill: 'webpage', style_image_url: 'https://cdn.runapi.ai/public/samples/image.jpg' } satisfies import('../../src/types').TextToImageParams;
    await new TextToImage({ request }).create(params);
    expect(request).toHaveBeenCalledWith('POST', '/api/v1/kling/text_to_image', { body: params });
  });
});
