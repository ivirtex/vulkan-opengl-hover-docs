[**vkCmdBindVertexBuffers2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers2.html) — Bind vertex buffers to a command buffer and dynamically set strides

To bind vertex buffers, along with their sizes and strides, to a command buffer for use in subsequent drawing commands, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdBindVertexBuffers2(
    VkCommandBuffer commandBuffer,
    uint32_t firstBinding,
    uint32_t bindingCount,
    const VkBuffer* pBuffers,
    const VkDeviceSize* pOffsets,
    const VkDeviceSize* pSizes,
    const VkDeviceSize* pStrides);
```

```c
// Provided by VK_EXT_extended_dynamic_state, VK_EXT_shader_object
// Equivalent to vkCmdBindVertexBuffers2
void vkCmdBindVertexBuffers2EXT(
    VkCommandBuffer commandBuffer,
    uint32_t firstBinding,
    uint32_t bindingCount,
    const VkBuffer* pBuffers,
    const VkDeviceSize* pOffsets,
    const VkDeviceSize* pSizes,
    const VkDeviceSize* pStrides);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `firstBinding` is the index of the first vertex input binding whose state is updated by the command.
- `bindingCount` is the number of vertex input bindings whose state is updated by the command.
- `pBuffers` is a pointer to an array of buffer handles.
- `pOffsets` is a pointer to an array of buffer offsets.
- `pSizes` is `NULL` or a pointer to an array of the size in bytes of vertex data bound from `pBuffers`.
- `pStrides` is `NULL` or a pointer to an array of buffer strides.

## Description

The values taken from elements i of `pBuffers` and `pOffsets` replace the current state for the vertex input binding `firstBinding` + i, for i in \[0, `bindingCount`). The vertex input binding is updated to start at the offset indicated by `pOffsets`\[i] from the start of the buffer `pBuffers`\[i]. If `pSizes` is not `NULL` then `pSizes`\[i] specifies the bound size of the vertex buffer starting from the corresponding elements of `pBuffers`\[i] plus `pOffsets`\[i]. If `pSizes`\[i] is [VK\_WHOLE\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_WHOLE_SIZE.html) then the bound size is from `pBuffers`\[i] plus `pOffsets`\[i] to the end of the buffer `pBuffers`\[i]. All vertex input attributes that use each of these bindings will use these updated addresses in their address calculations for subsequent drawing commands. If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, elements of `pBuffers` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), and **can** be used by the vertex shader. If a vertex input attribute is bound to a vertex input binding that is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the values taken from memory are considered to be zero, and missing G, B, or A components are [filled with (0,0,1)](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fxvertex-input-extraction).

This command also [dynamically sets](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the byte strides between consecutive elements within buffer `pBuffers`\[i] to the corresponding `pStrides`\[i] value when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_BINDING\_STRIDE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`. Otherwise, strides are specified by the [VkVertexInputBindingDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html)::`stride` values used to create the currently active pipeline.

If drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects) or if the bound pipeline state object was also created with the [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) dynamic state enabled then [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html) **can** be used instead of `vkCmdBindVertexBuffers2` to set the stride.

> Unlike the static state to set the same, `pStrides` must be between 0 and the maximum extent of the attributes in the binding. [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html) does not have this restriction so can be used if other stride values are desired.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers2.html#_description)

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

vkCmdBindVertexBuffers2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_extended\_dynamic\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state.html), [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
