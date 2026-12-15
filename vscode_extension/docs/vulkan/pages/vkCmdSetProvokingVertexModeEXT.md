[**vkCmdSetProvokingVertexModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetProvokingVertexModeEXT.html) — Specify the provoking vertex mode dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the `provokingVertexMode` state, call:

```c
// Provided by VK_EXT_extended_dynamic_state3 with VK_EXT_provoking_vertex, VK_EXT_provoking_vertex with VK_EXT_shader_object
void vkCmdSetProvokingVertexModeEXT(
    VkCommandBuffer commandBuffer,
    VkProvokingVertexModeEXT provokingVertexMode);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `provokingVertexMode` specifies the `provokingVertexMode` state.

## Description

This command sets the `provokingVertexMode` state for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_PROVOKING\_VERTEX\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineRasterizationProvokingVertexStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationProvokingVertexStateCreateInfoEXT.html)::`provokingVertexMode` value used to create the currently active pipeline.

### Valid Usage

- At least one of the following **must** be true:

  - The [`extendedDynamicState3ProvokingVertexMode`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState3ProvokingVertexMode) feature is enabled
  - The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
- If `provokingVertexMode` is [VK\_PROVOKING\_VERTEX\_MODE\_LAST\_VERTEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html), then the [`provokingVertexLast`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-provokingVertexLast) feature **must** be enabled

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

vkCmdSetProvokingVertexModeEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_provoking\_vertex](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_provoking_vertex.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkProvokingVertexModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkProvokingVertexModeEXT.html)
