# frozen_string_literal: true

require "spec_helper"

RSpec.describe RunApi::Kling::Resources::TextToImage do
  let(:http) { instance_double(RunApi::Core::HttpClient) }
  let(:resource) { described_class.new(http) }

  it "creates and polls an ordered series with references" do
    params = {model: "kling-v4-image", prompt: "@Hero", mode: "series", output_count: 2,
              elements: [{name: "Hero", image_urls: ["https://cdn.runapi.ai/public/samples/portrait.jpg", "https://cdn.runapi.ai/public/samples/image-to-video.jpg"]}]}
    expect(http).to receive(:request).with(:post, "/api/v1/kling/text_to_image", body: params).and_return("id" => "images")
    expect(http).to receive(:request).with(:get, "/api/v1/kling/text_to_image/images").and_return(
      "id" => "images", "status" => "completed", "images" => [{"url" => "https://file.runapi.ai/first.jpg"}, {"url" => "https://file.runapi.ai/second.png"}]
    )
    result = resource.run(**params)
    expect(result.images.map(&:url)).to eq(["https://file.runapi.ai/first.jpg", "https://file.runapi.ai/second.png"])
  end
end
