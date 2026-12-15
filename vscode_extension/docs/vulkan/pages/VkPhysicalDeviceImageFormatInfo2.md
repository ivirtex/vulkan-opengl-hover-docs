[**VkPhysicalDeviceImageFormatInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) — Structure specifying image creation parameters

The `VkPhysicalDeviceImageFormatInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkPhysicalDeviceImageFormatInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkFormat format;
    VkImageType type;
    VkImageTiling tiling;
    VkImageUsageFlags usage;
    VkImageCreateFlags flags;
} VkPhysicalDeviceImageFormatInfo2;
```

```c
// Provided by VK_KHR_get_physical_device_properties2
// Equivalent to VkPhysicalDeviceImageFormatInfo2
typedef VkPhysicalDeviceImageFormatInfo2 VkPhysicalDeviceImageFormatInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure. The `pNext` chain of `VkPhysicalDeviceImageFormatInfo2` is used to provide additional image parameters to `vkGetPhysicalDeviceImageFormatProperties2`.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value indicating the image format, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`format`.
- `type` is a [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html) value indicating the image type, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`imageType`.
- `tiling` is a [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) value indicating the image tiling, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`tiling`.
- `usage` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) indicating the intended usage of the image, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage`.
- `flags` is a bitmask of [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) indicating additional parameters of the image, corresponding to [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`flags`.

## Description

The members of `VkPhysicalDeviceImageFormatInfo2` correspond to the arguments to [vkGetPhysicalDeviceImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties.html), with `sType` and `pNext` added for extensibility.

Only create flags representable in [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) are returned in `flags`. If the `pNext` chain includes a [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html) structure, all create flags are returned in [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html)::`flags`.

Only usage flags representable in [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) are returned in `usage`. If the `pNext` chain includes a [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html) structure, all usage flags are returned in [VkImageUsageFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags2CreateInfoKHR.html)::`usage`.

### Valid Usage

- `tiling` **must** be [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) if and only if the `pNext` chain includes [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html)
- If `tiling` is [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) and `flags` contains [VK\_IMAGE\_CREATE\_MUTABLE\_FORMAT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), then the `pNext` chain **must** include a [VkImageFormatListCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatListCreateInfo.html) structure with non-zero `viewFormatCount`
- If the `pNext` chain includes a [VkVideoEncodeDownsampledPictureImageCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoEncodeDownsampledPictureImageCreateInfoNV.html) structure, then `usage` **must** include [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) or [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)

## See Also

[VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html), [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html), [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html)
