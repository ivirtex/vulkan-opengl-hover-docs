[**vkGetPartitionedAccelerationStructuresBuildSizesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html) — Retrieve the buffer allocation requirements for partitioned acceleration structure command

To determine the memory requirements for a PTLAS, call:

```c
// Provided by VK_NV_partitioned_acceleration_structure
void vkGetPartitionedAccelerationStructuresBuildSizesNV(
    VkDevice device,
    const VkPartitionedAccelerationStructureInstancesInputNV* pInfo,
    VkAccelerationStructureBuildSizesInfoKHR* pSizeInfo);
```

## Parameters

- `device` is the logical device that owns the acceleration structure.
- `pInfo` is a pointer to a [VkPartitionedAccelerationStructureInstancesInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html) structure containing parameters required for the memory requirements query.
- `pSizeInfo` is a pointer to a [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html) structure which returns the size required for an acceleration structure and the sizes required for the scratch buffers, given the build parameters. The size requirements for a scratch buffer **may** be zero.

### Valid Usage

- The [`VkPhysicalDevicePartitionedAccelerationStructureFeaturesNV`::`partitionedAccelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-partitionedAccelerationStructure) feature **must** be enabled

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPartitionedAccelerationStructureInstancesInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html)
