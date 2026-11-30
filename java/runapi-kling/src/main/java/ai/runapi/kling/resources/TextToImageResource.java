package ai.runapi.kling.resources;

import ai.runapi.core.ClientOptions;
import ai.runapi.core.RequestOptions;
import ai.runapi.core.http.HttpTransport;
import ai.runapi.core.polling.TaskCreateResponse;
import ai.runapi.kling.types.TextToImageParams;
import ai.runapi.kling.types.TextToImageResponse;
import ai.runapi.kling.types.CompletedTextToImageResponse;

/** Kling 4.0 text-to-image operations. */
public final class TextToImageResource extends KlingResource {
  public static final String ENDPOINT = "/api/v1/kling/text_to_image";

  public TextToImageResource(HttpTransport transport, ClientOptions options) {
    super(transport, options, ENDPOINT);
  }

  public TaskCreateResponse create(TextToImageParams params) { return create(params, RequestOptions.none()); }

  public TaskCreateResponse create(TextToImageParams params, RequestOptions options) {
    return createTask(params.action(), params.toMap(), options);
  }

  public TextToImageResponse get(String id) { return get(id, RequestOptions.none()); }

  public TextToImageResponse get(String id, RequestOptions options) {
    return getTask(id, options, TextToImageResponse.class);
  }

  public CompletedTextToImageResponse run(TextToImageParams params) { return run(params, RequestOptions.none()); }

  public CompletedTextToImageResponse run(TextToImageParams params, RequestOptions options) {
    return runTask(params.action(), params.toMap(), options, TextToImageResponse.class, CompletedTextToImageResponse.class);
  }
}
