[**vkCmdSetPolygonModeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPolygonModeEXT.html) — Specify polygon mode dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the polygon mode, call:

```c
// Provided by VK_EXT_extended_dynamic_state3, VK_EXT_shader_object
void vkCmdSetPolygonModeEXT(
    VkCommandBuffer commandBuffer,
    VkPolygonMode polygonMode);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `polygonMode` specifies polygon mode.

## Description

This command sets the polygon mode for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_POLYGON\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html)::`polygonMode` value used to create the currently active pipeline.

### Valid Usage

- At least one of the following **must** be true:

  - The [`extendedDynamicState3PolygonMode`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState3PolygonMode) feature is enabled
  - The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
- If the [`fillModeNonSolid`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fillModeNonSolid) feature is not enabled, `polygonMode` **must** be [VK\_POLYGON\_MODE\_FILL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html) or [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)
- If the `VK_NV_fill_rectangle` extension is not enabled, `polygonMode` **must** not be [VK\_POLYGON\_MODE\_FILL\_RECTANGLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)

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

vkCmdSetPolygonModeEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPolygonMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkPolygonMode.html)
