[**vkGetImageSubresourceLayout**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html) — Retrieve information about an image subresource

To query the memory layout of an image subresource, call:

```c
// Provided by VK_VERSION_1_0
void vkGetImageSubresourceLayout(
    VkDevice device,
    VkImage image,
    const VkImageSubresource* pSubresource,
    VkSubresourceLayout* pLayout);
```

## Parameters

- `device` is the logical device that owns the image.
- `image` is the image whose layout is being queried.
- `pSubresource` is a pointer to a [VkImageSubresource](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html) structure selecting a specific image subresource from the image.
- `pLayout` is a pointer to a [VkSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html) structure in which the layout is returned.

## Description

If the image is [linear](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-linear-resource), then the returned layout is valid for [host access](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-device-hostaccess).

If the image’s tiling is [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) and its format is a [multi-planar format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar), then `vkGetImageSubresourceLayout` describes one *format plane* of the image. If the image’s tiling is [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), then `vkGetImageSubresourceLayout` describes one *memory plane* of the image. If the image’s tiling is [VK\_IMAGE\_TILING\_DRM\_FORMAT\_MODIFIER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) and the image is [non-linear](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-linear-resource), then the returned layout has an implementation-dependent meaning; the vendor of the image’s [DRM format modifier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-drm-format-modifier) **may** provide documentation that explains how to interpret the returned layout.

`vkGetImageSubresourceLayout` is invariant for the lifetime of a single image. However, the subresource layout of images in Android hardware buffer or QNX Screen buffer external memory is not known until the image has been bound to memory, so applications **must** not call [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html) for such an image before it has been bound.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageSubresource](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource.html), [VkSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html)
