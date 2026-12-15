[**VkVideoEncodeUsageFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html) — Video encode usage flags

The following bits **can** be specified in [VkVideoEncodeUsageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageInfoKHR.html)::`videoUsageHints` as a hint about the video encode use case:

```c
// Provided by VK_KHR_video_encode_queue
typedef enum VkVideoEncodeUsageFlagBitsKHR {
    VK_VIDEO_ENCODE_USAGE_DEFAULT_KHR = 0,
    VK_VIDEO_ENCODE_USAGE_TRANSCODING_BIT_KHR = 0x00000001,
    VK_VIDEO_ENCODE_USAGE_STREAMING_BIT_KHR = 0x00000002,
    VK_VIDEO_ENCODE_USAGE_RECORDING_BIT_KHR = 0x00000004,
    VK_VIDEO_ENCODE_USAGE_CONFERENCING_BIT_KHR = 0x00000008,
} VkVideoEncodeUsageFlagBitsKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_USAGE\_TRANSCODING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html) specifies that video encoding is intended to be used in conjunction with video decoding to transcode a video bitstream with the same and/or different codecs.
- [VK\_VIDEO\_ENCODE\_USAGE\_STREAMING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html) specifies that video encoding is intended to be used to produce a video bitstream that is expected to be sent as a continuous flow over network.
- [VK\_VIDEO\_ENCODE\_USAGE\_RECORDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html) specifies that video encoding is intended to be used for real-time recording for offline consumption.
- [VK\_VIDEO\_ENCODE\_USAGE\_CONFERENCING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagBitsKHR.html) specifies that video encoding is intended to be used in a video conferencing scenario.

> There are no restrictions on the combination of bits that **can** be specified by the application. However, applications **should** use reasonable combinations in order for the implementation to be able to select the most appropriate mode of operation for the particular use case.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkVideoEncodeUsageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageFlagsKHR.html)
