[**VkOpacityMicromapFormatKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatKHR.html) — Format enum for opacity micromaps

Formats which **can** be set in [VkMicromapUsageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html)::`format` and [VkMicromapTriangleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapTriangleKHR.html)::`format` for micromap builds, are:

```c
// Provided by VK_KHR_opacity_micromap
typedef enum VkOpacityMicromapFormatKHR {
    VK_OPACITY_MICROMAP_FORMAT_2_STATE_KHR = 1,
    VK_OPACITY_MICROMAP_FORMAT_4_STATE_KHR = 2,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_FORMAT_2_STATE_EXT = VK_OPACITY_MICROMAP_FORMAT_2_STATE_KHR,
  // Provided by VK_EXT_opacity_micromap
    VK_OPACITY_MICROMAP_FORMAT_4_STATE_EXT = VK_OPACITY_MICROMAP_FORMAT_4_STATE_KHR,
} VkOpacityMicromapFormatKHR;
```

```c
// Provided by VK_EXT_opacity_micromap
// Equivalent to VkOpacityMicromapFormatKHR
typedef VkOpacityMicromapFormatKHR VkOpacityMicromapFormatEXT;
```

## Description

- [VK\_OPACITY\_MICROMAP\_FORMAT\_2\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html) specifies that the given micromap format has one bit per subtriangle encoding either fully opaque or fully transparent.
- [VK\_OPACITY\_MICROMAP\_FORMAT\_4\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html) specifies that the given micromap format has two bits per subtriangle encoding four modes which can be interpreted as described in [Ray Opacity Micromap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ray-opacity-micromap).

> For compactness, these values are stored as 16-bit in some structures.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VK\_KHR\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_opacity_micromap.html), [VkMicromapUsageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapUsageKHR.html)
