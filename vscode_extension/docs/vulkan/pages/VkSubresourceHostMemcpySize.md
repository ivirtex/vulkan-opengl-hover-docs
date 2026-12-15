[**VkSubresourceHostMemcpySize**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceHostMemcpySize.html) — Memory size needed to copy to or from an image on the host with VK_HOST_IMAGE_COPY_MEMCPY_BIT

To query the memory size needed to copy to or from an image using [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html) or [vkCopyImageToMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html) when the [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html) flag is specified, add a [VkSubresourceHostMemcpySize](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceHostMemcpySize.html) structure to the `pNext` chain of the [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html) structure in a call to [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html).

The `VkSubresourceHostMemcpySize` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkSubresourceHostMemcpySize {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize size;
} VkSubresourceHostMemcpySize;
```

```c
// Provided by VK_EXT_host_image_copy
// Equivalent to VkSubresourceHostMemcpySize
typedef VkSubresourceHostMemcpySize VkSubresourceHostMemcpySizeEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `size` is the size in bytes of the image subresource.

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
