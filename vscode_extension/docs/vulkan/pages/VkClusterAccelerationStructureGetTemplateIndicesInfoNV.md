[**VkClusterAccelerationStructureGetTemplateIndicesInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGetTemplateIndicesInfoNV.html) — Parameters describing addresses of cluster template acceleration structure whose index data is requested

The [VkClusterAccelerationStructureGetTemplateIndicesInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureGetTemplateIndicesInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureGetTemplateIndicesInfoNV {
    VkDeviceAddress clusterTemplateAddress;
} VkClusterAccelerationStructureGetTemplateIndicesInfoNV;
```

## Members

- `clusterTemplateAddress` is the device address of the cluster template acceleration structure whose index data is being fetched.

### Valid Usage

- `clusterTemplateAddress` **must** be a [template cluster acceleration structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-clas-template)

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
