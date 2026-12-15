[**VkCopyImageInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageInfo2.html) — Structure specifying parameters of an image copy command

The `VkCopyImageInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkCopyImageInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkImage srcImage;
    VkImageLayout srcImageLayout;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkImageCopy2* pRegions;
} VkCopyImageInfo2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkCopyImageInfo2
typedef VkCopyImageInfo2 VkCopyImageInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcImage` is the source image.
- `srcImageLayout` is the current layout of the source image subresource.
- `dstImage` is the destination image.
- `dstImageLayout` is the current layout of the destination image subresource.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2.html) structures specifying the regions to copy.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageInfo2.html#_description)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage2.html), [vkCmdCopyImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage2.html)
