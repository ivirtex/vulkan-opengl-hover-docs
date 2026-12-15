[**vkGetImageSubresourceLayout2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html) — Retrieve information about an image subresource

To query the memory layout of an image subresource, call:

```c
// Provided by VK_VERSION_1_4
void vkGetImageSubresourceLayout2(
    VkDevice device,
    VkImage image,
    const VkImageSubresource2* pSubresource,
    VkSubresourceLayout2* pLayout);
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to vkGetImageSubresourceLayout2
void vkGetImageSubresourceLayout2KHR(
    VkDevice device,
    VkImage image,
    const VkImageSubresource2* pSubresource,
    VkSubresourceLayout2* pLayout);
```

```c
// Provided by VK_EXT_host_image_copy, VK_EXT_image_compression_control
// Equivalent to vkGetImageSubresourceLayout2
void vkGetImageSubresourceLayout2EXT(
    VkDevice device,
    VkImage image,
    const VkImageSubresource2* pSubresource,
    VkSubresourceLayout2* pLayout);
```

## Parameters

- `device` is the logical device that owns the image.
- `image` is the image whose layout is being queried.
- `pSubresource` is a pointer to a [VkImageSubresource2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html) structure selecting a specific image for the image subresource.
- `pLayout` is a pointer to a [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html) structure in which the layout is returned.

## Description

`vkGetImageSubresourceLayout2` behaves similarly to [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html), with the ability to specify extended inputs via chained input structures, and to return extended information via chained output structures.

It is legal to call `vkGetImageSubresourceLayout2` with an `image` created with `tiling` equal to [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), but the members of [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html)::`subresourceLayout` will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) in this case.

> Structures chained from [VkImageSubresource2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html)::`pNext` will also be updated when `tiling` is equal to [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html#_description)

## See Also

[VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html), [VK\_EXT\_image\_compression\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html), [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageSubresource2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html), [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html)
