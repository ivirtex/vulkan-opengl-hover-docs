[**VkVideoEncodeTuningModeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) — Video encode tuning mode

Possible video encode tuning mode values are as follows:

```c
// Provided by VK_KHR_video_encode_queue
typedef enum VkVideoEncodeTuningModeKHR {
    VK_VIDEO_ENCODE_TUNING_MODE_DEFAULT_KHR = 0,
    VK_VIDEO_ENCODE_TUNING_MODE_HIGH_QUALITY_KHR = 1,
    VK_VIDEO_ENCODE_TUNING_MODE_LOW_LATENCY_KHR = 2,
    VK_VIDEO_ENCODE_TUNING_MODE_ULTRA_LOW_LATENCY_KHR = 3,
    VK_VIDEO_ENCODE_TUNING_MODE_LOSSLESS_KHR = 4,
} VkVideoEncodeTuningModeKHR;
```

## Description

- [VK\_VIDEO\_ENCODE\_TUNING\_MODE\_DEFAULT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) specifies the default tuning mode.
- [VK\_VIDEO\_ENCODE\_TUNING\_MODE\_HIGH\_QUALITY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) specifies that video encoding is tuned for high quality. When using this tuning mode, the implementation **may** compromise the latency of video encoding operations to improve quality.
- [VK\_VIDEO\_ENCODE\_TUNING\_MODE\_LOW\_LATENCY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) specifies that video encoding is tuned for low latency. When using this tuning mode, the implementation **may** compromise quality to increase the performance and lower the latency of video encode operations.
- [VK\_VIDEO\_ENCODE\_TUNING\_MODE\_ULTRA\_LOW\_LATENCY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) specifies that video encoding is tuned for ultra-low latency. When using this tuning mode, the implementation **may** compromise quality to maximize the performance and minimize the latency of video encoding operations.
- [VK\_VIDEO\_ENCODE\_TUNING\_MODE\_LOSSLESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeTuningModeKHR.html) specifies that video encoding is tuned for lossless encoding. When using this tuning mode, video encode operations produce lossless output.

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkVideoEncodeUsageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeUsageInfoKHR.html)
