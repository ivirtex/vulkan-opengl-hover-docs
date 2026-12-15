[**VkImageDrmFormatModifierExplicitCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html) — Specify that an image be created with the provided DRM format modifier and explicit memory layout

If the `pNext` chain of [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) includes a [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html) structure, then the image will be created with the [Linux DRM format modifier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-drm-format-modifier) and memory layout defined by the structure.

The [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html) structure is defined as:

```c
// Provided by VK_EXT_image_drm_format_modifier
typedef struct VkImageDrmFormatModifierExplicitCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint64_t drmFormatModifier;
    uint32_t drmFormatModifierPlaneCount;
    const VkSubresourceLayout* pPlaneLayouts;
} VkImageDrmFormatModifierExplicitCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `drmFormatModifier` is the *Linux DRM format modifier* with which the image will be created.
- `drmFormatModifierPlaneCount` is the number of *memory planes* in the image (as reported by [VkDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesEXT.html)) as well as the length of the `pPlaneLayouts` array.
- `pPlaneLayouts` is a pointer to an array of [VkSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html) structures describing the image’s *memory planes*.

## Description

The `i`th member of `pPlaneLayouts` describes the layout of the image’s `i`th *memory plane* (that is, `VK_IMAGE_ASPECT_MEMORY_PLANE_i_BIT_EXT`). In each element of `pPlaneLayouts`, the implementation **must** ignore `size`. The implementation calculates the size of each plane, which the application **can** query with [vkGetImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout.html).

When creating an image with [VkImageDrmFormatModifierExplicitCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDrmFormatModifierExplicitCreateInfoEXT.html), it is the application’s responsibility to satisfy all valid usage requirements. However, the implementation **must** validate that the provided `pPlaneLayouts`, when combined with the provided `drmFormatModifier` and other creation parameters in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) and its `pNext` chain, produce a valid image. (This validation is necessarily implementation-dependent and outside the scope of Vulkan, and therefore not described by valid usage requirements). If this validation fails, then [vkCreateImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateImage.html) returns [VK\_ERROR\_INVALID\_DRM\_FORMAT\_MODIFIER\_PLANE\_LAYOUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

### Valid Usage

- `drmFormatModifier` **must** be compatible with the parameters in [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) and its `pNext` chain, as determined by querying [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html) extended with [VkPhysicalDeviceImageDrmFormatModifierInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageDrmFormatModifierInfoEXT.html)
- `drmFormatModifierPlaneCount` **must** be equal to the [VkDrmFormatModifierPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesEXT.html)::`drmFormatModifierPlaneCount` associated with [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`format` and `drmFormatModifier`, as found by querying [VkDrmFormatModifierPropertiesListEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesListEXT.html)
- For each element of `pPlaneLayouts`, `size` **must** be 0
- For each element of `pPlaneLayouts`, `arrayPitch` **must** be 0 if [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`arrayLayers` is 1
- For each element of `pPlaneLayouts`, `depthPitch` **must** be 0 if [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`extent.depth` is 1

## See Also

[VK\_EXT\_image\_drm\_format\_modifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_drm_format_modifier.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout.html)
