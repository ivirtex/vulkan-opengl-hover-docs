[**VkPipelineColorWriteCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorWriteCreateInfoEXT.html) — Structure specifying color write state of a newly created pipeline

The `VkPipelineColorWriteCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_color_write_enable
typedef struct VkPipelineColorWriteCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t attachmentCount;
    const VkBool32* pColorWriteEnables;
} VkPipelineColorWriteCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `attachmentCount` is the number of [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) elements in `pColorWriteEnables`.
- `pColorWriteEnables` is a pointer to an array of per target attachment boolean values specifying whether color writes are enabled for the given attachment.

## Description

When this structure is included in the `pNext` chain of [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html), it defines per-attachment color write state. If this structure is not included in the `pNext` chain, it is equivalent to specifying this structure with `attachmentCount` equal to the `attachmentCount` member of [VkPipelineColorBlendStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html), and `pColorWriteEnables` pointing to an array of as many [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) values.

If the [`colorWriteEnable`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-colorWriteEnable) feature is not enabled, all [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html) elements in the `pColorWriteEnables` array **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html).

Color Write Enable interacts with the [Color Write Mask](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-color-write-mask) as follows:

- If `colorWriteEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), writes to the attachment are determined by the `colorWriteMask`.
- If `colorWriteEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the `colorWriteMask` is ignored and writes to all components of the attachment are disabled. This is equivalent to specifying a `colorWriteMask` of 0.

### Valid Usage

- If the [`colorWriteEnable`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-colorWriteEnable) feature is not enabled, all elements of `pColorWriteEnables` **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If either the pipeline is being created with any of [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_EQUATION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html), or [VK\_DYNAMIC\_STATE\_COLOR\_WRITE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic states not set , or the `VK_EXT_blend_operation_advanced` extension is enabled and [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ADVANCED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) is not set , `attachmentCount` **must** be equal to the `attachmentCount` member of the `VkPipelineColorBlendStateCreateInfo` structure specified during pipeline creation
- `attachmentCount` **must** be less than or equal to [`maxColorAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxColorAttachments)

## See Also

[VK\_EXT\_color\_write\_enable](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_color_write_enable.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
