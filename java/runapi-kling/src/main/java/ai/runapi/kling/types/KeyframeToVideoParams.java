package ai.runapi.kling.types;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Parameters for Kling 4.0 keyframe-to-video operations. */
public final class KeyframeToVideoParams {
  private String model;
  private String prompt;
  private Integer durationSeconds;
  private String outputResolution;
  private String aspectRatio;
  private String firstFrameImageUrl;
  private List<String> keyframeUrls;
  private String lastFrameImageUrl;
  private String callbackUrl;

  private KeyframeToVideoParams(Builder b) {
    model = b.model; prompt = b.prompt; durationSeconds = b.durationSeconds; outputResolution = b.outputResolution;
    aspectRatio = b.aspectRatio; firstFrameImageUrl = b.firstFrameImageUrl; keyframeUrls = KlingParamUtils.strings(b.keyframeUrls);
    lastFrameImageUrl = b.lastFrameImageUrl; callbackUrl = b.callbackUrl;
  }

  public static Builder builder() { return new Builder(); }
  public String action() { return "kling/keyframe-to-video"; }
  public Map<String, Object> toMap() {
    Map<String, Object> raw = new LinkedHashMap<>();
    raw.put("model", model); raw.put("prompt", prompt); raw.put("duration_seconds", durationSeconds);
    raw.put("output_resolution", outputResolution); raw.put("aspect_ratio", aspectRatio);
    raw.put("first_frame_image_url", firstFrameImageUrl); raw.put("keyframe_urls", keyframeUrls);
    raw.put("last_frame_image_url", lastFrameImageUrl); raw.put("callback_url", callbackUrl);
    return KlingParamUtils.compact(raw);
  }

  public static final class Builder {
    private String model, prompt, outputResolution, aspectRatio, firstFrameImageUrl, lastFrameImageUrl, callbackUrl;
    private Integer durationSeconds; private List<String> keyframeUrls;
    public Builder model(String value) { model = value; return this; }
    public Builder prompt(String value) { prompt = value; return this; }
    public Builder durationSeconds(int value) { durationSeconds = value; return this; }
    public Builder outputResolution(String value) { outputResolution = value; return this; }
    public Builder aspectRatio(String value) { aspectRatio = value; return this; }
    public Builder firstFrameImageUrl(String value) { firstFrameImageUrl = value; return this; }
    public Builder keyframeUrls(List<String> value) { keyframeUrls = value; return this; }
    public Builder lastFrameImageUrl(String value) { lastFrameImageUrl = value; return this; }
    public Builder callbackUrl(String value) { callbackUrl = value; return this; }
    public KeyframeToVideoParams build() { return new KeyframeToVideoParams(this); }
  }
}
