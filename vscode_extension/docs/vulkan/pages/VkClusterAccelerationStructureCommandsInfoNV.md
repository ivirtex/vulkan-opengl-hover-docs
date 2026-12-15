[**VkClusterAccelerationStructureCommandsInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html) — Structure describing parameters for building or moving an acceleration structure

The [VkClusterAccelerationStructureCommandsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureCommandsInfoNV {
    VkStructureType sType;
    void* pNext;
    VkClusterAccelerationStructureInputInfoNV input;
    VkDeviceAddress dstImplicitData;
    VkDeviceAddress scratchData;
    VkStridedDeviceAddressRegionKHR dstAddressesArray;
    VkStridedDeviceAddressRegionKHR dstSizesArray;
    VkStridedDeviceAddressRegionKHR srcInfosArray;
    VkDeviceAddress srcInfosCount;
    VkClusterAccelerationStructureAddressResolutionFlagsNV addressResolutionFlags;
} VkClusterAccelerationStructureCommandsInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `input` is a [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html) structure describing the build or move parameters for the cluster acceleration structure.
- `dstImplicitData` is the device address for memory where the implicit build of cluster acceleration structure will be saved. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_EXPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) or [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), this value is ignored.
- `scratchData` is the device address of scratch memory that will be used during cluster acceleration structure move or build.
- `dstAddressesArray` is a [VkStridedDeviceAddressRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html) that specifies addresses and stride for moved or built cluster acceleration structures, depending on the value of [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode`. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_IMPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) and [VkStridedDeviceAddressRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html)::`deviceAddress` is not `0`, then the implementation writes the cluster addresses to the specified region. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_EXPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), the implementation reads the cluster addresses from the specified region. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), this member is ignored.
- `dstSizesArray` is a [VkStridedDeviceAddressRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html) containing sizes of moved or built cluster acceleration structures. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_IMPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html) or [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), then the sizes are saved. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_EXPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), then the sizes are read from.
- `srcInfosArray` is a [VkStridedDeviceAddressRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html) where input data for the build or move operation is read from. If the stride is `0`, the structures are assumed to be packed tightly. Its format is dependent on [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opType` as per the table below.

| | |
|---|---|
| `input.opType` | Format of `srcInfosArray` |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_MOVE\_OBJECTS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureMoveObjectsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureMoveObjectsInfoNV.html) |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_CLUSTERS\_BOTTOM\_LEVEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV.html) |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_TRIANGLE\_CLUSTER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html) |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_TRIANGLE\_CLUSTER\_TEMPLATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV.html) |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_INSTANTIATE\_TRIANGLE\_CLUSTER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureInstantiateClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInstantiateClusterInfoNV.html) |
| [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_GET\_CLUSTER\_TEMPLATE\_INDICES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) | [VkClusterAccelerationStructureGetTemplateIndicesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGetTemplateIndicesInfoNV.html) |

- `srcInfosCount` is the device address of memory containing the count of number of build or move operations to perform. The actual value is the minimum of this value and the value specified in `input.maxAccelerationStructureCount`. If this value is `0`, the count is determined by `input.maxAccelerationStructureCount` alone.
- `addressResolutionFlags` is a bitmask of [VkClusterAccelerationStructureAddressResolutionFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagBitsNV.html) values specifying how an implementation will interpret the device addresses in this structure.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureCommandsInfoNV.html#_description)

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureAddressResolutionFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureAddressResolutionFlagsNV.html), [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkStridedDeviceAddressRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRegionKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBuildClusterAccelerationStructureIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildClusterAccelerationStructureIndirectNV.html)
