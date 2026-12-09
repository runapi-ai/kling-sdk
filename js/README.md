# Kling API JavaScript SDK for RunAPI

The Kling JavaScript SDK is the language-specific package for Kling on RunAPI. Use this package for video generation, animation, and video editing workflows when your application needs request bodies, task status lookup, and consistent RunAPI errors in JavaScript.

This README is the JavaScript package guide inside the public `kling-sdk` repository. For the repository overview, start at `../README.md`; for model details, use https://runapi.ai/models/kling; for API reference, use https://runapi.ai/docs/api/kling/text-to-video; for SDK docs, use https://runapi.ai/docs/resources/sdks.

## Install

```bash
npm install @runapi.ai/kling
```

## Quick start

```typescript
import { KlingClient } from '@runapi.ai/kling';

const client = new KlingClient();
const task = await client.textToVideo.create({
  // Pass the Kling JSON request body from https://runapi.ai/docs/api/kling/text-to-video.
});
const status = await client.textToVideo.get(task.id);
```

## Kling O1 reference media

```typescript
const result = await client.textToVideo.run({
  model: 'kling-o1',
  prompt: 'Keep <<<image_1>>> beside the performer from <<<video_1>>>',
  reference_image_urls: ['https://cdn.runapi.ai/public/samples/portrait.jpg'],
  reference_video_url: 'https://cdn.runapi.ai/public/samples/video.mp4',
  reference_video_type: 'feature',
  preserve_reference_video_audio: true,
  mode: 'pro',
  duration_seconds: 5,
});
```

Number reference images in prompt order as `<<<image_1>>>`, `<<<image_2>>>`, and so on; the optional video is `<<<video_1>>>`. With a video, send at most four images. Do not combine `last_frame_image_url` with reference images or a reference video. A `feature` reference video may be used with the required first frame; `base` cannot be combined with frame inputs. O1 requests are five seconds and keep sound disabled. Pricing and limits: https://runapi.ai/models/kling/o1.

## Kling V3 Omni source-video editing

Use `kling-v3-omni-reference` with `textToVideo` for image-only reference inputs. For a source video, use `editVideo` with either `kling-v3-omni-reference` or `kling-v3-omni-edit`. The reference model keeps sound disabled for source-video requests.

Use `create` when you want to submit a task and return quickly, `get` when you need the latest task state, and `run` when a script should create and poll until completion. In web request handlers, prefer `create` plus webhook or later `get` polling so a worker is not held open.

RunAPI-generated file URLs are temporary. Download and store generated images, videos, audio, or other files in your own durable storage within 7 days; do not treat returned URLs as long-term assets.

## Language notes

Use the TypeScript types in `src/types.ts` and the resource classes under `src/resources` when building video applications. The available resources are `textToImage`, `textToVideo`, `imageToVideo`, `editVideo`, `extendVideo`, `keyframeToVideo`, `referenceToVideo`, `aiAvatar`, and `motionControl`. Keep `RUNAPI_API_KEY` in the environment or your secret manager; never commit API keys or callback secrets.

## Links

- Model page: https://runapi.ai/models/kling
- SDK docs: https://runapi.ai/docs/resources/sdks
- Product docs: https://runapi.ai/docs/api/kling/text-to-video
- Pricing and rate limits: https://runapi.ai/models/kling/3.0
- Provider comparison: https://runapi.ai/providers/kuaishou
- Full catalog: https://runapi.ai/models
- Repository: https://github.com/runapi-ai/kling-sdk

## License

Licensed under the Apache License, Version 2.0.

## Kling 4.0 images

Use the `text_to_image` resource, named `textToImage` in JavaScript, PHP, and Java and `TextToImage` in Go. It supports `kling-v4-image` and `kling-v4-long-image` through create, get, and run. Completed tasks return ordered `images` with download URLs; 8k output is JPEG. Standard image references use `source_image_urls` and named `elements` with `name`, `image_urls`, optional `description`, and optional `tag`. Long images require `skill`: ecommerce uses product `source_image_urls` and optional `length`, while webpage uses optional `style_image_url` and `subject_image_url`. See the [image guide](https://runapi.ai/docs/guides/task-api/kling-images) for constraints and the [model catalog](https://runapi.ai/models/kling) for current pricing.
