[**VkClusterAccelerationStructureInstantiateClusterInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInstantiateClusterInfoNV.html) — Parameters describing instantiate operation for a template cluster acceleration structure

The [VkClusterAccelerationStructureInstantiateClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInstantiateClusterInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureInstantiateClusterInfoNV {
    uint32_t clusterIdOffset;
    uint32_t geometryIndexOffset:24;
    uint32_t reserved:8;
    VkDeviceAddress clusterTemplateAddress;
    VkStridedDeviceAddressNV vertexBuffer;
} VkClusterAccelerationStructureInstantiateClusterInfoNV;
```

## Members

- `clusterIdOffset` is an unsigned offset applied to the `clusterID` value stored in the cluster template.
- `geometryIndexOffset` is a signed offset applied to the geometry index of each triangle.
- `reserved` is reserved for future use.
- `clusterTemplateAddress` is the address of a previously built cluster template.
- `vertexBuffer` is a [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html) structure containing the vertex data for the indexed triangles stored in the cluster template. If the address in [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html) is `0` the vertex data is sourced from the cluster template.

### Valid Usage

- `vertexBuffer` **must** not be `0` if the template was built without vertex data
- The format in `vertexBuffer` **must** match the original format specified in [VkClusterAccelerationStructureTriangleClusterInputNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureTriangleClusterInputNV.html)
- `reserved` **must** be `0`
- The maximum geometry index after using the value in `geometryIndexOffset` **must** be less than [VkPhysicalDeviceClusterAccelerationStructurePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceClusterAccelerationStructurePropertiesNV.html)::`maxClusterGeometryIndex`

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html)
