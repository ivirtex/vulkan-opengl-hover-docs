[**VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV.html) — Structure describing sparse address space limits of an implementation

The `VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV` structure is defined as:

```c
// Provided by VK_NV_extended_sparse_address_space
typedef struct VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize extendedSparseAddressSpaceSize;
    VkImageUsageFlags extendedSparseImageUsageFlags;
    VkBufferUsageFlags extendedSparseBufferUsageFlags;
} VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `extendedSparseAddressSpaceSize` is the total amount of address space available, in bytes, for sparse memory resources of all usages if the [`extendedSparseAddressSpace`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-extendedSparseAddressSpace) feature is enabled. This **must** be greater than or equal to `VkPhysicalDeviceLimits`::`sparseAddressSpaceSize`, and the difference in space **must** only be used with usages allowed below. This is an upper bound on the sum of the sizes of all sparse resources, regardless of whether any memory is bound to them.
- `extendedSparseImageUsageFlags` is a bitmask of [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) of usages which **may** allow an implementation to use the full `extendedSparseAddressSpaceSize` space.
- `extendedSparseBufferUsageFlags` is a bitmask of [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) of usages which **may** allow an implementation to use the full `extendedSparseAddressSpaceSize` space.

## Description

If the `VkPhysicalDeviceExtendedSparseAddressSpacePropertiesNV` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_NV\_extended\_sparse\_address\_space](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_extended_sparse_address_space.html), [VkBufferUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
