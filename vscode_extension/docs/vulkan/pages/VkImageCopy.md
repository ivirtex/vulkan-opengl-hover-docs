[**VkImageCopy**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy.html) — Structure specifying an image copy operation

The `VkImageCopy` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageCopy {
    VkImageSubresourceLayers srcSubresource;
    VkOffset3D srcOffset;
    VkImageSubresourceLayers dstSubresource;
    VkOffset3D dstOffset;
    VkExtent3D extent;
} VkImageCopy;
```

## Members

- `srcSubresource` and `dstSubresource` are [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) structures specifying the image subresources of the images used for the source and destination image data, respectively.
- `srcOffset` and `dstOffset` select the initial `x`, `y`, and `z` offsets in texels of the sub-regions of the source and destination image data.
- `extent` is the size in texels of the image to copy in `width`, `height` and `depth`.

### Valid Usage

- If the [VK\_KHR\_sampler\_ycbcr\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_ycbcr_conversion.html) extension is not enabled, and [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`apiVersion` is less than Vulkan 1.1, the `aspectMask` member of `srcSubresource` and `dstSubresource` **must** match
- If the [VK\_KHR\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance1.html) extension is not enabled, and [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`apiVersion` is less than Vulkan 1.1, the `layerCount` member of `srcSubresource` and `dstSubresource` **must** match
- `extent.width` **must** not be 0
- `extent.height` **must** not be 0
- `extent.depth` **must** not be 0

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkOffset3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset3D.html), [vkCmdCopyImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage.html)
