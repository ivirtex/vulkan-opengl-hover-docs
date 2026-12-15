[**vkCmdBuildClusterAccelerationStructureIndirectNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildClusterAccelerationStructureIndirectNV.html) — Build or move cluster acceleration structures

To build or move a cluster acceleration structure or a cluster acceleration structure template call:

```c
// Provided by VK_NV_cluster_acceleration_structure
void vkCmdBuildClusterAccelerationStructureIndirectNV(
    VkCommandBuffer commandBuffer,
    const VkClusterAccelerationStructureCommandsInfoNV* pCommandInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pCommandInfos` is a pointer to a [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html) structure containing parameters required for building or moving the cluster acceleration structure.

## Description

Similar to [vkCmdBuildAccelerationStructuresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html), this command **may** initiate multiple acceleration structure builds and there is no ordering or synchronization implied between any of the individual acceleration structure builds. Accesses to the acceleration structure scratch memory as identified by the [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`scratchData` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of ([VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) | [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)).

Accesses to each [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstImplicitData`, [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstAddressesArray` and [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`dstSizesArray` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

Accesses to memory with input data as identified by any used values of [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`srcInfosArray` and [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html)::`srcInfosCount` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_INDIRECT\_COMMAND\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildClusterAccelerationStructureIndirectNV.html#_description)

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

vkCmdBuildClusterAccelerationStructureIndirectNV is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
