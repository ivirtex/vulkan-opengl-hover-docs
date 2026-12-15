[**VkBorderColor**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) — Specify border color used for texture lookups

Possible values of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor`, specifying the border color used for texture lookups, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkBorderColor {
    VK_BORDER_COLOR_FLOAT_TRANSPARENT_BLACK = 0,
    VK_BORDER_COLOR_INT_TRANSPARENT_BLACK = 1,
    VK_BORDER_COLOR_FLOAT_OPAQUE_BLACK = 2,
    VK_BORDER_COLOR_INT_OPAQUE_BLACK = 3,
    VK_BORDER_COLOR_FLOAT_OPAQUE_WHITE = 4,
    VK_BORDER_COLOR_INT_OPAQUE_WHITE = 5,
  // Provided by VK_EXT_custom_border_color
    VK_BORDER_COLOR_FLOAT_CUSTOM_EXT = 1000287003,
  // Provided by VK_EXT_custom_border_color
    VK_BORDER_COLOR_INT_CUSTOM_EXT = 1000287004,
} VkBorderColor;
```

## Description

- [VK\_BORDER\_COLOR\_FLOAT\_TRANSPARENT\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies a transparent, floating-point format, black color.
- [VK\_BORDER\_COLOR\_INT\_TRANSPARENT\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies a transparent, integer format, black color.
- [VK\_BORDER\_COLOR\_FLOAT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies an opaque, floating-point format, black color.
- [VK\_BORDER\_COLOR\_INT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies an opaque, integer format, black color.
- [VK\_BORDER\_COLOR\_FLOAT\_OPAQUE\_WHITE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies an opaque, floating-point format, white color.
- [VK\_BORDER\_COLOR\_INT\_OPAQUE\_WHITE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies an opaque, integer format, white color.
- [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies that a [VkSamplerCustomBorderColorCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorCreateInfoEXT.html) structure is included in the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain containing the color data in floating-point format.
- [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) specifies that a [VkSamplerCustomBorderColorCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorCreateInfoEXT.html) structure is included in the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain containing the color data in integer format.

These colors are described in detail in [Border Replacement](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-border-replacement).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)
