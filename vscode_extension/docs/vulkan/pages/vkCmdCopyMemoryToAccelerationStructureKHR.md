[**vkCmdCopyMemoryToAccelerationStructureKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToAccelerationStructureKHR.html) — Copy device memory to an acceleration structure

To copy device memory to an acceleration structure call:

```c
// Provided by VK_KHR_acceleration_structure
void vkCmdCopyMemoryToAccelerationStructureKHR(
    VkCommandBuffer commandBuffer,
    const VkCopyMemoryToAccelerationStructureInfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pInfo` is a pointer to a [VkCopyMemoryToAccelerationStructureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToAccelerationStructureInfoKHR.html) structure defining the copy operation.

## Description

Accesses to `pInfo->dst` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) or the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages), and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). Accesses to the buffer indicated by `pInfo->src.deviceAddress` **must** be synchronized with the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) or the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages), and an access type of [VK\_ACCESS\_TRANSFER\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

This command can accept acceleration structures produced by either [vkCmdCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html) or [vkCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyAccelerationStructureToMemoryKHR.html).

The structure provided as input to deserialize is as described in [vkCmdCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html), with any acceleration structure handles filled in with the newly-queried handles to bottom level acceleration structures created before deserialization. These do not need to be built at deserialize time, but **must** be created.

The application **must** also provide any required micromap addresses in the header as described in [`vkCmdCopyAccelerationStructureToMemoryKHR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#serialized-as-header).

### Valid Usage

- The [`VkPhysicalDeviceAccelerationStructureFeaturesKHR`::`accelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-accelerationStructure) feature **must** be enabled
- `pInfo->src.deviceAddress` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- `pInfo->src.deviceAddress` **must** be aligned to `256` bytes
- If the serialized acceleration structure in `pInfo->src` was originally built with a `type` of [VK\_ACCELERATION\_STRUCTURE\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), `pInfo->src.deviceAddress` **must** be aligned to `128` bytes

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

vkCmdCopyMemoryToAccelerationStructureKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyMemoryToAccelerationStructureInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToAccelerationStructureInfoKHR.html)
