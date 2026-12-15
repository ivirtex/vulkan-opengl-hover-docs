[**VkBufferImageCopy2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html) — Structure specifying a buffer image copy operation

For both [vkCmdCopyBufferToImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2.html) and [vkCmdCopyImageToBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2.html), each element of `pRegions` is a structure defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkBufferImageCopy2 {
    VkStructureType sType;
    const void* pNext;
    VkDeviceSize bufferOffset;
    uint32_t bufferRowLength;
    uint32_t bufferImageHeight;
    VkImageSubresourceLayers imageSubresource;
    VkOffset3D imageOffset;
    VkExtent3D imageExtent;
} VkBufferImageCopy2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkBufferImageCopy2
typedef VkBufferImageCopy2 VkBufferImageCopy2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `bufferOffset` is the offset in bytes from the start of the buffer object where the image data is copied from or to.
- `bufferRowLength` and `bufferImageHeight` specify in texels a subregion of a larger two- or three-dimensional image in buffer memory, and control the addressing calculations. If either of these values is zero, that aspect of the buffer memory is considered to be tightly packed according to the `imageExtent`.
- `imageSubresource` is a [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) used to specify the specific image subresources of the image used for the source or destination image data.
- `imageOffset` selects the initial `x`, `y`, `z` offsets in texels of the sub-region of the source or destination image data.
- `imageExtent` is the size in texels of the image to copy in `width`, `height` and `depth`.

## Description

This structure is functionally identical to [VkBufferImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy.html), but adds `sType` and `pNext` parameters, allowing it to be more easily extended.

### Valid Usage

- `bufferRowLength` **must** be `0`, or greater than or equal to the `width` member of `imageExtent`
- `bufferImageHeight` **must** be `0`, or greater than or equal to the `height` member of `imageExtent`
- The `aspectMask` member of `imageSubresource` **must** only have a single bit set
- `imageExtent.width` **must** not be 0
- `imageExtent.height` **must** not be 0
- `imageExtent.depth` **must** not be 0

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCopyBufferToImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferToImageInfo2.html), [VkCopyImageToBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToBufferInfo2.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
