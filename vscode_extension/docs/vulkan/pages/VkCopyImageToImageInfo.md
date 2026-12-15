[**VkCopyImageToImageInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html) — Structure specifying parameters of an image to image host copy command

The `VkCopyImageToImageInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkCopyImageToImageInfo {
    VkStructureType sType;
    const void* pNext;
    VkHostImageCopyFlags flags;
    VkImage srcImage;
    VkImageLayout srcImageLayout;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkImageCopy2* pRegions;
} VkCopyImageToImageInfo;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkCopyImageToImageInfo
typedef VkCopyImageToImageInfo VkCopyImageToImageInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkHostImageCopyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBits.html) values describing additional copy parameters.
- `srcImage` is the source image.
- `srcImageLayout` is the layout of the source image subresources for the copy.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the copy.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2.html) structures specifying the regions to copy.

## Description

`vkCopyImageToImage` does not check whether the device memory associated with `srcImage` or `dstImage` is currently in use before performing the copy. The application **must** guarantee that any previously submitted command that writes to the copy regions has completed before the host performs the copy.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html#_description)

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkHostImageCopyFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlags.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCopyImageToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImage.html), [vkCopyImageToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImage.html)
