[**VkVideoEncodeRateControlLayerInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlLayerInfoKHR.html) — Structure to set encode per-layer rate control parameters

The `VkVideoEncodeRateControlLayerInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_encode_queue
typedef struct VkVideoEncodeRateControlLayerInfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint64_t averageBitrate;
    uint64_t maxBitrate;
    uint32_t frameRateNumerator;
    uint32_t frameRateDenominator;
} VkVideoEncodeRateControlLayerInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is a pointer to a structure extending this structure.
- `averageBitrate` is the average [bitrate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-bitrate) to be targeted by the implementation’s rate control algorithm.
- `maxBitrate` is the peak [bitrate](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-bitrate) to be targeted by the implementation’s rate control algorithm.
- `frameRateNumerator` is the numerator of the frame rate assumed by the implementation’s rate control algorithm.
- `frameRateDenominator` is the denominator of the frame rate assumed by the implementation’s rate control algorithm.

## Description

> The ability of the implementation’s rate control algorithm to be able to match the requested average and/or peak bitrates **may** be limited by the set of other codec-independent and codec-specific rate control parameters specified by the application, the input content, as well as the application conforming to the rate control guidance provided to the implementation, as described [earlier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-control).

Additional structures providing codec-specific rate control parameters **can** be included in the `pNext` chain of `VkVideoEncodeRateControlLayerInfoKHR` depending on the [video profile](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profiles) the bound video session was created with. For further details see:

- [Video Coding Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding-control)
- [H.264 Encode Rate Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h264-rate-control)
- [H.265 Encode Rate Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-h265-rate-control)
- [AV1 Encode Rate Control](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-av1-rate-control)

### Valid Usage

- `frameRateNumerator` **must** be greater than zero
- `frameRateDenominator` **must** be greater than zero

## See Also

[VK\_KHR\_video\_encode\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_encode_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeRateControlInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateControlInfoKHR.html)
