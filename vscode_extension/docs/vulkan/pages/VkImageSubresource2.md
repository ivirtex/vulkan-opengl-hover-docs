[**VkImageSubresource2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html) — Structure specifying an image subresource

The `VkImageSubresource2` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkImageSubresource2 {
    VkStructureType sType;
    void* pNext;
    VkImageSubresource imageSubresource;
} VkImageSubresource2;
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to VkImageSubresource2
typedef VkImageSubresource2 VkImageSubresource2KHR;
```

```c
// Provided by VK_EXT_host_image_copy, VK_EXT_image_compression_control
// Equivalent to VkImageSubresource2
typedef VkImageSubresource2 VkImageSubresource2EXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageSubresource` is a [VkImageSubresource](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html) structure.

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_EXT\_image\_compression\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html), [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDeviceImageSubresourceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageSubresourceInfo.html), [VkImageSubresource](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html), [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html), [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html)
