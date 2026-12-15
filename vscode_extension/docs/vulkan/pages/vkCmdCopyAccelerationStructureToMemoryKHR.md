[**vkCmdCopyAccelerationStructureToMemoryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html) — Copy an acceleration structure to device memory

To copy an acceleration structure to device memory call:

```c
// Provided by VK_KHR_acceleration_structure
void vkCmdCopyAccelerationStructureToMemoryKHR(
    VkCommandBuffer commandBuffer,
    const VkCopyAccelerationStructureToMemoryInfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pInfo` is a pointer to a [VkCopyAccelerationStructureToMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureToMemoryInfoKHR.html) structure defining the copy operation.

## Description

Accesses to `pInfo->src` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) or the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages), and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). Accesses to the buffer indicated by `pInfo->dst.deviceAddress` **must** be synchronized with the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_COPY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) or the [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages), and an access type of [VK\_ACCESS\_TRANSFER\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

This command produces the same results as [vkCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyAccelerationStructureToMemoryKHR.html), but writes its result to a device address, and is executed on the device rather than the host. The output **may** not necessarily be bit-for-bit identical, but it can be equally used by either [vkCmdCopyMemoryToAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToAccelerationStructureKHR.html) or [vkCopyMemoryToAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToAccelerationStructureKHR.html).

The defined header structure for the serialized data consists of:

- [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) bytes of data matching `VkPhysicalDeviceIDProperties`::`driverUUID`
- [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) bytes of data identifying the compatibility for comparison using [vkGetDeviceAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceAccelerationStructureCompatibilityKHR.html)

For a top-level or bottom-level acceleration structure, this is followed by:

- A 64-bit integer of the total size matching the value queried using [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SERIALIZATION\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- A 64-bit integer of the deserialized size to be passed in to `VkAccelerationStructureCreateInfoKHR`::`size`

For a top-level acceleration structure, the remainder of the serialized header consists of:

- A 64-bit integer of the count of the number of acceleration structure handles following. This value matches the value queried using [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SERIALIZATION\_BOTTOM\_LEVEL\_POINTERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html). For top-level acceleration structures this number is implementation-dependent; the number of and ordering of the handles may not match the instance descriptions which were used to build the acceleration structure.

The corresponding handles matching the values returned by [vkGetAccelerationStructureDeviceAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureDeviceAddressKHR.html) or [vkGetAccelerationStructureHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureHandleNV.html) are tightly packed in the buffer following the count. The application is expected to store a mapping between those handles and the original application-generated bottom-level acceleration structures to provide when deserializing.

For a bottom-level acceleration structure, the remainder of the serialized header consists of:

- A 64-bit integer consisting of two packed 32 bit values. The high 32 bits are 0xFFFFFFFF to indicate a block-based format, and the low 32 bits contain the number of serialized blocks that follow
- For each block:

  - A 32-bit unsigned integer indicating the block type corresponding to values in the [VkAccelerationStructureSerializedBlockTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureSerializedBlockTypeKHR.html) enumeration
  - A 32-bit reserved value for alignment
  - A 64-bit unsigned integer indicating the number of block buffer device addresses that follow the block header
  - An array of 64-bit buffer device addresses, with the count matching the previous value

If the block type is [VK\_ACCELERATION\_STRUCTURE\_SERIALIZED\_BLOCK\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureSerializedBlockTypeKHR.html), the corresponding buffer device addresses are tightly packed in the buffer and match the values returned by [vkGetBufferDeviceAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddressKHR.html) for the underlying buffer objects for the opacity micromaps. An implementation **may** either return `NULL` for a geometry with no opacity micromap or only return valid device address entries in the array. Similar to the above, the application **must** provide a mapping between the valid buffer device addresses and the original application-generated opacity micromaps when deserializing. If the implementation returned `NULL` addresses for geometry without micromaps, the application **must** provide `NULL` device addresses mapped to those when deserializing.

The addresses of micromaps provided to deserializing **must** be compatible with the micromaps that were used for building the acceleration structure that was serialized. They **must** be created before deserializing with identical `type` and `createFlags` except for the [VK\_ACCELERATION\_STRUCTURE\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateFlagBitsKHR.html) flag set.

Before using the deserialized acceleration structure, the micromaps **must** be deserialized using the exact serialized output of the micromap that was originally referenced by the serialized acceleration structure, or, if the acceleration structure was originally built with the [VK\_BUILD\_ACCELERATION\_STRUCTURE\_ALLOW\_OPACITY\_MICROMAP\_UPDATE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) flag, the application **may** replace the micromap with a newly constructed micromap, using the normal update rules.

The serialized data is written to the buffer (or read from the buffer) according to the host endianness.

### Valid Usage

- The [`VkPhysicalDeviceAccelerationStructureFeaturesKHR`::`accelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-accelerationStructure) feature **must** be enabled
- `pInfo->dst.deviceAddress` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- `pInfo->dst.deviceAddress` **must** be aligned to `256` bytes
- If `pInfo->src` was built with a `type` of [VK\_ACCELERATION\_STRUCTURE\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), `pInfo->dst.deviceAddress` **must** be aligned to `128` bytes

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

vkCmdCopyAccelerationStructureToMemoryKHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCopyAccelerationStructureToMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureToMemoryInfoKHR.html)
