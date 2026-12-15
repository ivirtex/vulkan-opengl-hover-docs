[**VkPipelineColorBlendStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline color blend state

The `VkPipelineColorBlendStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineColorBlendStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineColorBlendStateCreateFlags flags;
    VkBool32 logicOpEnable;
    VkLogicOp logicOp;
    uint32_t attachmentCount;
    const VkPipelineColorBlendAttachmentState* pAttachments;
    float blendConstants[4];
} VkPipelineColorBlendStateCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPipelineColorBlendStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html) specifying additional color blending information.
- `logicOpEnable` controls whether to apply [Logical Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-logicop).
- `logicOp` selects which logical operation to apply.
- `attachmentCount` is the number of [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html) elements in `pAttachments`.
- `pAttachments` is a pointer to an array of [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html) structures defining blend state for each color attachment.
- `blendConstants` is a pointer to an array of four values used as the R, G, B, and A components of the blend constant that are used in blending, depending on the [blend factor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blendfactors).

### Valid Usage

- If the [`independentBlend`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-independentBlend) feature is not enabled, all elements of `pAttachments` **must** be identical
- If the [`logicOp`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-logicOp) feature is not enabled, `logicOpEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If `logicOpEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), `logicOp` **must** be a valid [VkLogicOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html) value
- If the [`rasterizationOrderColorAttachmentAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-rasterizationOrderColorAttachmentAccess) feature is not enabled, `flags` **must** not include [VK\_PIPELINE\_COLOR\_BLEND\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlagBits.html)
- If `attachmentCount` is not `0`, `pAttachments` **must** be a valid pointer to an array of `attachmentCount` valid [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html) structures

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkLogicOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkLogicOp.html), [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html), [VkPipelineColorBlendStateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendStateCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
