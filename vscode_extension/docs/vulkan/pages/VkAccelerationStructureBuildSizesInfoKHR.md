[**VkAccelerationStructureBuildSizesInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html) — Structure specifying build sizes for an acceleration structure

The `VkAccelerationStructureBuildSizesInfoKHR` structure describes the required build sizes for an acceleration structure and scratch buffers and is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureBuildSizesInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize accelerationStructureSize;
    VkDeviceSize updateScratchSize;
    VkDeviceSize buildScratchSize;
} VkAccelerationStructureBuildSizesInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `accelerationStructureSize` is the size in bytes required in a [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html) for a build or update operation.
- `updateScratchSize` is the size in bytes required in a scratch buffer for an update operation.
- `buildScratchSize` is the size in bytes required in a scratch buffer for a build operation.

## Description

Acceleration structure objects that represent micromaps **cannot** be the target for update commands. Implementations **must** set `updateScratchSize` equal to `0` if the `pBuildInfo->type` is [VK\_ACCELERATION\_STRUCTURE\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetAccelerationStructureBuildSizesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureBuildSizesKHR.html), [vkGetClusterAccelerationStructureBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetClusterAccelerationStructureBuildSizesNV.html), [vkGetPartitionedAccelerationStructuresBuildSizesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPartitionedAccelerationStructuresBuildSizesNV.html)
