[**VkVideoEncodeAV1QualityLevelPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QualityLevelPropertiesKHR.html) — Structure describing the AV1 encode quality level properties

When calling [vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoEncodeQualityLevelPropertiesKHR.html) with `pVideoProfile->videoCodecOperation` specified as [VK\_VIDEO\_CODEC\_OPERATION\_ENCODE\_AV1\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCodecOperationFlagBitsKHR.html), the [VkVideoEncodeAV1QualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QualityLevelPropertiesKHR.html) structure **must** be included in the `pNext` chain of the [VkVideoEncodeQualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeQualityLevelPropertiesKHR.html) structure to retrieve additional video encode quality level properties specific to AV1 encoding.

The [VkVideoEncodeAV1QualityLevelPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QualityLevelPropertiesKHR.html) structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1QualityLevelPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeAV1RateControlFlagsKHR preferredRateControlFlags;
    uint32_t preferredGopFrameCount;
    uint32_t preferredKeyFramePeriod;
    uint32_t preferredConsecutiveBipredictiveFrameCount;
    uint32_t preferredTemporalLayerCount;
    VkVideoEncodeAV1QIndexKHR preferredConstantQIndex;
    uint32_t preferredMaxSingleReferenceCount;
    uint32_t preferredSingleReferenceNameMask;
    uint32_t preferredMaxUnidirectionalCompoundReferenceCount;
    uint32_t preferredMaxUnidirectionalCompoundGroup1ReferenceCount;
    uint32_t preferredUnidirectionalCompoundReferenceNameMask;
    uint32_t preferredMaxBidirectionalCompoundReferenceCount;
    uint32_t preferredMaxBidirectionalCompoundGroup1ReferenceCount;
    uint32_t preferredMaxBidirectionalCompoundGroup2ReferenceCount;
    uint32_t preferredBidirectionalCompoundReferenceNameMask;
} VkVideoEncodeAV1QualityLevelPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `preferredRateControlFlags` is a bitmask of [VkVideoEncodeAV1RateControlFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagBitsKHR.html) values indicating the preferred flags to use for [VkVideoEncodeAV1RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html)::`flags`.
- `preferredGopFrameCount` indicates the preferred value to use for [VkVideoEncodeAV1RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html)::`gopFrameCount`.
- `preferredKeyFramePeriod` indicates the preferred value to use for [VkVideoEncodeAV1RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html)::`keyFramePeriod`.
- `preferredConsecutiveBipredictiveFrameCount` indicates the preferred value to use for [VkVideoEncodeAV1RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html)::`consecutiveBipredictiveFrameCount`.
- `preferredTemporalLayerCount` indicates the preferred value to use for [VkVideoEncodeAV1RateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlInfoKHR.html)::`temporalLayerCount`.
- `preferredConstantQIndex` indicates the preferred value to use for [VkVideoEncodeAV1PictureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1PictureInfoKHR.html)::`constantQIndex` when using [rate control mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control-modes) [VK\_VIDEO\_ENCODE\_RATE\_CONTROL\_MODE\_DISABLED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlModeFlagBitsKHR.html).
- `preferredMaxSingleReferenceCount` indicates the preferred maximum number of reference pictures to use with [single reference prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).
- `preferredSingleReferenceNameMask` is a bitmask of preferred [AV1 reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) when using [single reference prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).
- `preferredMaxUnidirectionalCompoundReferenceCount` indicates the preferred maximum number of reference pictures to use with [unidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).
- `preferredMaxUnidirectionalCompoundGroup1ReferenceCount` indicates the preferred maximum number of reference pictures to use with [unidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes) from reference frame group 1, as defined in section 6.10.24 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- `preferredUnidirectionalCompoundReferenceNameMask` is a bitmask of preferred [AV1 reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) when using [unidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).
- `preferredMaxBidirectionalCompoundReferenceCount` indicates the preferred maximum number of reference pictures to use with [bidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).
- `preferredMaxBidirectionalCompoundGroup1ReferenceCount` indicates the preferred maximum number of reference pictures to use with [bidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes) from reference frame group 1, as defined in section 6.10.24 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- `preferredMaxBidirectionalCompoundGroup2ReferenceCount` indicates the preferred maximum number of reference pictures to use with [bidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes) from reference frame group 2, as defined in section 6.10.24 of the [AV1 Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#aomedia-av1).
- `preferredBidirectionalCompoundReferenceNameMask` is a bitmask of preferred [AV1 reference names](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) when using [bidirectional compound prediction mode](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-prediction-modes).

## Description

`preferredSingleReferenceNameMask`, `preferredUnidirectionalCompoundReferenceNameMask`, and `preferredBidirectionalCompoundReferenceNameMask` are encoded such that when bit index i is set, it indicates preference for using the [AV1 reference name](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-reference-names) `STD_VIDEO_AV1_REFERENCE_NAME_LAST_FRAME` + i.

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeAV1QIndexKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1QIndexKHR.html), [VkVideoEncodeAV1RateControlFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlFlagsKHR.html)
