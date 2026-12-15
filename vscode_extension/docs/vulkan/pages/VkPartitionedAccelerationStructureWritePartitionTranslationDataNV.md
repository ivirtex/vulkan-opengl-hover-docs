[**VkPartitionedAccelerationStructureWritePartitionTranslationDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWritePartitionTranslationDataNV.html) — Structure describing partition translation data to write in PTLAS

The [VkPartitionedAccelerationStructureWritePartitionTranslationDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWritePartitionTranslationDataNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkPartitionedAccelerationStructureWritePartitionTranslationDataNV {
    uint32_t partitionIndex;
    float partitionTranslation[3];
} VkPartitionedAccelerationStructureWritePartitionTranslationDataNV;
```

## Members

- `partitionIndex` is the index of partition to write. [Global partition](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-global-partition) is referred to by [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_PARTITION\_INDEX\_GLOBAL\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VK_PARTITIONED_ACCELERATION_STRUCTURE_PARTITION_INDEX_GLOBAL_NV.html).
- `partitionTranslation` sets the [translation vector](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#ptlas-partition-translation) for this partition. When tracing this partition, the contained instances will behave as if the partition translation was added to the translation component of the instance transform. This translation vector is also added to the instances in the partition that had their bounding box specified.

### Valid Usage

- `partitionIndex` **must** be less than [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html)::`input.partitionCount`
- The partitioned acceleration structure **must** have the [VkPartitionedAccelerationStructureFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureFlagsNV.html)::`enablePartitionTranslation` flag set

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html)
