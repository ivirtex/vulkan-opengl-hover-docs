[**VkClusterAccelerationStructureClustersBottomLevelInputNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureClustersBottomLevelInputNV.html) — Parameters describing bottom level acceleration structure

The [VkClusterAccelerationStructureClustersBottomLevelInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureClustersBottomLevelInputNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureClustersBottomLevelInputNV {
    VkStructureType sType;
    void* pNext;
    uint32_t maxTotalClusterCount;
    uint32_t maxClusterCountPerAccelerationStructure;
} VkClusterAccelerationStructureClustersBottomLevelInputNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxTotalClusterCount` is the total number of cluster acceleration structures that will be built or moved across all input arguments.
- `maxClusterCountPerAccelerationStructure` is the maximum number of cluster acceleration structures that will be built or moved per input argument.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureOpInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpInputNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
