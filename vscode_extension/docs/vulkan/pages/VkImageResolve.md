[**VkImageResolve**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve.html) — Structure specifying an image resolve operation

The `VkImageResolve` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageResolve {
    VkImageSubresourceLayers srcSubresource;
    VkOffset3D srcOffset;
    VkImageSubresourceLayers dstSubresource;
    VkOffset3D dstOffset;
    VkExtent3D extent;
} VkImageResolve;
```

## Members

- `srcSubresource` and `dstSubresource` are [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) structures specifying the image subresources of the images used for the source and destination image data, respectively. Resolve of depth/stencil images is not supported. [VkImageResolve2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve2.html) **can** support resolve of depth/stencil images with [`maintenance10`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance10) instead.
- `srcOffset` and `dstOffset` select the initial `x`, `y`, and `z` offsets in texels of the sub-regions of the source and destination image data.
- `extent` is the size in texels of the source image to resolve in `width`, `height` and `depth`.

### Valid Usage

- The `aspectMask` member of `srcSubresource` and `dstSubresource` **must** only contain [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)

<!--THE END-->

- The [layer count](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies-image-subresource-layer-count) of `srcSubresource` and `dstSubresource` **must** match

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [vkCmdResolveImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage.html)
