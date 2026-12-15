[**VkImageStencilUsage2CreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsage2CreateInfoKHR.html) — Specify separate 64-bit usage flags for the stencil aspect of a depth-stencil image

The `VkImageStencilUsage2CreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_extended_flags with VK_VERSION_1_2 or VK_EXT_separate_stencil_usage
typedef struct VkImageStencilUsage2CreateInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkImageUsageFlags2KHR stencilUsage;
} VkImageStencilUsage2CreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stencilUsage` is a bitmask of [VkImageUsageFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) describing the intended usage of the stencil aspect of the image.

## Description

If the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) includes a `VkImageStencilUsage2CreateInfoKHR` structure, then that structure includes the usage flags specific to the stencil aspect of the image for an image with a depth-stencil format.

This structure specifies image usages which only apply to the stencil aspect of a depth/stencil format image. When this structure is included in the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), the stencil aspect of the image **must** only be used as specified by `stencilUsage`. Use of other aspects of an image is unaffected by this structure.

This structure **can** also be included in the `pNext` chain of [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) to query additional capabilities specific to image creation parameter combinations including a separate set of usage flags for the stencil aspect of the image using [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html). When this structure is not included in the `pNext` chain of `VkPhysicalDeviceImageFormatInfo2` then the implicit value of `stencilUsage` matches that of `VkPhysicalDeviceImageFormatInfo2`::`usage`.

### Valid Usage

- If `stencilUsage` includes [VK\_IMAGE\_USAGE\_2\_TRANSIENT\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html), it **must** not include bits other than [VK\_IMAGE\_USAGE\_2\_DEPTH\_STENCIL\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html) or [VK\_IMAGE\_USAGE\_2\_INPUT\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits2KHR.html)

## See Also

[VK\_EXT\_separate\_stencil\_usage](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_separate_stencil_usage.html), [VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkImageUsageFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
