[**VkFilter**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) — Specify filters used for texture lookups

Possible values of the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`magFilter` and `minFilter` parameters, specifying filters used for texture lookups, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkFilter {
    VK_FILTER_NEAREST = 0,
    VK_FILTER_LINEAR = 1,
  // Provided by VK_EXT_filter_cubic
    VK_FILTER_CUBIC_EXT = 1000015000,
  // Provided by VK_IMG_filter_cubic
    VK_FILTER_CUBIC_IMG = VK_FILTER_CUBIC_EXT,
} VkFilter;
```

## Description

- [VK\_FILTER\_NEAREST](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) specifies nearest filtering.
- [VK\_FILTER\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) specifies linear filtering.
- [VK\_FILTER\_CUBIC\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html) specifies cubic filtering.

These filters are described in detail in [Texel Filtering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-texel-filtering).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html), [vkCmdBlitImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage.html)
