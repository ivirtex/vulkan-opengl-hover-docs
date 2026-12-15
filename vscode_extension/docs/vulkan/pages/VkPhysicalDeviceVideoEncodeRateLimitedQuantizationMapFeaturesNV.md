[**VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV.html) — Structure describing the video encode rate-limited quantization map features that can be supported by an implementation

The `VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV` structure is defined as:

```c
// Provided by VK_NV_video_encode_rate_limited_quantization_map
typedef struct VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 videoEncodeRateLimitedQuantizationMap;
} VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `videoEncodeRateLimitedQuantizationMap` indicates that the implementation supports [rate-limited quantization delta maps](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-rate-limited-quantization-delta-map).

  > Support for `videoEncodeRateLimitedQuantizationMap` does not indicate that the implementation limits the delta values of rate-limited quantization delta maps for all video encode profiles. This is subject to video-profile-specific capabilities.

## Description

If the `VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceVideoEncodeRateLimitedQuantizationMapFeaturesNV`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_NV\_video\_encode\_rate\_limited\_quantization\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_video_encode_rate_limited_quantization_map.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
