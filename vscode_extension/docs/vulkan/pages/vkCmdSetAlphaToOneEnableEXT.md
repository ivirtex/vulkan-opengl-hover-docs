[**vkCmdSetAlphaToOneEnableEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetAlphaToOneEnableEXT.html) — Specify the alpha to one enable state dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the `alphaToOneEnable` state, call:

```c
// Provided by VK_EXT_extended_dynamic_state3, VK_EXT_shader_object
void vkCmdSetAlphaToOneEnableEXT(
    VkCommandBuffer commandBuffer,
    VkBool32 alphaToOneEnable);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `alphaToOneEnable` specifies the `alphaToOneEnable` state.

## Description

This command sets the `alphaToOneEnable` state for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_ONE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkPipelineMultisampleStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineMultisampleStateCreateInfo.html)::`alphaToOneEnable` value used to create the currently active pipeline.

### Valid Usage

- At least one of the following **must** be true:

  - The [`extendedDynamicState3AlphaToOneEnable`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState3AlphaToOneEnable) feature is enabled
  - The [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
- If the [`alphaToOne`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-alphaToOne) feature is not enabled, `alphaToOneEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)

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

vkCmdSetAlphaToOneEnableEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
