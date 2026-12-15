[**VkBuildPartitionedAccelerationStructureIndirectCommandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html) — Structure describing PTLAS operation to perform

The [VkBuildPartitionedAccelerationStructureIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkBuildPartitionedAccelerationStructureIndirectCommandNV {
    VkPartitionedAccelerationStructureOpTypeNV opType;
    uint32_t argCount;
    VkStridedDeviceAddressNV argData;
} VkBuildPartitionedAccelerationStructureIndirectCommandNV;
```

## Members

- `opType` is a [VkPartitionedAccelerationStructureOpTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) describing the type of operation.
- `argCount` is the number of structures in `argData` array.
- `argData` is an array of [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html) structures containing the write or update data for instances and partitions in the PTLAS. The structure is dependent on `opType` as shown in the table below.

| | |
|---|---|
| `opType` | Format of `argData` |
| [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_WRITE\_INSTANCE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) | [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html) |
| [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_UPDATE\_INSTANCE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) | [VkPartitionedAccelerationStructureUpdateInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureUpdateInstanceDataNV.html) |
| [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_OP\_TYPE\_WRITE\_PARTITION\_TRANSLATION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html) | [VkPartitionedAccelerationStructureWritePartitionTranslationDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWritePartitionTranslationDataNV.html) |

### Valid Usage

- An instance index **must** not be referenced by more than one structure in `argData`

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkPartitionedAccelerationStructureOpTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureOpTypeNV.html), [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html)
