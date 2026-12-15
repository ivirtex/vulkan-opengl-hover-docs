[**VkVideoEncodeAV1FrameSizeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1FrameSizeKHR.html) — Structure describing frame size values per AV1 prediction mode

The `VkVideoEncodeAV1FrameSizeKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1FrameSizeKHR {
    uint32_t intraFrameSize;
    uint32_t predictiveFrameSize;
    uint32_t bipredictiveFrameSize;
} VkVideoEncodeAV1FrameSizeKHR;
```

## Members

- `intraFrameSize` is the size in bytes to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_INTRA\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).
- `predictiveFrameSize` is the size in bytes to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_PREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).
- `bipredictiveFrameSize` is the size in bytes to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_BIPREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkVideoEncodeAV1RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlLayerInfoKHR.html)
