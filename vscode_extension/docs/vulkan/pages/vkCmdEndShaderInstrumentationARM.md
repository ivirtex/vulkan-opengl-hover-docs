[**vkCmdEndShaderInstrumentationARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndShaderInstrumentationARM.html) — End shader instrumentation

To end shader instrumentation, call:

```c
// Provided by VK_ARM_shader_instrumentation
void vkCmdEndShaderInstrumentationARM(
    VkCommandBuffer commandBuffer);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.

## Description

Once recorded, shader instrumentation is no longer considered *active* within the command buffer.

### Valid Usage

- Shader instrumentation **must** be active within `commandBuffer`
- `commandBuffer` **must** not be a protected command buffer

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdEndShaderInstrumentationARM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
