[**VkSparseImageFormatProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html) — Structure specifying sparse image format properties

The `VkSparseImageFormatProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseImageFormatProperties {
    VkImageAspectFlags aspectMask;
    VkExtent3D imageGranularity;
    VkSparseImageFormatFlags flags;
} VkSparseImageFormatProperties;
```

## Members

- `aspectMask` is a bitmask of [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) specifying which aspects of the image the properties apply to.
- `imageGranularity` is the width, height, and depth of the sparse image block in texels.
- `flags` is a bitmask of [VkSparseImageFormatFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) specifying additional information about the sparse resource.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkExtent3D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent3D.html), [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html), [VkSparseImageFormatFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlags.html), [VkSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html), [VkSparseImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html), [vkGetPhysicalDeviceSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties.html)
