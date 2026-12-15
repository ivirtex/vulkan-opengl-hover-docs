[**VkCopyMemoryToImageInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html) — Structure specifying parameters of host memory to image copy command

The `VkCopyMemoryToImageInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkCopyMemoryToImageInfo {
    VkStructureType sType;
    const void* pNext;
    VkHostImageCopyFlags flags;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkMemoryToImageCopy* pRegions;
} VkCopyMemoryToImageInfo;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkCopyMemoryToImageInfo
typedef VkCopyMemoryToImageInfo VkCopyMemoryToImageInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkHostImageCopyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBits.html) values describing additional copy parameters.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the copy.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkMemoryToImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryToImageCopy.html) structures specifying the regions to copy.

## Description

`vkCopyMemoryToImage` does not check whether the device memory associated with `dstImage` is currently in use before performing the copy. The application **must** guarantee that any previously submitted command that reads from or writes to the copy regions has completed before the host performs the copy.

Copy regions for the image **must** be aligned to a multiple of the texel block extent in each dimension, except at the edges of the image, where region extents **must** match the edge of the image.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html#_description)

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkHostImageCopyFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlags.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkMemoryToImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryToImageCopy.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html), [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html)
