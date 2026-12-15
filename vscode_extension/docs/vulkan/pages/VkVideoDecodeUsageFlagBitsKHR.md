[**VkVideoDecodeUsageFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageFlagBitsKHR.html) — Video decode usage flags

The following bits **can** be specified in [VkVideoDecodeUsageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageInfoKHR.html)::`videoUsageHints` as a hint about the video decode use case:

```c
// Provided by VK_KHR_video_decode_queue
typedef enum VkVideoDecodeUsageFlagBitsKHR {
    VK_VIDEO_DECODE_USAGE_DEFAULT_KHR = 0,
    VK_VIDEO_DECODE_USAGE_TRANSCODING_BIT_KHR = 0x00000001,
    VK_VIDEO_DECODE_USAGE_OFFLINE_BIT_KHR = 0x00000002,
    VK_VIDEO_DECODE_USAGE_STREAMING_BIT_KHR = 0x00000004,
} VkVideoDecodeUsageFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_DECODE\_USAGE\_TRANSCODING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageFlagBitsKHR.html) specifies that video decoding is intended to be used in conjunction with video encoding to transcode a video bitstream with the same and/or different codecs.
- [VK\_VIDEO\_DECODE\_USAGE\_OFFLINE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageFlagBitsKHR.html) specifies that video decoding is intended to be used to consume a local video bitstream.
- [VK\_VIDEO\_DECODE\_USAGE\_STREAMING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageFlagBitsKHR.html) specifies that video decoding is intended to be used to consume a video bitstream received as a continuous flow over network.

> There are no restrictions on the combination of bits that **can** be specified by the application. However, applications **should** use reasonable combinations in order for the implementation to be able to select the most appropriate mode of operation for the particular use case.

## See Also

[VK\_KHR\_video\_decode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_decode_queue.html), [VkVideoDecodeUsageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeUsageFlagsKHR.html)
