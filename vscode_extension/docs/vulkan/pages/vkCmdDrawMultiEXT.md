[**vkCmdDrawMultiEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMultiEXT.html) — Draw primitives

To record an ordered sequence of draws which have no state changes between them, call:

```c
// Provided by VK_EXT_multi_draw
void vkCmdDrawMultiEXT(
    VkCommandBuffer commandBuffer,
    uint32_t drawCount,
    const VkMultiDrawInfoEXT* pVertexInfo,
    uint32_t instanceCount,
    uint32_t firstInstance,
    uint32_t stride);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `drawCount` is the number of draws to execute, and **can** be zero.
- `pVertexInfo` is a pointer to an array of [VkMultiDrawInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiDrawInfoEXT.html) with vertex information to be drawn.
- `instanceCount` is the number of instances per draw.
- `firstInstance` is the instance ID of the first instance in each draw.
- `stride` is the byte stride between consecutive elements of `pVertexInfo`.

## Description

The number of draws recorded is `drawCount`, with each draw reading, sequentially, a `firstVertex` and a `vertexCount` from `pVertexInfo`. For each recorded draw, primitives are assembled as for [vkCmdDraw](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDraw.html), and drawn `instanceCount` times with `instanceIndex` starting with `firstInstance` and sequentially for each instance.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMultiEXT.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDrawMultiEXT is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_multi\_draw](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multi_draw.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkMultiDrawInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiDrawInfoEXT.html)
