[**vkCmdSetStencilReference**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilReference.html) — Set stencil reference value dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the stencil reference value, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdSetStencilReference(
    VkCommandBuffer commandBuffer,
    VkStencilFaceFlags faceMask,
    uint32_t reference);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `faceMask` is a bitmask of [VkStencilFaceFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlagBits.html) specifying the set of stencil state for which to update the reference value, as described above for [vkCmdSetStencilCompareMask](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilCompareMask.html).
- `reference` is the new value to use as the stencil reference value.

## Description

This command sets the stencil reference value for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_STENCIL\_REFERENCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, this state is specified by the [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html)::`reference` value used to create the currently active pipeline, for both front and back faces.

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

vkCmdSetStencilReference is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkStencilFaceFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilFaceFlags.html)
