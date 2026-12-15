[**VkBuildPartitionedAccelerationStructureInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html) — Structure describing build parameters for a PTLAS

The [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkBuildPartitionedAccelerationStructureInfoNV {
    VkStructureType sType;
    void* pNext;
    VkPartitionedAccelerationStructureInstancesInputNV input;
    VkDeviceAddress srcAccelerationStructureData;
    VkDeviceAddress dstAccelerationStructureData;
    VkDeviceAddress scratchData;
    VkDeviceAddress srcInfos;
    VkDeviceAddress srcInfosCount;
} VkBuildPartitionedAccelerationStructureInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `input` is a [VkPartitionedAccelerationStructureInstancesInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html) structure describing the instance and partition count information in the PTLAS.
- `srcAccelerationStructureData` is `NULL` or an address of a previously built PTLAS. If non-`NULL`, the PTLAS stored at this address is used as a basis to create new PTLAS.
- `dstAccelerationStructureData` is the address to store the built PTLAS.
- `scratchData` is the device address of scratch memory that will be used during PTLAS build.
- `srcInfos` is the device address of an array of [VkBuildPartitionedAccelerationStructureIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html) structures describing the type of operation to perform.
- `srcInfosCount` is a device address containing the size of `srcInfos` array.

## Description

Members `srcAccelerationStructureData` and `dstAccelerationStructureData` **may** be the same or different. If they are the same, the update happens in-place. Otherwise, the destination acceleration structure is updated and the source is not modified.

### Valid Usage

- If the `buildScratchSize` member of the [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html) structure returned from a call to [vkGetPartitionedAccelerationStructuresBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html) is not `0`, then `scratchData` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- Memory at `scratchData` **must** be greater than or equal to the [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html)::`buildScratchSize` value returned from [vkGetPartitionedAccelerationStructuresBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html) with the same build parameters
- If `srcAccelerationStructureData` is not `NULL`, it **must** have previously been built as a PTLAS
- Memory at `dstAccelerationStructureData` **must** be greater than or equal to the [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html)::`accelerationStructureSize` value returned from [vkGetPartitionedAccelerationStructuresBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html) with the same build parameters
- `srcInfosCount` **must** be 4-byte aligned
- Each element of `srcInfos` array **must** have a unique [VkBuildPartitionedAccelerationStructureIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html)::`opType`

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkPartitionedAccelerationStructureInstancesInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstancesInputNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBuildPartitionedAccelerationStructuresNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildPartitionedAccelerationStructuresNV.html)
