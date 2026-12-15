[**VkPartitionedAccelerationStructureInstancesInputNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html) — Parameters describing a PTLAS structure

The [VkPartitionedAccelerationStructureInstancesInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkPartitionedAccelerationStructureInstancesInputNV {
    VkStructureType sType;
    void* pNext;
    VkBuildAccelerationStructureFlagsKHR flags;
    uint32_t instanceCount;
    uint32_t maxInstancePerPartitionCount;
    uint32_t partitionCount;
    uint32_t maxInstanceInGlobalPartitionCount;
} VkPartitionedAccelerationStructureInstancesInputNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkBuildAccelerationStructureFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagsKHR.html) specifying flags for the PTLAS build operation.
- `instanceCount` is the number of instances in this PTLAS.
- `maxInstancePerPartitionCount` is the maximum number of instances per partition in the PTLAS.
- `partitionCount` is the number of partitions in the PTLAS.
- `maxInstanceInGlobalPartitionCount` is the maximum number of instances in the [global partition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-global-partition).

## Description

If the `pNext` chain includes a [VkPartitionedAccelerationStructureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureFlagsNV.html) structure, then that structure specifies additional flags for the PTLAS.

### Valid Usage

- The sum of `partitionCount` and `maxInstanceInGlobalPartitionCount` **must** be less than or equal to [VkPhysicalDevicePartitionedAccelerationStructurePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePartitionedAccelerationStructurePropertiesNV.html)::`maxPartitionCount`

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkBuildAccelerationStructureFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagsKHR.html), [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPartitionedAccelerationStructuresBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html)
