[**VkImageBlit**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit.html) — Structure specifying an image blit operation

The `VkImageBlit` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageBlit {
    VkImageSubresourceLayers srcSubresource;
    VkOffset3D srcOffsets[2];
    VkImageSubresourceLayers dstSubresource;
    VkOffset3D dstOffsets[2];
} VkImageBlit;
```

## Members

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

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [vkCmdBlitImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage.html)
