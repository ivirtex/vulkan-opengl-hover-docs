[**vkCmdSetComputeOccupancyPriorityNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) — Set the compute occupancy priority for subsequent compute dispatches

To set the compute occupancy priority for subsequent compute dispatches, call:

```c
// Provided by VK_NV_compute_occupancy_priority
void vkCmdSetComputeOccupancyPriorityNV(
    VkCommandBuffer commandBuffer,
    const VkComputeOccupancyPriorityParametersNV* pParameters);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pParameters` is a pointer to a [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html) structure specifying the occupancy priority parameters.

## Description

The occupancy priority affects how compute workloads utilize GPU compute resources relative to other simultaneously executing workloads. The priority is stateful on a command buffer. All compute dispatch commands issued subsequent to a [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) call will be executed with the specified priority parameters until another [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html) call is made.

All command buffers (primary and secondary) start with a priority level equal to the [VK\_COMPUTE\_OCCUPANCY\_PRIORITY\_NORMAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_COMPUTE_OCCUPANCY_PRIORITY_NORMAL_NV.html) value. The priority state is not inherited by secondary command buffers - each command buffer maintains its own independent priority state.

### Host Synchronization

- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetComputeOccupancyPriorityNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_compute\_occupancy\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_compute_occupancy_priority.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkComputeOccupancyPriorityParametersNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html)
