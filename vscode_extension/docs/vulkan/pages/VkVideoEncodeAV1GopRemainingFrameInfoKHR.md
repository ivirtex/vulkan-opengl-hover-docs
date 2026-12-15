[**VkVideoEncodeAV1GopRemainingFrameInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1GopRemainingFrameInfoKHR.html) — Structure specifying AV1 encode rate control GOP remaining frame counts

The `VkVideoEncodeAV1GopRemainingFrameInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_av1
typedef struct VkVideoEncodeAV1GopRemainingFrameInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkBool32 useGopRemainingFrames;
    uint32_t gopRemainingIntra;
    uint32_t gopRemainingPredictive;
    uint32_t gopRemainingBipredictive;
} VkVideoEncodeAV1GopRemainingFrameInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `useGopRemainingFrames` indicates whether the implementation’s rate control algorithm **should** use the values specified in `gopRemainingIntra`, `gopRemainingPredictive`, and `gopRemainingBipredictive`. If `useGopRemainingFrames` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then the values of `gopRemainingIntra`, `gopRemainingPredictive`, and `gopRemainingBipredictive` are ignored.
- `gopRemainingIntra` specifies the number of frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_INTRA\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-gop) prior to executing the next video encode operation.
- `gopRemainingPredictive` specifies the number of frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_PREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-gop) prior to executing the next video encode operation.
- `gopRemainingBipredictive` specifies the number of frames encoded with [VK\_VIDEO\_ENCODE\_AV1\_RATE\_CONTROL\_GROUP\_BIPREDICTIVE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1RateControlGroupKHR.html) the implementation’s rate control algorithm **should** assume to be remaining in the [GOP](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-gop) prior to executing the next video encode operation.

## Description

Setting `useGopRemainingFrames` to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and including this structure in the `pNext` chain of [VkVideoBeginCodingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoBeginCodingInfoKHR.html) is only mandatory if the [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`requiresGopRemainingFrames` reported for the used [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). However, implementations **may** use these remaining frame counts, when specified, even when it is not required. In particular, when the application does not use a [regular GOP structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-regular-gop), these values **may** provide additional guidance for the implementation’s rate control algorithm.

The [VkVideoEncodeAV1CapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeAV1CapabilitiesKHR.html)::`prefersGopRemainingFrames` capability is also used to indicate that the implementation’s rate control algorithm **may** operate more accurately if the application specifies the remaining frame counts using this structure.

As with other rate control guidance values, if the effective order and number of frames encoded by the application are not in line with the remaining frame counts specified in this structure at any given point, then the behavior of the implementation’s rate control algorithm **may** deviate from the one expected by the application.

## See Also

[VK\_KHR\_video\_encode\_av1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_av1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
