from runapi.kling import KlingClient


class FakeHttp:
    def __init__(self, *responses):
        self._responses = list(responses)
        self.calls = []

    def request(self, method, path, body=None, options=None):
        self.calls.append((method, path, body))
        if self._responses:
            return self._responses.pop(0)
        return {"id": "task_1", "status": "pending"}


def test_text_to_image_preserves_series_and_ordered_outputs():
    fake = FakeHttp({"id": "images"}, {"id": "images", "status": "completed", "images": [
        {"url": "https://file.runapi.ai/first.jpg"}, {"url": "https://file.runapi.ai/second.png"}]})
    client = KlingClient(api_key="test", http_client=fake)
    params = {"model": "kling-v4-image", "prompt": "@Hero", "mode": "series", "output_count": 2,
              "elements": [{"name": "Hero", "image_urls": ["https://cdn.runapi.ai/public/samples/portrait.jpg", "https://cdn.runapi.ai/public/samples/image-to-video.jpg"]}]}
    result = client.text_to_image.run(**params)
    assert fake.calls == [("post", "/api/v1/kling/text_to_image", params), ("get", "/api/v1/kling/text_to_image/images", None)]
    assert [image.url for image in result.images] == ["https://file.runapi.ai/first.jpg", "https://file.runapi.ai/second.png"]
