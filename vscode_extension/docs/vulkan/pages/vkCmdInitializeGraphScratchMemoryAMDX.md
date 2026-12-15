[**vkCmdInitializeGraphScratchMemoryAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdInitializeGraphScratchMemoryAMDX.html) — Initialize scratch memory for an execution graph

To initialize scratch memory for a particular execution graph, call:

```c
// Provided by VK_AMDX_shader_enqueue
void vkCmdInitializeGraphScratchMemoryAMDX(
    VkCommandBuffer commandBuffer,
    VkPipeline executionGraph,
    VkDeviceAddress scratch,
    VkDeviceSize scratchSize);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `executionGraph` is the execution graph pipeline to initialize the scratch memory for.
- `scratch` is the address of scratch memory to be initialized.
- `scratchSize` is a range in bytes of scratch memory to be initialized.

## Description

This command **must** be called before using `scratch` to dispatch the bound execution graph pipeline.

Execution of this command **may** modify any memory locations in the range \[`scratch`,`scratch` + `scratchSize`). Accesses to this memory range are performed in the [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage with the [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) and [VK\_ACCESS\_2\_SHADER\_STORAGE\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) access flags.

If any portion of `scratch` is modified by any command other than [vkCmdDispatchGraphAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphAMDX.html), [vkCmdDispatchGraphIndirectAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectAMDX.html), [vkCmdDispatchGraphIndirectCountAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectCountAMDX.html), or [vkCmdInitializeGraphScratchMemoryAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdInitializeGraphScratchMemoryAMDX.html) with the same execution graph, it **must** be reinitialized for the execution graph again before dispatching against it.

### Valid Usage

- `scratch` **must** be the device address of an allocated memory range at least as large as `scratchSize`
- `scratchSize` **must** be greater than or equal to [VkExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineScratchSizeAMDX.html)::`minSize` returned by [vkGetExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExecutionGraphPipelineScratchSizeAMDX.html) for the bound execution graph pipeline
- `scratch` **must** be a multiple of 64

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdInitializeGraphScratchMemoryAMDX is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_AMDX\_shader\_enqueue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html)
