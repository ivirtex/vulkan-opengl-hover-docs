[**VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV.html) — Structure describing rate-limited quantization delta map capabilities for a video profile

When calling [vkGetPhysicalDeviceVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceVideoCapabilitiesKHR.html) with `pVideoProfile->videoCodecOperation` specifying an encode operation, the `VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV` structure **can** be included in the `pNext` chain of the [VkVideoCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoCapabilitiesKHR.html) structure to retrieve capabilities specific to [rate-limited quantization delta maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map).

The `VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_rate_limited_quantization_map
typedef struct VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV {
    VkStructureType sType;
    void* pNext;
    VkVideoEncodeRateLimitedQuantizationMapFlagsNV rateLimitedDeltaFlags;
} VkVideoEncodeRateLimitedQuantizationMapCapabilitiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `rateLimitedDeltaFlags` is a bitmask of [VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagBitsNV.html) values indicating the signs of the delta values that the implementation **may** limit in rate-limited quantization delta maps used with the video profile, as described in [the rate-limited quantization delta map rules](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map-function). Delta values of a sign that is not included are applied exactly. If it is `0`, a rate-limited quantization delta map is applied in the same way as a quantization delta map that is not rate-limited.

## Description

> Applications do not need to check `rateLimitedDeltaFlags` before marking a quantization delta map as rate-limited. It reports the signs of the delta values for which marking a map **can** change the quantization parameter values used with the video profile.

## See Also

[VK\_NV\_video\_encode\_rate\_limited\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_rate_limited_quantization_map.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVideoEncodeRateLimitedQuantizationMapFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeRateLimitedQuantizationMapFlagsNV.html)
