[**VkClusterAccelerationStructureOpTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) — Enum providing the type of operation

Values which **can** be set in [VkClusterAccelerationStructureOpTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) are:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef enum VkClusterAccelerationStructureOpTypeNV {
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_MOVE_OBJECTS_NV = 0,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_BUILD_CLUSTERS_BOTTOM_LEVEL_NV = 1,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_BUILD_TRIANGLE_CLUSTER_NV = 2,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_BUILD_TRIANGLE_CLUSTER_TEMPLATE_NV = 3,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_INSTANTIATE_TRIANGLE_CLUSTER_NV = 4,
    VK_CLUSTER_ACCELERATION_STRUCTURE_OP_TYPE_GET_CLUSTER_TEMPLATE_INDICES_NV = 5,
} VkClusterAccelerationStructureOpTypeNV;
```

## Description

- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_MOVE\_OBJECTS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that a cluster acceleration structure, cluster acceleration structure template or a bottom level acceleration structure built from cluster acceleration structures will be moved. If a cluster acceleration structure is moved, the bottom level cluster acceleration structures containing it will have to be re-built. If used with [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_MODE\_COMPUTE\_SIZES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpModeNV.html), it returns the size of existing cluster acceleration structures.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_CLUSTERS\_BOTTOM\_LEVEL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that bottom level cluster acceleration structures will be built.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_TRIANGLE\_CLUSTER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that cluster acceleration structures will be built.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_BUILD\_TRIANGLE\_CLUSTER\_TEMPLATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that a template for cluster acceleration structure will be built.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_INSTANTIATE\_TRIANGLE\_CLUSTER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that a template for a cluster acceleration structure will be instantiated, resulting in a built cluster acceleration structure.
- [VK\_CLUSTER\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_GET\_CLUSTER\_TEMPLATE\_INDICES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpTypeNV.html) specifies that the vertex indices of the cluster template acceleration structure will be fetched.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureInputInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInputInfoNV.html)
