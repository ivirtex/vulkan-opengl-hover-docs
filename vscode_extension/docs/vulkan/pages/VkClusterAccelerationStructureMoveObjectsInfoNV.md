[**VkClusterAccelerationStructureMoveObjectsInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureMoveObjectsInfoNV.html) — Parameters describing move operation for a cluster acceleration structure

The [VkClusterAccelerationStructureMoveObjectsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureMoveObjectsInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkClusterAccelerationStructureMoveObjectsInfoNV {
    VkDeviceAddress srcAccelerationStructure;
} VkClusterAccelerationStructureMoveObjectsInfoNV;
```

## Members

- `srcAccelerationStructure` is the device address of the source cluster acceleration structure that will be moved.

### Valid Usage

- `srcAccelerationStructure` **must** be a type of [cluster acceleration structure](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#cluster-geometry)

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
