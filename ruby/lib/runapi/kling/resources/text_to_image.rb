# frozen_string_literal: true

module RunApi
  module Kling
    module Resources
      # Kling text-to-image resource.
      # Generate images from text prompts.
      class TextToImage
        include RunApi::Core::ResourceHelpers

        ENDPOINT = "/api/v1/kling/text_to_image"

        RESPONSE_CLASS = Types::TextToImageResponse
        COMPLETED_RESPONSE_CLASS = Types::CompletedTextToImageResponse

        def initialize(http)
          @http = http
        end

        # Generate a text-to-image task and wait until complete.
        #
        # @param params [Hash] text-to-image parameters
        # @return [RunApi::Kling::Types::CompletedTextToImageResponse] completed task with images
        def run(options: nil, **params)
          task = create(options: options, **params)
          poll_until_complete { get(task.id, options: options) }
        end

        # Create a text-to-image task.
        #
        # @param params [Hash] text-to-image parameters
        # @return [RunApi::Kling::Types::TextToImageResponse] task creation result with id
        def create(options: nil, **params)
          params = compact_params(params)
          request(:post, ENDPOINT, body: params, options: options)
        end

        # Get text-to-image task status by task ID.
        #
        # @param id [String] task ID
        # @return [RunApi::Kling::Types::TextToImageResponse] current task status
        def get(id, options: nil)
          request(:get, "#{ENDPOINT}/#{id}", options: options)
        end
      end
    end
  end
end
