[**vkGetPhysicalDeviceSparseImageFormatProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties.html) — Retrieve properties of an image format applied to sparse images

`vkGetPhysicalDeviceSparseImageFormatProperties` returns an array of [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html). Each element describes properties for one set of image aspects that are bound simultaneously for a `VkImage` created with the provided image creation parameters. This is usually one element for each aspect in the image, but for interleaved depth/stencil images there is only one element describing the combined aspects.

> This functionality is superseded by [vkGetPhysicalDeviceSparseImageFormatProperties2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkGetPhysicalDeviceSparseImageFormatProperties2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkGetPhysicalDeviceSparseImageFormatProperties(
    VkPhysicalDevice                            physicalDevice,
    VkFormat                                    format,
    VkImageType                                 type,
    VkSampleCountFlagBits                       samples,
    VkImageUsageFlags                           usage,
    VkImageTiling                               tiling,
    uint32_t*                                   pPropertyCount,
    VkSparseImageFormatProperties*              pProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the sparse image format properties.
- `format` is the image format.
- `type` is the dimensionality of the image.
- `samples` is a [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value specifying the number of samples per texel.
- `usage` is a bitmask describing the intended usage of the image.
- `tiling` is the tiling arrangement of the texel blocks in memory.
- `pPropertyCount` is a pointer to an integer related to the number of sparse format properties available or queried, as described below.
- `pProperties` is either `NULL` or a pointer to an array of [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html) structures.

## Description

If `pProperties` is `NULL`, then the number of sparse format properties available is returned in `pPropertyCount`. Otherwise, `pPropertyCount` **must** point to a variable set by the application to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of structures actually written to `pProperties`. If `pPropertyCount` is less than the number of sparse format properties available, at most `pPropertyCount` structures will be written.

If [VK\_IMAGE\_CREATE\_SPARSE\_RESIDENCY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) is not supported for the given arguments, `pPropertyCount` will be zero upon return, and no data will be written to `pProperties`.

Multiple aspects are returned for depth/stencil images that are implemented as separate planes by the implementation. The depth and stencil data planes each have unique `VkSparseImageFormatProperties` data.

Depth/stencil images with depth and stencil data interleaved into a single plane will return a single `VkSparseImageFormatProperties` structure with the `aspectMask` set to [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) | [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html).

### Valid Usage

- `samples` **must** be a valid [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html) value that is set in `VkImageFormatProperties`::`sampleCounts` returned by `vkGetPhysicalDeviceImageFormatProperties` or [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html) with `format`, `type`, `tiling`, and `usage` equal to those in this command

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkImageTiling](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), [VkImageType](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageType.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkSampleCountFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html)
