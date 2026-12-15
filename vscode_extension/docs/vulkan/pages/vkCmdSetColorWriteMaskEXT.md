[**vkCmdSetColorWriteMaskEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetColorWriteMaskEXT.html) — Specify the color write masks for each attachment dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the color write masks, call:

```c
// Provided by VK_EXT_extended_dynamic_state3, VK_EXT_shader_object
void vkCmdSetColorWriteMaskEXT(
    VkCommandBuffer commandBuffer,
    uint32_t firstAttachment,
    uint32_t attachmentCount,
    const VkColorComponentFlags* pColorWriteMasks);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `firstAttachment` the first color attachment the color write masks apply to.
- `attachmentCount` the number of [VkColorComponentFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlags.html) values in the `pColorWriteMasks` array.
- `pColorWriteMasks` an array of [VkColorComponentFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlags.html) values that specify the color write masks of the corresponding attachments.

## Description

This command sets the color write masks of the specified attachments for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_COLOR\_WRITE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineColorBlendAttachmentState](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineColorBlendAttachmentState.html)::`colorWriteMask` values used to create the currently active pipeline.

> Formats with bits that are shared between components specified by [VkColorComponentFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlagBits.html), such as [VK\_FORMAT\_E5B9G9R9\_UFLOAT\_PACK32](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), cannot have their channels individually masked by this functionality; either all components that share bits have to be enabled, or none of them.

### Valid Usage

- At least one of the following **must** be true:

  - The [`extendedDynamicState3ColorWriteMask`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState3ColorWriteMask) feature is enabled
  - The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
- The sum of `firstAttachment` and `attachmentCount` **must** be less than or equal to [`maxColorAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxColorAttachments)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetColorWriteMaskEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkColorComponentFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorComponentFlags.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
