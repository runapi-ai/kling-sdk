package ai.runapi.kling.types;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Parameters for Kling 4.0 reference-to-video operations. */
public final class ReferenceToVideoParams {
  private String model;
  private String prompt;
  private Integer durationSeconds;
  private String outputResolution;
  private String aspectRatio;
  private List<String> referenceImageUrls;
  private List<String> referenceVideoUrls;
  private Boolean keepOriginalSound;
  private String callbackUrl;

  private ReferenceToVideoParams(Builder b) {
    model = b.model; prompt = b.prompt; durationSeconds = b.durationSeconds; outputResolution = b.outputResolution;
    aspectRatio = b.aspectRatio; referenceImageUrls = KlingParamUtils.strings(b.referenceImageUrls);
    referenceVideoUrls = KlingParamUtils.strings(b.referenceVideoUrls); keepOriginalSound = b.keepOriginalSound; callbackUrl = b.callbackUrl;
  }

  public static Builder builder() { return new Builder(); }
  public String action() { return "kling/reference-to-video"; }
  public Map<String, Object> toMap() {
    Map<String, Object> raw = new LinkedHashMap<>();
    raw.put("model", model); raw.put("prompt", prompt); raw.put("duration_seconds", durationSeconds);
    raw.put("output_resolution", outputResolution); raw.put("aspect_ratio", aspectRatio);
    raw.put("reference_image_urls", referenceImageUrls); raw.put("reference_video_urls", referenceVideoUrls);
    raw.put("keep_original_sound", keepOriginalSound); raw.put("callback_url", callbackUrl);
    return KlingParamUtils.compact(raw);
  }

  public static final class Builder {
    private String model, prompt, outputResolution, aspectRatio, callbackUrl;
    private Integer durationSeconds; private List<String> referenceImageUrls, referenceVideoUrls; private Boolean keepOriginalSound;
    public Builder model(String value) { model = value; return this; }
    public Builder prompt(String value) { prompt = value; return this; }
    public Builder durationSeconds(int value) { durationSeconds = value; return this; }
    public Builder outputResolution(String value) { outputResolution = value; return this; }
    public Builder aspectRatio(String value) { aspectRatio = value; return this; }
    public Builder referenceImageUrls(List<String> value) { referenceImageUrls = value; return this; }
    public Builder referenceVideoUrls(List<String> value) { referenceVideoUrls = value; return this; }
    public Builder keepOriginalSound(boolean value) { keepOriginalSound = value; return this; }
    public Builder callbackUrl(String value) { callbackUrl = value; return this; }
    public ReferenceToVideoParams build() { return new ReferenceToVideoParams(this); }
  }
}
