[**VkVideoEncodeRateLimitedQuantizationMapInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapInfoNV.html) — Structure specifying whether a quantization delta map is rate-limited

The `VkVideoEncodeRateLimitedQuantizationMapInfoNV` structure **can** be included in the `pNext` chain of the [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html) structure passed to the [vkCmdEncodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html) command to specify whether the quantization delta map used by the issued video encode operations is [rate-limited](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map).

The `VkVideoEncodeRateLimitedQuantizationMapInfoNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_rate_limited_quantization_map
typedef struct VkVideoEncodeRateLimitedQuantizationMapInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkBool32 rateLimited;
} VkVideoEncodeRateLimitedQuantizationMapInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rateLimited` specifies whether the quantization delta map is rate-limited.

## Description

This structure is ignored unless [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html)::`flags` includes [VK\_VIDEO\_ENCODE\_WITH\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagBitsKHR.html). In particular, it has no effect on the [emphasis map](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-emphasis-map) used by a video encode operation issued with [VK\_VIDEO\_ENCODE\_WITH\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeFlagBitsKHR.html).

If this structure is not included in the `pNext` chain of [VkVideoEncodeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeInfoKHR.html), the quantization delta map is not rate-limited.

### Valid Usage

- If the [`videoEncodeRateLimitedQuantizationMap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-videoEncodeRateLimitedQuantizationMap) feature is not enabled, `rateLimited` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

## See Also

[VK\_NV\_video\_encode\_rate\_limited\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_rate_limited_quantization_map.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
