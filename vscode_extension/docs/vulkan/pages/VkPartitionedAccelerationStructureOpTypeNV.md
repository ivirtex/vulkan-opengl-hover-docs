[**VkPartitionedAccelerationStructureOpTypeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) — Enum providing the type of PTLAS operation to perform

Values which **can** be set in [VkPartitionedAccelerationStructureOpTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) are:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef enum VkPartitionedAccelerationStructureOpTypeNV {
    VK_PARTITIONED_ACCELERATION_STRUCTURE_OP_TYPE_WRITE_INSTANCE_NV = 0,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_OP_TYPE_UPDATE_INSTANCE_NV = 1,
    VK_PARTITIONED_ACCELERATION_STRUCTURE_OP_TYPE_WRITE_PARTITION_TRANSLATION_NV = 2,
} VkPartitionedAccelerationStructureOpTypeNV;
```

## Description

- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_WRITE\_INSTANCE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) is used to assign a transformed bottom level acceleration structure to an instance and partition. This is similar to [VkAccelerationStructureInstanceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceKHR.html) that defines the properties and transformations for a single instance in non-partitioned TLAS. Any partition that contains at least one of the affected instances will have their internal acceleration structure rebuilt.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_UPDATE\_INSTANCE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) specifies that an instance will be updated with a new bottom level acceleration structure.
- [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_WRITE\_PARTITION\_TRANSLATION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) specifies that a partition will be assigned a [translation vector](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-partition-translation).

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkBuildPartitionedAccelerationStructureIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html)
