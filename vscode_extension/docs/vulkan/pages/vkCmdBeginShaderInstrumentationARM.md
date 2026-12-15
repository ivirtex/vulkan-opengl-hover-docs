[**vkCmdBeginShaderInstrumentationARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginShaderInstrumentationARM.html) — Begin shader instrumentation

To begin shader instrumentation, call:

```c
// Provided by VK_ARM_shader_instrumentation
void vkCmdBeginShaderInstrumentationARM(
    VkCommandBuffer commandBuffer,
    VkShaderInstrumentationARM instrumentation);
```

## Parameters

- `commandBuffer` is the command buffer into which this command will be recorded.
- `instrumentation` is the handle of the shader instrumentation object that will capture the metrics.

## Description

After beginning shader instrumentation, shader instrumentation is considered *active* within the command buffer it was called in until shader instrumentation is ended.

The shader instrumentation object has an implicit result index where the per-shader metrics will be written. The result index is set to 0 when the object is created by calling `vkCreateShaderInstrumentationARM`, and incremented by `1` for each draw, dispatch, and ray tracing command recorded while the shader instrumentation object is active.

The result index is also incremented by `1` when [vkCmdExecuteGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteGeneratedCommandsEXT.html) is recorded.

While shader instrumentation is active, instrumented shaders write to the instrumentation object. These writes **must** be synchronized using the instrumented shader’s stage with access mask [VK\_ACCESS\_2\_SHADER\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html). If no instrumentation object is bound, writes are discarded.

If a command buffer is submitted multiple times, the shader instrumented metrics for all submissions will be aggregated in the instrumentation object, unless the metrics are [cleared](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-instrumentation-clear) between submissions.

### Valid Usage

- This command **must** not be recorded while shader instrumentation is active within `commandBuffer`
- `commandBuffer` **must** not be a protected command buffer

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to `instrumentation` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdBeginShaderInstrumentationARM is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_ARM\_shader\_instrumentation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_shader_instrumentation.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html)
