[**VkClusterAccelerationStructureTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTypeNV.html) — Enum providing the type of cluster acceleration structure

Values which **can** be set in [VkClusterAccelerationStructureTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTypeNV.html) are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureTypeNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_TYPE_CLUSTERS_BOTTOM_LEVEL_NV = 0,
    VK_CLUSTER_ACCELERATION_STRUCTURE_TYPE_TRIANGLE_CLUSTER_NV = 1,
    VK_CLUSTER_ACCELERATION_STRUCTURE_TYPE_TRIANGLE_CLUSTER_TEMPLATE_NV = 2,
} VkClusterAccelerationStructureTypeNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_TYPE\_CLUSTERS\_BOTTOM\_LEVEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTypeNV.html) specifies a bottom level cluster acceleration structure.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_TYPE\_TRIANGLE\_CLUSTER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTypeNV.html) specifies a cluster acceleration structure.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_TYPE\_TRIANGLE\_CLUSTER\_TEMPLATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTypeNV.html) specifies a template cluster acceleration structure.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureMoveObjectsInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureMoveObjectsInputNV.html)
