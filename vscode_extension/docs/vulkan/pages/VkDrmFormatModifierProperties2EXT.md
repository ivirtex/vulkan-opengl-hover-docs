[**VkDrmFormatModifierProperties2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html) — Structure specifying properties of a format when combined with a DRM format modifier

The [VkDrmFormatModifierProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html) structure describes properties of a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) when that format is combined with a [Linux DRM format modifier](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-drm-format-modifier). These properties, like those of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html), are independent of any particular image.

The [VkDrmFormatModifierProperties2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierProperties2EXT.html) structure is defined as:

```c
// Provided by VK_EXT_image_drm_format_modifier with VK_KHR_format_feature_flags2 or VK_VERSION_1_3
typedef struct VkDrmFormatModifierProperties2EXT {
    uint64_t drmFormatModifier;
    uint32_t drmFormatModifierPlaneCount;
    VkFormatFeatureFlags2 drmFormatModifierTilingFeatures;
} VkDrmFormatModifierProperties2EXT;
```

## Members

- `drmFormatModifier` is a *Linux DRM format modifier*.
- `drmFormatModifierPlaneCount` is the number of *memory planes* in any image created with `format` and `drmFormatModifier`. An image’s *memory planecount* is distinct from its *format planecount*, as explained below.
- `drmFormatModifierTilingFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) that are supported by any image created with `format` and `drmFormatModifier`.

## See Also

[VK\_EXT\_image\_drm\_format\_modifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_drm_format_modifier.html), [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkDrmFormatModifierPropertiesList2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrmFormatModifierPropertiesList2EXT.html), [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html)
