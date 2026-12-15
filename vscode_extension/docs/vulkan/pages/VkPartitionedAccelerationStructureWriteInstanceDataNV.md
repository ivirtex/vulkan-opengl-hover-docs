[**VkPartitionedAccelerationStructureWriteInstanceDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html) — Structure describing instance data to write in PTLAS

The [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkPartitionedAccelerationStructureWriteInstanceDataNV {
    VkTransformMatrixKHR transform;
    float explicitAABB[6];
    uint32_t instanceID;
    uint32_t instanceMask;
    uint32_t instanceContributionToHitGroupIndex;
    VkPartitionedAccelerationStructureInstanceFlagsNV instanceFlags;
    uint32_t instanceIndex;
    uint32_t partitionIndex;
    VkDeviceAddress accelerationStructure;
} VkPartitionedAccelerationStructureWriteInstanceDataNV;
```

## Members

- `transform` is a [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html) structure describing the transformation to be applied to the instance in PTLAS.
- `explicitAABB` specifies an axis aligned bounding box representing the maximum extent of any vertex within the used acceleration structure after applying the instance-to-world transformation. The [partition translation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-partition-translation) is not applied to the bounding box.
- `instanceID` is a user specified constant assigned to an instance in the PTLAS.
- `instanceMask` is an 8-bit mask assigned to the instance that **may** be used to include or reject group of instances.
- `instanceContributionToHitGroupIndex` is a 24-bit per application specified instance value added in the indexing into the shader binding table to fetch the hit group to use.
- `instanceFlags` is a bitmask of [VkPartitionedAccelerationStructureInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagsNV.html) specifying flags for an instance in the PTLAS.
- `instanceIndex` is the index of the instance within the PTLAS.
- `partitionIndex` is the index of the partition to which this instance belongs. [Global partitions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-global-partition) are referred to by [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_PARTITION\_INDEX\_GLOBAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_PARTITIONED_ACCELERATION_STRUCTURE_PARTITION_INDEX_GLOBAL_NV.html).
- `accelerationStructure` is the device address of the bottom level acceleration structure or a clustered bottom level acceleration structure that is being instanced. This instance is disabled if the device address is `0`.

### Valid Usage

- The most significant 24 bits of `instanceMask` **must** be `0`
- The most significant 8 bits of `instanceContributionToHitGroupIndex` **must** be `0`
- `instanceIndex` **must** be less than [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html)::`input.instanceCount`
- `partitionIndex` **must** be less than [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html)::`input.partitionCount`
- `explicitAABB` **must** be a valid bounding box if instance was created with flag [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_ENABLE\_EXPLICIT\_BOUNDING\_BOX\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) set

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkPartitionedAccelerationStructureInstanceFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagsNV.html), [VkTransformMatrixKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTransformMatrixKHR.html)
