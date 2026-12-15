[**VkPhysicalDeviceHostImageCopyProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyProperties.html) — Structure enumerating image layouts supported by an implementation for host memory copies

The `VkPhysicalDeviceHostImageCopyProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceHostImageCopyProperties {
    VkStructureType sType;
    void* pNext;
    uint32_t copySrcLayoutCount;
    VkImageLayout* pCopySrcLayouts;
    uint32_t copyDstLayoutCount;
    VkImageLayout* pCopyDstLayouts;
    uint8_t optimalTilingLayoutUUID[VK_UUID_SIZE];
    VkBool32 identicalMemoryTypeRequirements;
} VkPhysicalDeviceHostImageCopyProperties;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkPhysicalDeviceHostImageCopyProperties
typedef VkPhysicalDeviceHostImageCopyProperties VkPhysicalDeviceHostImageCopyPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `copySrcLayoutCount` is an integer related to the number of image layouts for host copies from images available or queried, as described below.
- `pCopySrcLayouts` is a pointer to an array of [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in which supported image layouts for use with host copy operations from images are returned.
- `copyDstLayoutCount` is an integer related to the number of image layouts for host copies to images available or queried, as described below.
- `pCopyDstLayouts` is a pointer to an array of [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in which supported image layouts for use with host copy operations to images are returned.
- `optimalTilingLayoutUUID` is an array of [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) `uint8_t` values representing a universally unique identifier for the implementation’s swizzling layout of images created with [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).
- `identicalMemoryTypeRequirements` indicates that specifying the [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) flag in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage` does not affect the memory type requirements of the image.

If the `VkPhysicalDeviceHostImageCopyProperties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

If `pCopyDstLayouts` is `NULL`, then the number of image layouts that are supported in [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html)::`dstImageLayout` and [VkCopyImageToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html)::`dstImageLayout` is returned in `copyDstLayoutCount`. Otherwise, `copyDstLayoutCount` **must** be set by the application to the number of elements in the `pCopyDstLayouts` array, and on return is overwritten with the number of values actually written to `pCopyDstLayouts`. If the value of `copyDstLayoutCount` is less than the number of image layouts that are supported, at most `copyDstLayoutCount` values will be written to `pCopyDstLayouts`. The implementation **must** include the [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) image layout in `pCopyDstLayouts`. If the [`unifiedImageLayouts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-unifiedImageLayouts) feature is supported, the implementation **must** include all the image layouts that are interchangeable with [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in `pCopyDstLayouts`.

If `pCopySrcLayouts` is `NULL`, then the number of image layouts that are supported in [VkCopyImageToMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfo.html)::`srcImageLayout` and [VkCopyImageToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html)::`srcImageLayout` is returned in `copySrcLayoutCount`. Otherwise, `copySrcLayoutCount` **must** be set by the application to the number of elements in the `pCopySrcLayouts` array, and on return is overwritten with the number of values actually written to `pCopySrcLayouts`. If the value of `copySrcLayoutCount` is less than the number of image layouts that are supported, at most `copySrcLayoutCount` values will be written to `pCopySrcLayouts`. The implementation **must** include the [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) image layout in `pCopySrcLayouts`. If the [`unifiedImageLayouts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-unifiedImageLayouts) feature is supported, the implementation **must** include all the image layouts that are interchangeable with [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) in `pCopySrcLayouts`.

The `optimalTilingLayoutUUID` value can be used to ensure compatible data layouts when using the [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html) flag in [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html) and [vkCopyImageToMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html).

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
