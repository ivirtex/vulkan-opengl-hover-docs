[**VkVideoEncodeCapabilityFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagBitsKHR.html) — Video encode capability flags

Bits which **may** be set in [VkVideoEncodeCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilitiesKHR.html)::`flags`, indicating the encoding tools supported, are:

```c
// Provided by VK_KHR_video_encode_queue
typedef enum VkVideoEncodeCapabilityFlagBitsKHR {
    VK_VIDEO_ENCODE_CAPABILITY_PRECEDING_EXTERNALLY_ENCODED_BYTES_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_CAPABILITY_INSUFFICIENT_BITSTREAM_BUFFER_RANGE_DETECTION_BIT_KHR = 0x00000002,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_VIDEO_ENCODE_CAPABILITY_QUANTIZATION_DELTA_MAP_BIT_KHR = 0x00000004,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_VIDEO_ENCODE_CAPABILITY_EMPHASIS_MAP_BIT_KHR = 0x00000008,
} VkVideoEncodeCapabilityFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_CAPABILITY\_PRECEDING\_EXTERNALLY\_ENCODED\_BYTES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagBitsKHR.html) specifies that the implementation supports the use of [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`precedingExternallyEncodedBytes`.
- [VK\_VIDEO\_ENCODE\_CAPABILITY\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_DETECTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagBitsKHR.html) specifies that the implementation is able to detect and report when the destination video bitstream buffer range provided by the application is not sufficiently large to fit the encoded bitstream data produced by a video encode operation by reporting the [VK\_QUERY\_RESULT\_STATUS\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) [query result status code](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#query-result-status-codes).

  > Some implementations **may** not be able to reliably detect insufficient bitstream buffer range conditions in all situations. Such implementations will not report support for the [VK\_VIDEO\_ENCODE\_CAPABILITY\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_DETECTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagBitsKHR.html) encode capability flag for the video profile, but **may** still report the [VK\_QUERY\_RESULT\_STATUS\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) query result status code in certain cases. Applications **should** always check for the specific query result status code [VK\_QUERY\_RESULT\_STATUS\_INSUFFICIENT\_BITSTREAM\_BUFFER\_RANGE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryResultStatusKHR.html) even when this encode capability flag is not supported by the implementation for the video profile in question. However, applications **must** not assume that a different negative query result status code indicating an unsuccessful completion of a video encode operation is not the result of an insufficient bitstream buffer condition unless this encode capability flag is supported.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkVideoEncodeCapabilityFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeCapabilityFlagsKHR.html)
