[**VkFormatProperties4KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties4KHR.html) — Structure specifying additional image format properties

The [VkFormatProperties4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties4KHR.html) structure is defined as:

```c
// Provided by VK_KHR_extended_flags
typedef struct VkFormatProperties4KHR {
    VkStructureType sType;
    void* pNext;
    VkFormatFeatureFlags4KHR linearTilingFeatures;
    VkFormatFeatureFlags4KHR optimalTilingFeatures;
    VkFormatFeatureFlags4KHR bufferFeatures;
} VkFormatProperties4KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `linearTilingFeatures` is a bitmask of [VkFormatFeatureFlagBits4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits4KHR.html) specifying features supported by images created with a `tiling` parameter of [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).
- `optimalTilingFeatures` is a bitmask of [VkFormatFeatureFlagBits4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits4KHR.html) specifying features supported by images created with a `tiling` parameter of [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).
- `bufferFeatures` is a bitmask of [VkFormatFeatureFlagBits4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits4KHR.html) specifying features supported by buffers.

## Description

To query supported format extended features which are properties of the physical device, add a [VkFormatProperties4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties4KHR.html) structure to the `pNext` chain of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html).

> `VkFormatProperties4KHR` supports additional format feature bits beyond those in [VkFormatProperties3](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties3.html).

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VkFormatFeatureFlags4KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags4KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
