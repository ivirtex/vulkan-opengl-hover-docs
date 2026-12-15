[**VkVideoEncodeFeedbackFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) — Bits specifying queried video encode feedback values

Bits which **can** be set in [VkQueryPoolVideoEncodeFeedbackCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolVideoEncodeFeedbackCreateInfoKHR.html)::`encodeFeedbackFlags` for video encode feedback query pools are:

```c
// Provided by VK_KHR_video_encode_queue
typedef enum VkVideoEncodeFeedbackFlagBitsKHR {
    VK_VIDEO_ENCODE_FEEDBACK_BITSTREAM_BUFFER_OFFSET_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_FEEDBACK_BITSTREAM_BYTES_WRITTEN_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_FEEDBACK_BITSTREAM_HAS_OVERRIDES_BIT_KHR = 0x00000004,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_AVERAGE_QUANTIZATION_BIT_KHR = 0x00000008,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_MIN_QUANTIZATION_BIT_KHR = 0x00000010,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_MAX_QUANTIZATION_BIT_KHR = 0x00000020,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_INTRA_PIXELS_BIT_KHR = 0x00000040,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_INTER_PIXELS_BIT_KHR = 0x00000080,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_SKIPPED_PIXELS_BIT_KHR = 0x00000100,
  // Provided by VK_KHR_video_encode_feedback2
    VK_VIDEO_ENCODE_FEEDBACK_PICTURE_PARTITION_COUNT_BIT_KHR = 0x00000200,
} VkVideoEncodeFeedbackFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_FEEDBACK\_BITSTREAM\_BUFFER\_OFFSET\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the byte offset of the bitstream data written by the video encode operation to the bitstream buffer specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBuffer` relative to the offset specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBufferOffset`. For the first video encode operation issued by any [video encode command](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-commands), this value will always be zero, meaning that bitstream data is always written to the buffer specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBuffer` starting from the offset specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBufferOffset`.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_BITSTREAM\_BYTES\_WRITTEN\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the number of bytes written by the video encode operation to the bitstream buffer specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBuffer`.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_BITSTREAM\_HAS\_OVERRIDES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture a boolean value indicating that the data written to the bitstream buffer specified in [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`dstBuffer` contains [overridden parameters](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-overrides).
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_AVERAGE\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the average quantization used across the encoded coding blocks.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_MIN\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the minimum quantization used across the encoded coding blocks.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_MAX\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the maximum quantization used across the encoded coding blocks.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the number of pixels encoded as intra blocks, including or excluding any skipped blocks, as described below.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the number of pixels encoded as inter blocks, including or excluding any skipped blocks, as described below.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the number of pixels encoded as skipped blocks.
- [VK\_VIDEO\_ENCODE\_FEEDBACK\_PICTURE\_PARTITION\_COUNT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) specifies that queries managed by the pool will capture the number of encoded picture partitions.

The average, minimum, and maximum quantization values captured when [VK\_VIDEO\_ENCODE\_FEEDBACK\_AVERAGE\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), [VK\_VIDEO\_ENCODE\_FEEDBACK\_MIN\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), and/or [VK\_VIDEO\_ENCODE\_FEEDBACK\_MAX\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) are specified, respectively, depend on the used video profile:

- In case of [H.264 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-profile), this value is a signed integer indicating the average, minimum, or maximum QP used across the encoded coding blocks, respectively.
- In case of [H.265 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile) this value is a signed integer indicating the average, minimum, or maximum QP used across the encoded coding blocks, respectively.
- In case of [AV1 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile) this value is an unsigned integer indicating the average, minimum, or maximum quantizer index used across the encoded coding blocks, respectively.

The rounding mode used to calculate the average value captured when [VK\_VIDEO\_ENCODE\_FEEDBACK\_AVERAGE\_QUANTIZATION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) is specified is undefined.

The number of pixels captured when [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), and/or [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) are specified includes padding pixels beyond the requested coded extent that are part of the complete coding blocks encoded for the picture.

If [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) is not supported for a video encode profile, then the results captured for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) and [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) will always include pixels in any intra or inter blocks, respectively, that are encoded as skipped blocks. Otherwise, the behavior depends on the used video profile:

- In case of [H.264 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-profile), skipped blocks are always inter blocks and the results captured for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) will always include pixels encoded as skipped blocks.

  > Implementations that would otherwise not count skipped pixels as inter pixels can simply sum the captured non-skipped inter pixel count and skipped pixel counts in the reported value for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
- In case of [H.265 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-profile), skipped blocks are always inter blocks and the results captured for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) will always include pixels encoded as skipped blocks.

  > Implementations that would otherwise not count skipped pixels as inter pixels can simply sum the captured non-skipped inter pixel count and skipped pixel counts in the reported value for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html).
- In case of [AV1 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile), both inter and intra blocks **can** be skipped blocks. Implementations **should** include any pixels encoded as skipped intra or inter blocks in the results captured for [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) and [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), respectively, if possible. However, some implementations **may** not be able to do so if they do not differentiate between skipped intra and inter blocks. Therefore, in case of [AV1 encode profiles](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-profile) that do support [VK\_VIDEO\_ENCODE\_FEEDBACK\_SKIPPED\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) implementations **must** either include skipped pixels part of intra and inter blocks in both or neither of the results captured by [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTRA\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html) and [VK\_VIDEO\_ENCODE\_FEEDBACK\_INTER\_PIXELS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagBitsKHR.html), respectively.

  > Applications can detect whether the reported intra and inter pixel counts include the skipped pixels or not, by checking whether the sum of the intra and inter pixels adds up to the coded extent padded to entire coding blocks.

When retrieving the results of video encode feedback queries, the values corresponding to each enabled video encode feedback are written in the order of the bits defined above, followed by an optional value indicating availability or result status if [VK\_QUERY\_RESULT\_WITH\_AVAILABILITY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) or [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) is specified, respectively. If [per picture partition feedback](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-video-encode-per-partition-feedback) is enabled, this is followed by the values corresponding to each enabled per picture partition video encode feedback for each encoded picture partition but at most for [VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolVideoEncodePerPartitionFeedbackCreateInfoKHR.html)::`maxPerPartitionFeedbackEntries` number of picture partitions, in picture-partition-major order.

If the result status of a video encode feedback query is negative, then the results of all enabled video encode feedback values will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

> Applications should always specify [VK\_QUERY\_RESULT\_WITH\_STATUS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultFlagBits.html) when retrieving the results of video encode feedback queries and ignore [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) video encode feedback values for any [unsuccessfully](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-unsuccessful) completed video encode operations.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkVideoEncodeFeedbackFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFeedbackFlagsKHR.html)
