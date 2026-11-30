package ai.runapi.kling.resources;

import ai.runapi.core.ClientOptions;
import ai.runapi.core.RequestOptions;
import ai.runapi.core.http.HttpTransport;
import ai.runapi.core.polling.TaskCreateResponse;
import ai.runapi.kling.types.KeyframeToVideoParams;
import ai.runapi.kling.types.TextToVideoResponse;

/** Kling 4.0 keyframe-to-video operations. */
public final class KeyframeToVideoResource extends KlingResource {
  public static final String ENDPOINT = "/api/v1/kling/keyframe_to_video";

  public KeyframeToVideoResource(HttpTransport transport, ClientOptions options) {
    super(transport, options, ENDPOINT);
  }

  public TaskCreateResponse create(KeyframeToVideoParams params) { return create(params, RequestOptions.none()); }

  public TaskCreateResponse create(KeyframeToVideoParams params, RequestOptions options) {
    return createTask(params.action(), params.toMap(), options);
  }

  public TextToVideoResponse get(String id) { return get(id, RequestOptions.none()); }

  public TextToVideoResponse get(String id, RequestOptions options) {
    return getTask(id, options, TextToVideoResponse.class);
  }

  public TextToVideoResponse run(KeyframeToVideoParams params) { return run(params, RequestOptions.none()); }

  public TextToVideoResponse run(KeyframeToVideoParams params, RequestOptions options) {
    return runTask(params.action(), params.toMap(), options, TextToVideoResponse.class, TextToVideoResponse.class);
  }
}
