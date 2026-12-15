[**VkVideoEncodeAV1QIndexKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QIndexKHR.html) — Structure describing AV1 quantizer index values per prediction mode

The `VkVideoEncodeAV1QIndexKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1QIndexKHR {
    uint32_t intraQIndex;
    uint32_t predictiveQIndex;
    uint32_t bipredictiveQIndex;
} VkVideoEncodeAV1QIndexKHR;
```

## Members

- `intraQIndex` is the quantizer index to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_INTRA\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).
- `predictiveQIndex` is the quantizer index to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_PREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).
- `bipredictiveQIndex` is the quantizer index to be used for frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_BIPREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html).

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkVideoEncodeAV1QualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QualityLevelPropertiesKHR.html), [VkVideoEncodeAV1RateControlLayerInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlLayerInfoKHR.html)
