[**vkGetClusterAccelerationStructureBuildSizesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetClusterAccelerationStructureBuildSizesNV.html) — Retrieve the buffer allocation requirements for cluster geometry command

These cluster acceleration structures **can** be built or moved by a single versatile multi-indirect function [vkCmdBuildClusterAccelerationStructureIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildClusterAccelerationStructureIndirectNV.html). To determine the memory requirements for executing this function, call:

```c
// Provided by VK_NV_cluster_acceleration_structure
void vkGetClusterAccelerationStructureBuildSizesNV(
    VkDevice device,
    const VkClusterAccelerationStructureInputInfoNV* pInfo,
    VkAccelerationStructureBuildSizesInfoKHR* pSizeInfo);
```

## Parameters

- `device` is the logical device that owns the acceleration structure.
- `pInfo` is a pointer to a [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html) structure containing parameters required for the memory requirements query.
- `pSizeInfo` is a pointer to a [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html) structure which returns the size required for an acceleration structure and scratch buffer, given the build parameters. The size requirements for a scratch buffer **may** be zero.

## Description

If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_IMPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), acceleration structure and scratch memory sizes are returned for all [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`maxAccelerationStructureCount` acceleration structures. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_EXPLICIT\_DESTINATIONS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), scratch memory size for all [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`maxAccelerationStructureCount` acceleration structures and the acceleration structure memory size for a single acceleration structure is returned. If [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)::`opMode` is [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), only scratch memory size is returned for the requested acceleration structures.

### Valid Usage

- The [`VkPhysicalDeviceClusterAccelerationStructureFeaturesNV`::`clusterAccelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-clusterAccelerationStructure) feature **must** be enabled

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkAccelerationStructureBuildSizesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildSizesInfoKHR.html), [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
