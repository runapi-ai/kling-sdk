// Package kling provides the Kling video API client.
//
//	client, err := kling.NewClient(option.WithAPIKey("sk-your-api-key"))
//	result, err := client.TextToVideo.Run(ctx, kling.TextToVideoParams{
//	    Model: kling.ModelKling30, Prompt: "A cat walking through a garden",
//	})
package kling

import (
	"context"

	"github.com/runapi-ai/core-sdk/go/base"
	"github.com/runapi-ai/core-sdk/go/core"
	"github.com/runapi-ai/core-sdk/go/option"
)

const (
	textToImagePath      = "/api/v1/kling/text_to_image"
	textToVideoPath      = "/api/v1/kling/text_to_video"
	imageToVideoPath     = "/api/v1/kling/image_to_video"
	aiAvatarPath         = "/api/v1/kling/ai_avatar"
	motionControlPath    = "/api/v1/kling/motion_control"
	extendVideoPath      = "/api/v1/kling/extend_video"
	editVideoPath        = "/api/v1/kling/edit_video"
	keyframeToVideoPath  = "/api/v1/kling/keyframe_to_video"
	referenceToVideoPath = "/api/v1/kling/reference_to_video"
)

// Client provides Kling video generation, AI avatar lip-sync, and motion control.
type Client struct {
	base.Base
	TextToImage      *TextToImage
	TextToVideo      *TextToVideo
	ImageToVideo     *ImageToVideo
	AiAvatar         *AiAvatar
	MotionControl    *MotionControl
	ExtendVideo      *ExtendVideo
	EditVideo        *EditVideo
	KeyframeToVideo  *KeyframeToVideo
	ReferenceToVideo *ReferenceToVideo
}

// NewClient creates a Kling client with the given options.
func NewClient(opts ...option.ClientOption) (*Client, error) {
	resolved, err := option.ResolveClientOptions(opts...)
	if err != nil {
		return nil, err
	}
	httpClient, err := core.NewHTTPClient(resolved)
	if err != nil {
		return nil, err
	}
	return NewClientWithHTTP(httpClient), nil
}

// NewClientWithHTTP creates a Kling client with a pre-configured HTTP transport.
func NewClientWithHTTP(httpClient core.HTTPClient) *Client {
	return &Client{
		Base:             base.New(httpClient),
		TextToImage:      &TextToImage{http: httpClient},
		TextToVideo:      &TextToVideo{http: httpClient},
		ImageToVideo:     &ImageToVideo{http: httpClient},
		AiAvatar:         &AiAvatar{http: httpClient},
		MotionControl:    &MotionControl{http: httpClient},
		ExtendVideo:      &ExtendVideo{http: httpClient},
		EditVideo:        &EditVideo{http: httpClient},
		KeyframeToVideo:  &KeyframeToVideo{http: httpClient},
		ReferenceToVideo: &ReferenceToVideo{http: httpClient},
	}
}

// KeyframeToVideo generates video from an ordered set of keyframes.
type KeyframeToVideo struct{ http core.HTTPClient }

func (r *KeyframeToVideo) Create(ctx context.Context, params KeyframeToVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, keyframeToVideoPath, core.CompactParams(params), requestOptions)
}

func (r *KeyframeToVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToVideoResponse](ctx, r.http, core.ResourcePath(keyframeToVideoPath, id), requestOptions)
}

func (r *KeyframeToVideo) Run(ctx context.Context, params KeyframeToVideoParams, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// ReferenceToVideo generates video from image, video, element, and voice references.
type ReferenceToVideo struct{ http core.HTTPClient }

func (r *ReferenceToVideo) Create(ctx context.Context, params ReferenceToVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, referenceToVideoPath, core.CompactParams(params), requestOptions)
}

func (r *ReferenceToVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToVideoResponse](ctx, r.http, core.ResourcePath(referenceToVideoPath, id), requestOptions)
}

func (r *ReferenceToVideo) Run(ctx context.Context, params ReferenceToVideoParams, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// ExtendVideo continues a completed Kling V2.5 Turbo video.
type ExtendVideo struct{ http core.HTTPClient }

func (r *ExtendVideo) Create(ctx context.Context, params ExtendVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, extendVideoPath, body, requestOptions)
}

func (r *ExtendVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToVideoResponse](ctx, r.http, core.ResourcePath(extendVideoPath, id), requestOptions)
}

func (r *ExtendVideo) Run(ctx context.Context, params ExtendVideoParams, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// EditVideo edits a source video with the selected Kling model.
type EditVideo struct{ http core.HTTPClient }

// Create submits an edit-video task and returns immediately with a task id.
func (r *EditVideo) Create(ctx context.Context, params EditVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, editVideoPath, body, requestOptions)
}

// Get fetches the current status of an edit-video task by id.
func (r *EditVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToVideoResponse](ctx, r.http, core.ResourcePath(editVideoPath, id), requestOptions)
}

// Run submits an edit-video task and polls until it completes.
func (r *EditVideo) Run(ctx context.Context, params EditVideoParams, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// TextToVideo generates video from a text prompt. Supports multi-shot mode, first/last frame images,
// sound generation, and Kling elements on [ModelKling30]; negative prompts and cfg_scale on V2.x models.
type TextToVideo struct{ http core.HTTPClient }

// Create submits a text-to-video task and returns immediately with a task id.
func (r *TextToVideo) Create(ctx context.Context, params TextToVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, textToVideoPath, body, requestOptions)
}

// Get fetches the current status of a text-to-video task by id.
func (r *TextToVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToVideoResponse](ctx, r.http, core.ResourcePath(textToVideoPath, id), requestOptions)
}

// Run submits a text-to-video task and polls until it completes.
func (r *TextToVideo) Run(ctx context.Context, params TextToVideoParams, opts ...option.RequestOption) (*TextToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// ImageToVideo animates a still image into video, guided by a text prompt and first-frame image.
type ImageToVideo struct{ http core.HTTPClient }

// Create submits an image-to-video task and returns immediately with a task id.
func (r *ImageToVideo) Create(ctx context.Context, params ImageToVideoParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, imageToVideoPath, body, requestOptions)
}

// Get fetches the current status of an image-to-video task by id.
func (r *ImageToVideo) Get(ctx context.Context, id string, opts ...option.RequestOption) (*ImageToVideoResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[ImageToVideoResponse](ctx, r.http, core.ResourcePath(imageToVideoPath, id), requestOptions)
}

// Run submits an image-to-video task and polls until it completes.
func (r *ImageToVideo) Run(ctx context.Context, params ImageToVideoParams, opts ...option.RequestOption) (*ImageToVideoResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*ImageToVideoResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// AiAvatar lip-syncs a face image to an audio track, producing a talking-head video.
type AiAvatar struct{ http core.HTTPClient }

// Create submits an AI avatar task and returns immediately with a task id.
func (r *AiAvatar) Create(ctx context.Context, params AiAvatarParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, aiAvatarPath, body, requestOptions)
}

// Get fetches the current status of an AI avatar task by id.
func (r *AiAvatar) Get(ctx context.Context, id string, opts ...option.RequestOption) (*AiAvatarResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[AiAvatarResponse](ctx, r.http, core.ResourcePath(aiAvatarPath, id), requestOptions)
}

// Run submits an AI avatar task and polls until it completes.
func (r *AiAvatar) Run(ctx context.Context, params AiAvatarParams, opts ...option.RequestOption) (*AiAvatarResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*AiAvatarResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

// MotionControl transfers motion from a reference video onto a subject image.
// The subject adopts the movement patterns from the reference while preserving its own appearance.
type MotionControl struct{ http core.HTTPClient }

// Create submits a motion control task and returns immediately with a task id.
func (r *MotionControl) Create(ctx context.Context, params MotionControlParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, motionControlPath, body, requestOptions)
}

// Get fetches the current status of a motion control task by id.
func (r *MotionControl) Get(ctx context.Context, id string, opts ...option.RequestOption) (*MotionControlResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[MotionControlResponse](ctx, r.http, core.ResourcePath(motionControlPath, id), requestOptions)
}

// Run submits a motion control task and polls until it completes.
func (r *MotionControl) Run(ctx context.Context, params MotionControlParams, opts ...option.RequestOption) (*MotionControlResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*MotionControlResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}

type TextToImage struct{ http core.HTTPClient }

// Create submits a text-to-image task and returns immediately with a task id.
func (r *TextToImage) Create(ctx context.Context, params TextToImageParams, opts ...option.RequestOption) (*core.TaskCreateResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	body := core.CompactParams(params)
	return core.PostJSON[core.TaskCreateResponse](ctx, r.http, textToImagePath, body, requestOptions)
}

// Get fetches the current status of a text-to-image task by id.
func (r *TextToImage) Get(ctx context.Context, id string, opts ...option.RequestOption) (*TextToImageResponse, error) {
	requestOptions, _ := option.ResolveRequestOptions(opts...)
	return core.GetJSON[TextToImageResponse](ctx, r.http, core.ResourcePath(textToImagePath, id), requestOptions)
}

// Run submits a text-to-image task and polls until it completes.
func (r *TextToImage) Run(ctx context.Context, params TextToImageParams, opts ...option.RequestOption) (*TextToImageResponse, error) {
	_, pollingOptions := option.ResolveRequestOptions(opts...)
	return core.RunAsync(ctx, func(ctx context.Context) (*core.TaskCreateResponse, error) { return r.Create(ctx, params, opts...) }, func(ctx context.Context, id string) (*TextToImageResponse, error) { return r.Get(ctx, id, opts...) }, pollingOptions)
}
