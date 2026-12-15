[**VkPartitionedAccelerationStructureFlagsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureFlagsNV.html) — Structure describing additional flags for PTLAS

The [VkPartitionedAccelerationStructureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureFlagsNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkPartitionedAccelerationStructureFlagsNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 enablePartitionTranslation;
} VkPartitionedAccelerationStructureFlagsNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `enablePartitionTranslation` specifies if a [partition translation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-partition-translation) **may** be applied with [VkPartitionedAccelerationStructureWritePartitionTranslationDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWritePartitionTranslationDataNV.html).

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
