[**VkDrmFormatModifierPropertiesList2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesList2EXT.html) — Structure specifying the list of DRM format modifiers supported for a format

The list of [Linux DRM format modifiers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-drm-format-modifier) compatible with a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) **can** be obtained by adding a [VkDrmFormatModifierPropertiesList2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesList2EXT.html) structure to the `pNext` chain of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html).

The [VkDrmFormatModifierPropertiesList2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesList2EXT.html) structure is defined as:

```c
// Provided by VK_EXT_image_drm_format_modifier with VK_KHR_format_feature_flags2 or VK_VERSION_1_3
typedef struct VkDrmFormatModifierPropertiesList2EXT {
    VkStructureType sType;
    void* pNext;
    uint32_t drmFormatModifierCount;
    VkDrmFormatModifierProperties2EXT* pDrmFormatModifierProperties;
} VkDrmFormatModifierPropertiesList2EXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `drmFormatModifierCount` is an inout parameter related to the number of modifiers compatible with the `format`, as described below.
- `pDrmFormatModifierProperties` is either `NULL` or a pointer to an array of [VkDrmFormatModifierProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html) structures.

## Description

If `pDrmFormatModifierProperties` is `NULL`, the number of modifiers compatible with the queried `format` is returned in `drmFormatModifierCount`. Otherwise, the application **must** set `drmFormatModifierCount` to the length of the array `pDrmFormatModifierProperties`; the function will write at most `drmFormatModifierCount` elements to the array, and will return in `drmFormatModifierCount` the number of elements written.

Among the elements in array `pDrmFormatModifierProperties`, each returned `drmFormatModifier` **must** be unique.

Among the elements in array `pDrmFormatModifierProperties`, the bits reported in `drmFormatModifierTilingFeatures` **must** include the bits reported in the corresponding element of `VkDrmFormatModifierPropertiesListEXT`::`pDrmFormatModifierProperties`.

## See Also

[VK\_EXT\_image\_drm\_format\_modifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_drm_format_modifier.html), [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkDrmFormatModifierProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
