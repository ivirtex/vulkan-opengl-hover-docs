[**VkSamplerCustomBorderColorCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorCreateInfoEXT.html) — Structure specifying custom border color

In addition to the predefined border color values, applications **can** provide a custom border color value by including the `VkSamplerCustomBorderColorCreateInfoEXT` structure in the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`pNext` chain.

The `VkSamplerCustomBorderColorCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_custom_border_color
typedef struct VkSamplerCustomBorderColorCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkClearColorValue customBorderColor;
    VkFormat format;
} VkSamplerCustomBorderColorCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `customBorderColor` is a [VkClearColorValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearColorValue.html) representing the desired custom sampler border color.
- `format` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) representing the format of the sampled image view(s). This field may be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) if the [`customBorderColorWithoutFormat`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-customBorderColorWithoutFormat) feature is enabled.

## Description

> If `format` is a depth/stencil format, the aspect is determined by the value of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor`. If [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor` is [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), the depth aspect is considered. If [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor` is [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), the stencil aspect is considered.
>
> If `format` is [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor` is [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), and the sampler is used with an image with a stencil format, then the implementation **must** source the custom border color from either the first or second components of [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor` and **should** source it from the first component.

In some cases, implementations **may** return [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) instead of the specified custom border color when used on [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) queues that do not also support [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html). Undefined: values **may** also be returned in task shaders.

> Tests added in 2026 revealed issues around custom border colors on AMD in compute-only queues and with task shaders, that were not fixable in software. While this will be fixed in future hardware, there is no reasonable workaround for existing hardware. Use of standard border colors is unaffected.

### Valid Usage

- If `format` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and `format` is not a depth/stencil format then the [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html)::`borderColor` type **must** match the sampled type of the provided `format`, as shown in the *SPIR-V Type* column of the [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-numericformat](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-numericformat) table
- If the [`customBorderColorWithoutFormat`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-customBorderColorWithoutFormat) feature is not enabled then `format` **must** not be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- If the sampler is used to sample an image view of [VK\_FORMAT\_B4G4R4A4\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_B5G6R5\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_A1B5G5R5\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), or [VK\_FORMAT\_B5G5R5A1\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) format then `format` **must** not be [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## See Also

[VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html), [VkClearColorValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearColorValue.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkRegisterCustomBorderColorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterCustomBorderColorEXT.html)
