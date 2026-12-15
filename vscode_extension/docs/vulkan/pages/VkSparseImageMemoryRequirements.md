[**VkSparseImageMemoryRequirements**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements.html) — Structure specifying sparse image memory requirements

The `VkSparseImageMemoryRequirements` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSparseImageMemoryRequirements {
    VkSparseImageFormatProperties formatProperties;
    uint32_t imageMipTailFirstLod;
    VkDeviceSize imageMipTailSize;
    VkDeviceSize imageMipTailOffset;
    VkDeviceSize imageMipTailStride;
} VkSparseImageMemoryRequirements;
```

## Members

- `formatProperties` is a [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html) structure specifying properties of the image format.
- `imageMipTailFirstLod` is the first mip level at which image subresources are included in the mip tail region.
- `imageMipTailSize` is the memory size (in bytes) of the mip tail region. If `formatProperties.flags` contains [VK\_SPARSE\_IMAGE\_FORMAT\_SINGLE\_MIPTAIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html), this is the size of the whole mip tail, otherwise this is the size of the mip tail of a single array layer. This value is guaranteed to be a multiple of the sparse block size in bytes.
- `imageMipTailOffset` is the opaque memory offset used with [VkSparseImageOpaqueMemoryBindInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageOpaqueMemoryBindInfo.html) to bind the mip tail region(s).
- `imageMipTailStride` is the offset stride between each array-layer’s mip tail, if `formatProperties.flags` does not contain [VK\_SPARSE\_IMAGE\_FORMAT\_SINGLE\_MIPTAIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatFlagBits.html) (otherwise the value is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison)).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html), [VkSparseImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements2.html), [vkGetImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements.html)
