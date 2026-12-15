[**vkCmdEndConditionalRenderingEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndConditionalRenderingEXT.html) — Define the end of a conditional rendering block

To end conditional rendering, call:

```c
// Provided by VK_EXT_conditional_rendering
void vkCmdEndConditionalRenderingEXT(
    VkCommandBuffer commandBuffer);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.

## Description

Once ended, conditional rendering becomes inactive.

### Valid Usage

- Conditional rendering **must** be [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-conditional-rendering)
- If conditional rendering was made [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-conditional-rendering) outside of a render pass instance, it **must** not be ended inside a render pass instance
- If conditional rendering was made [active](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#active-conditional-rendering) within a subpass it **must** be ended in the same subpass

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdEndConditionalRenderingEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_conditional\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_conditional_rendering.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
