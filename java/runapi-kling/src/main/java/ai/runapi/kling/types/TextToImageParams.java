package ai.runapi.kling.types;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Parameters for standard, series, ecommerce, and webpage image tasks. */
public final class TextToImageParams {
  private final Map<String, Object> values;
  private TextToImageParams(Builder b) { values = new LinkedHashMap<>(b.values); }
  public static Builder builder() { return new Builder(); }
  public String action() { return "kling/text-to-image"; }
  public Map<String, Object> toMap() { return KlingParamUtils.compact(values); }
  public static final class Builder {
    private final Map<String, Object> values = new LinkedHashMap<>();
    public Builder model(TextToImageModel value) { values.put("model", value); return this; }
    public Builder prompt(String value) { values.put("prompt", value); return this; }
    public Builder mode(String value) { values.put("mode", value); return this; }
    public Builder outputCount(Integer value) { values.put("output_count", value); return this; }
    public Builder outputResolution(String value) { values.put("output_resolution", value); return this; }
    public Builder aspectRatio(String value) { values.put("aspect_ratio", value); return this; }
    public Builder sourceImageUrls(List<String> value) { values.put("source_image_urls", value); return this; }
    public Builder elements(List<ImageElement> value) { values.put("elements", value == null ? null : value.stream().map(ImageElement::toMap).collect(java.util.stream.Collectors.toList())); return this; }
    public Builder skill(String value) { values.put("skill", value); return this; }
    public Builder length(String value) { values.put("length", value); return this; }
    public Builder styleImageUrl(String value) { values.put("style_image_url", value); return this; }
    public Builder subjectImageUrl(String value) { values.put("subject_image_url", value); return this; }
    public Builder callbackUrl(String value) { values.put("callback_url", value); return this; }
    public TextToImageParams build() { return new TextToImageParams(this); }
  }
}
