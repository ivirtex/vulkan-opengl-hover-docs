[**VkPipelineCoverageToColorStateCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageToColorStateCreateInfoNV.html) — Structure specifying whether fragment coverage replaces a color

The `VkPipelineCoverageToColorStateCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_fragment_coverage_to_color
typedef struct VkPipelineCoverageToColorStateCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkPipelineCoverageToColorStateCreateFlagsNV flags;
    VkBool32 coverageToColorEnable;
    uint32_t coverageToColorLocation;
} VkPipelineCoverageToColorStateCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `coverageToColorEnable` controls whether the fragment coverage value replaces a fragment color output.
- `coverageToColorLocation` controls which fragment shader color output value is replaced.

## Description

If the `pNext` chain of [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html) includes a `VkPipelineCoverageToColorStateCreateInfoNV` structure, then that structure controls whether the fragment coverage is substituted for a fragment color output and, if so, which output is replaced.

If `coverageToColorEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the [coverage mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-multisampling-coverage-mask) replaces the first component of the color value corresponding to the fragment shader output location with `Location` equal to `coverageToColorLocation` and `Index` equal to zero. If the color attachment format has fewer bits than the coverage mask, the low bits of the sample coverage mask are taken without any clamping. If the color attachment format has more bits than the coverage mask, the high bits of the sample coverage mask are filled with zeros.

If `coverageToColorEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), these operations are skipped. If this structure is not included in the `pNext` chain, it is as if `coverageToColorEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

### Valid Usage

- If `coverageToColorEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the render pass subpass indicated by [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`renderPass` and [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html)::`subpass` **must** have a color attachment at the location selected by `coverageToColorLocation`, with a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of [VK\_FORMAT\_R8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R8\_SINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R16\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R16\_SINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VK\_FORMAT\_R32\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), or [VK\_FORMAT\_R32\_SINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## See Also

[VK\_NV\_fragment\_coverage\_to\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_fragment_coverage_to_color.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkPipelineCoverageToColorStateCreateFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCoverageToColorStateCreateFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
