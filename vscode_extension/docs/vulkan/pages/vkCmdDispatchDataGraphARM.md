[**vkCmdDispatchDataGraphARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html) — Dispatch a data graph pipeline within a session

To record a data graph pipeline dispatch, call:

```c
// Provided by VK_ARM_data_graph
void vkCmdDispatchDataGraphARM(
    VkCommandBuffer commandBuffer,
    VkDataGraphPipelineSessionARM session,
    const VkDataGraphPipelineDispatchInfoARM* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `session` is the [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html) that the data graph pipeline being dispatched will use.
- `pInfo` is `NULL` or a pointer to a [VkDataGraphPipelineDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchInfoARM.html) structure.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchDataGraphARM.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM
- **Command Type** Action

### Conditional Rendering

vkCmdDispatchDataGraphARM is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDataGraphPipelineDispatchInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineDispatchInfoARM.html), [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html)
