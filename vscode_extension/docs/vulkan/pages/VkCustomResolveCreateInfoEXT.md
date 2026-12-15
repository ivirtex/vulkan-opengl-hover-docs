[**VkCustomResolveCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCustomResolveCreateInfoEXT.html) — Structure specifying format info for custom resolves

The `VkCustomResolveCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_custom_resolve with VK_KHR_dynamic_rendering or VK_VERSION_1_3
typedef struct VkCustomResolveCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkBool32 customResolve;
    uint32_t colorAttachmentCount;
    const VkFormat* pColorAttachmentFormats;
    VkFormat depthAttachmentFormat;
    VkFormat stencilAttachmentFormat;
} VkCustomResolveCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `customResolve` indicates whether this pipeline will be used for a resolve operation.
- `colorAttachmentCount` is the number of entries in `pColorAttachmentFormats`.
- `pColorAttachmentFormats` is a pointer to an array of [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) values defining the format of color resolve attachments used in custom resolves in the same render pass.
- `depthAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the depth resolve attachment used in custom resolves in the same render pass.
- `stencilAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the stencil resolve attachment used in custom resolves in the same render pass.

## Description

If the `pNext` chain includes this structure for one of:

- a [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html) for a pipeline created without a [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html)
- a [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) for a secondary command buffer within a render pass instance begun with [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html).

it specifies the formats used in custom resolves within the same render pass. It also specifies that the corresponding object will be used in a render pass which contains a custom resolve operation.

If the `pNext` chain includes this structure for a [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) for a fragment shader object, it only specifies that the fragment shader will be used in a custom resolve operation.

If a graphics pipeline is created with a valid [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html), parameters of this structure are ignored.

If `customResolve` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the pipeline **can** only be used outside the custom resolve section. If `customResolve` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the pipeline **can** only be used inside the custom resolve section.

When a dynamic render pass instance contains a custom resolve operation and the [`dynamicRenderingUnusedAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingUnusedAttachments) feature is not enabled , all pipelines used to draw in such a render pass **must** include this structure and have identical format information in it. When a dynamic render pass does not contain a custom resolve operation and the [`dynamicRenderingUnusedAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingUnusedAttachments) feature is not enabled , all pipelines used to draw in such a render pass **must** not include this structure.

If the [`dynamicRenderingUnusedAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingUnusedAttachments) feature is enabled, then when this structure is not included in the `pNext` chain for [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), `customResolve` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), `colorAttachmentCount` is `0`, and `depthAttachmentFormat` and `stencilAttachmentFormat` are [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html).

If `depthAttachmentFormat`, `stencilAttachmentFormat`, or any element of `pColorAttachmentFormats` is [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it indicates that the corresponding attachment is unused within the resolve portion of the render pass. Valid formats indicate that an attachment **can** be used - but it is still valid to set the attachment to `NULL` when beginning rendering.

When passed as a `pNext` member to a [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) struct for use with fragment density maps, the `colorAttachmentCount`, `pColorAttachmentFormats`, `depthAttachmentFormat`, and `stencilAttachmentFormat` members of this struct are ignored. When not passed as a `pNext` member, `customResolve` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

### Valid Usage

- `colorAttachmentCount` **must** be less than or equal to [`maxColorAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxColorAttachments)
- If `depthAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it **must** be a format that includes a depth component
- If `depthAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it **must** be a format with [potential format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#potential-format-features) that include [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If any element of `pColorAttachmentFormats` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it **must** be a format with [potential format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#potential-format-features) that include [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) , or [VK\_FORMAT\_FEATURE\_2\_LINEAR\_COLOR\_ATTACHMENT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html) if the [`linearColorAttachment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-linearColorAttachment) feature is enabled
- If `stencilAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it **must** be a format that includes a stencil aspect
- If `stencilAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), it **must** be a format with [potential format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#potential-format-features) that include [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If `depthAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) and `stencilAttachmentFormat` is not [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), `depthAttachmentFormat` **must** equal `stencilAttachmentFormat`

## See Also

[VK\_EXT\_custom\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_resolve.html), [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
