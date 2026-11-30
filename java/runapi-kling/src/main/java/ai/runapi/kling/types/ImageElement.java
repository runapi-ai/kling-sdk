package ai.runapi.kling.types;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Named image reference containing two to four views. */
public final class ImageElement {
  private final String name;
  private final List<String> imageUrls;
  private final String description;
  private final String tag;
  public ImageElement(String name, List<String> imageUrls, String description, String tag) {
    this.name = name;
    this.imageUrls = new ArrayList<>(imageUrls);
    this.description = description;
    this.tag = tag;
  }
  public Map<String, Object> toMap() {
    Map<String, Object> values = new LinkedHashMap<>();
    values.put("name", name);
    values.put("image_urls", imageUrls);
    values.put("description", description);
    values.put("tag", tag);
    return KlingParamUtils.compact(values);
  }
}
