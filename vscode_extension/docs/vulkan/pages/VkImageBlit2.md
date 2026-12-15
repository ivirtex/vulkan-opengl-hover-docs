[**VkImageBlit2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html) — Structure specifying an image blit operation

The `VkImageBlit2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkImageBlit2 {
    VkStructureType sType;
    const void* pNext;
    VkImageSubresourceLayers srcSubresource;
    VkOffset3D srcOffsets[2];
    VkImageSubresourceLayers dstSubresource;
    VkOffset3D dstOffsets[2];
} VkImageBlit2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkImageBlit2
typedef VkImageBlit2 VkImageBlit2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcSubresource` is the subresource to blit from.
- `srcOffsets` is a pointer to an array of two [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html) structures specifying the bounds of the source region within `srcSubresource`.
- `dstSubresource` is the subresource to blit into.
- `dstOffsets` is a pointer to an array of two [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html) structures specifying the bounds of the destination region within `dstSubresource`.

## Description

For each element of the `pRegions` array, a blit operation is performed for the specified source and destination regions.

### Valid Usage

- The `aspectMask` member of `srcSubresource` and `dstSubresource` **must** match
- The [layer count](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-image-subresource-layer-count) of `srcSubresource` and `dstSubresource` **must** match

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
