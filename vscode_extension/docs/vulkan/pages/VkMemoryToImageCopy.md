[**VkMemoryToImageCopy**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryToImageCopy.html) — Structure specifying a host memory to image copy operation

Each element of [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html)::`pRegions` is a structure defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkMemoryToImageCopy {
    VkStructureType sType;
    const void* pNext;
    const void* pHostPointer;
    uint32_t memoryRowLength;
    uint32_t memoryImageHeight;
    VkImageSubresourceLayers imageSubresource;
    VkOffset3D imageOffset;
    VkExtent3D imageExtent;
} VkMemoryToImageCopy;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkMemoryToImageCopy
typedef VkMemoryToImageCopy VkMemoryToImageCopyEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pHostPointer` is the host memory address which is the source of the copy.
- `memoryRowLength` and `memoryImageHeight` specify in texels a subregion of a larger two- or three-dimensional image in host memory, and control the addressing calculations. If either of these values is zero, that aspect of the host memory is considered to be tightly packed according to the `imageExtent`.
- `imageSubresource` is a [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) used to specify the specific image subresources of the image used for the source or destination image data.
- `imageOffset` selects the initial `x`, `y`, `z` offsets in texels of the sub-region of the destination image data.
- `imageExtent` is the size in texels of the image to copy in `width`, `height` and `depth`.

## Description

This structure is functionally similar to [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html), except it defines host memory as the source of copy instead of a buffer. In particular, the same data packing rules and restrictions as that structure apply here as well.

### Valid Usage

- `pHostPointer` **must** point to memory that is large enough to contain all memory locations that are accessed according to [Buffer and Image Addressing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-buffers-images-addressing)

<!--THE END-->

- `memoryRowLength` **must** be `0`, or greater than or equal to the `width` member of `imageExtent`
- `memoryImageHeight` **must** be `0`, or greater than or equal to the `height` member of `imageExtent`
- The `aspectMask` member of `imageSubresource` **must** only have a single bit set
- `imageExtent.width` **must** not be 0
- `imageExtent.height` **must** not be 0
- `imageExtent.depth` **must** not be 0

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
