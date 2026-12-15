[**vkCmdBindPipeline**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipeline.html) — Bind a pipeline object to a command buffer

Once a pipeline has been created, it **can** be bound to the command buffer using the command:

```c
// Provided by VK_VERSION_1_0
void vkCmdBindPipeline(
    VkCommandBuffer commandBuffer,
    VkPipelineBindPoint pipelineBindPoint,
    VkPipeline pipeline);
```

## Parameters

- `commandBuffer` is the command buffer that the pipeline will be bound to.
- `pipelineBindPoint` is a [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) value specifying to which bind point the pipeline is bound. Binding one does not disturb the others.
- `pipeline` is the pipeline to be bound.

## Description

Once bound, a pipeline binding affects subsequent commands that interact with the given pipeline type in the command buffer until a different pipeline of the same type is bound to the bind point, or until the pipeline bind point is disturbed by binding a [shader object](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects) as described in [Interaction with Pipelines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects-pipeline-interaction). Commands that do not interact with the [given pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-binding) type **must** not be affected by the pipeline state.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipeline.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindPipeline is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
