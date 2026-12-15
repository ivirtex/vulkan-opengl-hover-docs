[**VkPartitionedAccelerationStructureUpdateInstanceDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureUpdateInstanceDataNV.html) — Structure describing instance data to update in PTLAS

The [VkPartitionedAccelerationStructureUpdateInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureUpdateInstanceDataNV.html) structure is defined as:

```c
// Provided by VK_NV_partitioned_acceleration_structure
typedef struct VkPartitionedAccelerationStructureUpdateInstanceDataNV {
    uint32_t instanceIndex;
    uint32_t instanceContributionToHitGroupIndex;
    VkDeviceAddress accelerationStructure;
} VkPartitionedAccelerationStructureUpdateInstanceDataNV;
```

## Members

- `instanceIndex` is the index of the instance being updated.
- `instanceContributionToHitGroupIndex` is a 24-bit per instance value added in the indexing into the shader binding table to fetch the hit group to use.
- `accelerationStructure` is the device address of the bottom level acceleration structure or a clustered bottom level acceleration structure whose instance is being updated. The instance is disabled if the device address is `0`.

## Description

If the instance was originally disabled by specifying a `0` in [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html)::`accelerationStructure`, it can not be updated to a new acceleration structure as the instance **may** have been permanently disabled by the implementation.

To avoid a refit, the new acceleration structure **must** be within the bounding box specified by [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html)::`explicitAABB` when the instance was first created.

### Valid Usage

- The most significant 8 bits of `instanceContributionToHitGroupIndex` **must** be `0`
- The instance **must** have either been created with flag [VK\_PARTITIONED\_ACCELERATION\_STRUCTURE\_INSTANCE\_FLAG\_ENABLE\_EXPLICIT\_BOUNDING\_BOX\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureInstanceFlagBitsNV.html) or did not have an acceleration structure assigned with [VkPartitionedAccelerationStructureWriteInstanceDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPartitionedAccelerationStructureWriteInstanceDataNV.html)
- `instanceIndex` **must** be less than [VkBuildPartitionedAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureInfoNV.html)::`input.instanceCount`

## See Also

[VK\_NV\_partitioned\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_partitioned_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
