[**VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV.html) — Parameters describing build operation for a bottom level cluster acceleration structure

The [VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV {
    uint32_t clusterReferencesCount;
    uint32_t clusterReferencesStride;
    VkDeviceAddress clusterReferences;
} VkClusterAccelerationStructureBuildClustersBottomLevelInfoNV;
```

## Members

- `clusterReferencesCount` is the number of clusters this bottom level acceleration structure will be built from.
- `clusterReferencesStride` is the stride in `clusterReferences`.
- `clusterReferences` is the device memory containing the address of the clusters.

### Valid Usage

- All cluster references in `clusterReferences` **must** be unique
- `clusterReferences` **must** have at least `clusterReferencesCount` values
- `clusterReferencesStride` **must** be greater than or equal to 8

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
