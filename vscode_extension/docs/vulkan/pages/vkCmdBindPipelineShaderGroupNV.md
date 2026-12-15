[**vkCmdBindPipelineShaderGroupNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipelineShaderGroupNV.html) — Bind a pipeline object

For pipelines that were created with the support of multiple shader groups (see [Graphics Pipeline Shader Groups](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphics-shadergroups)), the regular `vkCmdBindPipeline` command will bind Shader Group `0`. To explicitly bind a shader group use:

```c
// Provided by VK_NV_device_generated_commands
void vkCmdBindPipelineShaderGroupNV(
    VkCommandBuffer commandBuffer,
    VkPipelineBindPoint pipelineBindPoint,
    VkPipeline pipeline,
    uint32_t groupIndex);
```

## Parameters

- `commandBuffer` is the command buffer that the pipeline will be bound to.
- `pipelineBindPoint` is a [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) value specifying the bind point to which the pipeline will be bound.
- `pipeline` is the pipeline to be bound.
- `groupIndex` is the shader group to be bound.

### Valid Usage

- `groupIndex` **must** be `0` or less than the effective [VkGraphicsPipelineShaderGroupsCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineShaderGroupsCreateInfoNV.html)::`groupCount` including the referenced pipelines
- The `pipelineBindPoint` **must** be [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- The same restrictions as [vkCmdBindPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipeline.html) apply as if the bound pipeline was created only with the Shader Group from the `groupIndex` information
- The [`VkPhysicalDeviceDeviceGeneratedCommandsFeaturesNV`::`deviceGeneratedCommands`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-deviceGeneratedCommandsNV) feature **must** be enabled

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindPipelineShaderGroupNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
