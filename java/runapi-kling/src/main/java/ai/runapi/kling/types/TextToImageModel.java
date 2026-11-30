package ai.runapi.kling.types;

import com.fasterxml.jackson.annotation.JsonCreator;

/** Model slug for image generation. */
public final class TextToImageModel extends KlingValue {
  public static final TextToImageModel KLING_V4_IMAGE = new TextToImageModel(GeneratedModels.TEXT_TO_IMAGE_KLING_V4_IMAGE);
  public static final TextToImageModel KLING_V4_LONG_IMAGE = new TextToImageModel(GeneratedModels.TEXT_TO_IMAGE_KLING_V4_LONG_IMAGE);

  @JsonCreator
  public TextToImageModel(String value) { super(value); }
}
