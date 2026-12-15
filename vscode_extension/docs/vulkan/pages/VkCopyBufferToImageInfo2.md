[**VkCopyBufferToImageInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferToImageInfo2.html) — Structure specifying parameters of a buffer to image copy command

The `VkCopyBufferToImageInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkCopyBufferToImageInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkBuffer srcBuffer;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkBufferImageCopy2* pRegions;
} VkCopyBufferToImageInfo2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkCopyBufferToImageInfo2
typedef VkCopyBufferToImageInfo2 VkCopyBufferToImageInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcBuffer` is the source buffer.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the copy.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html) structures specifying the regions to copy.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferToImageInfo2.html#_description)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyBufferToImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2.html), [vkCmdCopyBufferToImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2.html)
