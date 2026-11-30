"""Kling 4.0 reference-to-video resource."""

from __future__ import annotations

from typing import Any, Optional

from runapi.core import RequestOptions, Resource


class ReferenceToVideo(Resource):
    """Generate video from image, video, subject, and voice references."""

    ENDPOINT = "/api/v1/kling/reference_to_video"

    def run(self, options: Optional[RequestOptions] = None, **params: Any) -> Any:
        task = self.create(options=options, **params)
        return self._poll_until_complete(lambda: self.get(task.id, options=options))

    def create(self, options: Optional[RequestOptions] = None, **params: Any) -> Any:
        return self._request("post", self.ENDPOINT, body=self._compact_params(params), options=options)

    def get(self, id: str, options: Optional[RequestOptions] = None) -> Any:
        return self._request("get", f"{self.ENDPOINT}/{id}", options=options)
