[**VkStridedDeviceAddressNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html) — Structure specifying a device address with a stride

The [VkStridedDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressNV.html) structure is defined as:

```c
// Provided by VK_NV_cluster_acceleration_structure
typedef struct VkStridedDeviceAddressNV {
    VkDeviceAddress startAddress;
    VkDeviceSize strideInBytes;
} VkStridedDeviceAddressNV;
```

## Members

- `startAddress` is the device address (as returned by the [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html) command) at which the region starts, or zero if the region is unused.
- `strideInBytes` is the byte stride between consecutive elements. Only the bottom 32 bits are used. The field is 64 bits to ensure consistent alignment across all containing structures.

## See Also

[VK\_NV\_cluster\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cluster_acceleration_structure.html), [VkBuildPartitionedAccelerationStructureIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildPartitionedAccelerationStructureIndirectCommandNV.html), [VkClusterAccelerationStructureInstantiateClusterInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkClusterAccelerationStructureInstantiateClusterInfoNV.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
