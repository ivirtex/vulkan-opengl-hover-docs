[**VkSamplerBorderColorComponentMappingCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerBorderColorComponentMappingCreateInfoEXT.html) — Structure specifying the component mapping of the border color

If the sampler is created with [VK\_BORDER\_COLOR\_FLOAT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VK\_BORDER\_COLOR\_INT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) `borderColor`, and that sampler will be combined with an image view that does not have an [identity swizzle](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views-identity-mappings), and [VkPhysicalDeviceBorderColorSwizzleFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBorderColorSwizzleFeaturesEXT.html)::`borderColorSwizzleFromImage` is not enabled, then it is necessary to specify the component mapping of the border color, by including the `VkSamplerBorderColorComponentMappingCreateInfoEXT` structure in the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain, to get defined results.

The `VkSamplerBorderColorComponentMappingCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_border_color_swizzle
typedef struct VkSamplerBorderColorComponentMappingCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkComponentMapping components;
    VkBool32 srgb;
} VkSamplerBorderColorComponentMappingCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `components` is a [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) structure specifying a remapping of the border color components.
- `srgb` indicates that the sampler will be combined with an image view that has an image format which is sRGB encoded.

## Description

The [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) `components` member describes a remapping from components of the border color to components of the vector returned by shader image instructions when the border color is used.

### Valid Usage

- The [`borderColorSwizzle`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-borderColorSwizzle) feature **must** be enabled

## See Also

[VK\_EXT\_border\_color\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_border_color_swizzle.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
