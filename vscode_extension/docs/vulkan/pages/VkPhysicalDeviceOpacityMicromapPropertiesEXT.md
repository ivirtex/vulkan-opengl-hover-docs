[**VkPhysicalDeviceOpacityMicromapPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceOpacityMicromapPropertiesEXT.html) — Structure describing the opacity micromap properties of a physical device

The `VkPhysicalDeviceOpacityMicromapPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkPhysicalDeviceOpacityMicromapPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t maxOpacity2StateSubdivisionLevel;
    uint32_t maxOpacity4StateSubdivisionLevel;
} VkPhysicalDeviceOpacityMicromapPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxOpacity2StateSubdivisionLevel` is the maximum allowed `subdivisionLevel` when `format` is [VK\_OPACITY\_MICROMAP\_FORMAT\_2\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html).
- `maxOpacity4StateSubdivisionLevel` is the maximum allowed `subdivisionLevel` when `format` is [VK\_OPACITY\_MICROMAP\_FORMAT\_4\_STATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpacityMicromapFormatEXT.html).

## Description

If the `VkPhysicalDeviceOpacityMicromapPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
