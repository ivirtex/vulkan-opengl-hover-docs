[**VkImageSubresource**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html) — Structure specifying an image subresource

The `VkImageSubresource` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkImageSubresource {
    VkImageAspectFlags aspectMask;
    uint32_t mipLevel;
    uint32_t arrayLayer;
} VkImageSubresource;
```

## Members

- `aspectMask` is a [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html) value selecting the image *aspect*.
- `mipLevel` selects the mipmap level.
- `arrayLayer` selects the array layer.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html), [VkImageSubresource2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html), [VkSparseImageMemoryBind](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryBind.html), [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html)
