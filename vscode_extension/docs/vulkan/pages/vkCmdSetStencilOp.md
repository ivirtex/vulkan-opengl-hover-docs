[**vkCmdSetStencilOp**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html) — Set stencil operation dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the stencil operation, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdSetStencilOp(
    VkCommandBuffer commandBuffer,
    VkStencilFaceFlags faceMask,
    VkStencilOp failOp,
    VkStencilOp passOp,
    VkStencilOp depthFailOp,
    VkCompareOp compareOp);
```

```c
// Provided by VK_EXT_extended_dynamic_state, VK_EXT_shader_object
// Equivalent to vkCmdSetStencilOp
void vkCmdSetStencilOpEXT(
    VkCommandBuffer commandBuffer,
    VkStencilFaceFlags faceMask,
    VkStencilOp failOp,
    VkStencilOp passOp,
    VkStencilOp depthFailOp,
    VkCompareOp compareOp);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `faceMask` is a bitmask of [VkStencilFaceFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) specifying the set of stencil state for which to update the stencil operation.
- `failOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that fail the stencil test.
- `passOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that pass both the depth and stencil tests.
- `depthFailOp` is a [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html) value specifying the action performed on samples that pass the stencil test and fail the depth test.
- `compareOp` is a [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) value specifying the comparison operator used in the stencil test.

## Description

This command sets the stencil operation for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_STENCIL\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the corresponding `VkPipelineDepthStencilStateCreateInfo`::`failOp`, `passOp`, `depthFailOp`, and `compareOp` values used to create the currently active pipeline, for both front and back faces.

### Valid Usage

- At least one of the following **must** be true:

  - the [`extendedDynamicState`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedDynamicState) feature is enabled
  - the [`shaderObject`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderObject) feature is enabled
  - the value of [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html)::`apiVersion` used to create the [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) parent of `commandBuffer` is greater than or equal to Version 1.3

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

vkCmdSetStencilOp is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), [VkStencilFaceFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlags.html), [VkStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOp.html)
