[**VkBlitImageInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html) — Structure specifying parameters of blit image command

The `VkBlitImageInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkBlitImageInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkImage srcImage;
    VkImageLayout srcImageLayout;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkImageBlit2* pRegions;
    VkFilter filter;
} VkBlitImageInfo2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkBlitImageInfo2
typedef VkBlitImageInfo2 VkBlitImageInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcImage` is the source image.
- `srcImageLayout` is the layout of the source image subresources for the blit.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the blit.
- `regionCount` is the number of regions to blit.
- `pRegions` is a pointer to an array of [VkImageBlit2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html) structures specifying the regions to blit.
- `filter` is a [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) specifying the filter to apply if the blits require scaling.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html#_description)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageBlit2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBlitImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2.html), [vkCmdBlitImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2.html)
