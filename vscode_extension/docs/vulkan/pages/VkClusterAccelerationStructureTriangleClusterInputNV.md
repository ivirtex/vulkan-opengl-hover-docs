[**VkClusterAccelerationStructureTriangleClusterInputNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTriangleClusterInputNV.html) — Parameters describing a cluster acceleration structure

The [VkClusterAccelerationStructureTriangleClusterInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTriangleClusterInputNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureTriangleClusterInputNV {
    VkStructureType sType;
    void* pNext;
    VkFormat vertexFormat;
    uint32_t maxGeometryIndexValue;
    uint32_t maxClusterUniqueGeometryCount;
    uint32_t maxClusterTriangleCount;
    uint32_t maxClusterVertexCount;
    uint32_t maxTotalTriangleCount;
    uint32_t maxTotalVertexCount;
    uint32_t minPositionTruncateBitCount;
} VkClusterAccelerationStructureTriangleClusterInputNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexFormat` is the [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) of each vertex element.
- `maxGeometryIndexValue` is the maximum geometry index value for any constructed geometry.
- `maxClusterUniqueGeometryCount` is the maximum number of unique values of the geometry index for each cluster or cluster template.
- `maxClusterTriangleCount` is the maximum number of triangles in a cluster or cluster template.
- `maxClusterVertexCount` is the maximum number of unique vertices in the cluster’s index buffer.
- `maxTotalTriangleCount` is the sum of all triangles across all clusters or cluster templates.
- `maxTotalVertexCount` is the maximum number of vertices across all clusters or cluster templates.
- `minPositionTruncateBitCount` is the least value specified in cluster build in [VkClusterAccelerationStructureBuildTriangleClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterInfoNV.html)::`positionTruncateBitCount` or cluster template build in [VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureBuildTriangleClusterTemplateInfoNV.html)::`positionTruncateBitCount`.

### Valid Usage

- The [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-view-format-features) of `vertexFormat` **must** contain [VK\_FORMAT\_FEATURE\_ACCELERATION\_STRUCTURE\_VERTEX\_BUFFER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- `maxClusterTriangleCount` **must** be less than or equal to [VkPhysicalDeviceClusterAccelerationStructurePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceClusterAccelerationStructurePropertiesNV.html)::`maxTrianglesPerCluster`
- `maxClusterVertexCount` **must** be less than or equal to [VkPhysicalDeviceClusterAccelerationStructurePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceClusterAccelerationStructurePropertiesNV.html)::`maxVerticesPerCluster`
- `minPositionTruncateBitCount` **must** be less than or equal to `32`

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkClusterAccelerationStructureOpInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureOpInputNV.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
