package ai.runapi.kling;

import static org.junit.jupiter.api.Assertions.assertEquals;
import ai.runapi.core.RequestOptions;
import ai.runapi.core.http.HttpTransport;
import ai.runapi.core.http.HttpRequest;
import ai.runapi.core.http.HttpResponse;
import java.time.Duration;
import java.util.Collections;
import org.junit.jupiter.api.Test;

class KlingImageTest {
  @Test
  void imageSeriesReturnsOrderedImages() throws Exception {
    SequenceTransport transport = new SequenceTransport(
        "{\"id\":\"images\"}",
        "{\"id\":\"images\",\"status\":\"completed\",\"images\":[{\"url\":\"https://file.runapi.ai/first.jpg\"},{\"url\":\"https://file.runapi.ai/second.png\"}]}");
    KlingClient client = KlingClient.builder().apiKey("test").transport(transport).build();
    ai.runapi.kling.types.TextToImageResponse result = client.textToImage().run(
        ai.runapi.kling.types.TextToImageParams.builder().model(ai.runapi.kling.types.TextToImageModel.KLING_V4_IMAGE).prompt("two scenes").mode("series").outputCount(2).build(),
        RequestOptions.builder().pollingInterval(Duration.ofMillis(1)).pollingMaxWait(Duration.ofSeconds(1)).build());
    assertEquals(2, result.getImages().size());
    assertEquals("https://file.runapi.ai/first.jpg", result.getImages().get(0).getUrl());
    assertEquals("https://file.runapi.ai/second.png", result.getImages().get(1).getUrl());
  }

  private static final class SequenceTransport implements HttpTransport {
    private final String[] responses;
    private int calls;

    private SequenceTransport(String... responses) {
      this.responses = responses;
    }

    public HttpResponse send(HttpRequest request) {
      String response = responses[Math.min(calls, responses.length - 1)];
      calls++;
      return new HttpResponse(200, response, Collections.<String, java.util.List<String>>emptyMap());
    }

    public void close() {}
  }
}
