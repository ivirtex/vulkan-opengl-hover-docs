[**vkCmdCopyAccelerationStructureNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureNV.html) — Copy an acceleration structure

To copy an acceleration structure for the `VK_NV_ray_tracing` extension call:

```c
// Provided by VK_NV_ray_tracing
void vkCmdCopyAccelerationStructureNV(
    VkCommandBuffer commandBuffer,
    VkAccelerationStructureNV dst,
    VkAccelerationStructureNV src,
    VkCopyAccelerationStructureModeKHR mode);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `dst` is the target acceleration structure for the copy.
- `src` is the source acceleration structure for the copy.
- `mode` is a [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html) value specifying additional operations to perform during the copy.

## Description

Accesses to `src` and `dst` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) or the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages), and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) or [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) as appropriate.

### Valid Usage

- `mode` **must** be [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html) or [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html)
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), `src` **must** have been constructed with [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_COMPACTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) in the build
- The range of `src` accessed by this command **must** be fully backed by physical memory
- The range of `dst` accessed by this command **must** be fully backed by physical memory
- The range of memory backing `dst` that is accessed by this command **must** not overlap the memory backing `src` that is accessed by this command
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_CLONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), the memory pointed to by `dst` **must** be at least as large as the size of `src`, as reported by [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) or [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) with a query type of [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- If `mode` is [VK\_COPY\_ACCELERATION\_STRUCTURE\_MODE\_COMPACT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeNV.html), the memory pointed to by `dst` **must** be at least as large as the compacted size of `src`, as reported by [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html) or [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) with a query type of [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_COMPACTED\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdCopyAccelerationStructureNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html)
