[**VkBufferUsageFlags2CreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html) — Extended buffer usage flags

The `VkBufferUsageFlags2CreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkBufferUsageFlags2CreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkBufferUsageFlags2 usage;
} VkBufferUsageFlags2CreateInfo;
```

```c
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
// Equivalent to VkBufferUsageFlags2CreateInfo
typedef VkBufferUsageFlags2CreateInfo VkBufferUsageFlags2CreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `usage` is a bitmask of [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html) specifying allowed usages of the buffer.

## Description

If this structure is included in the `pNext` chain of a buffer creation structure, `usage` is used instead of the corresponding `usage` value passed in that creation structure, allowing additional usage flags to be specified.

If this structure is included in the `pNext` chain of a query structure including [VkBufferUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags.html), the usage flags of the buffer are returned in `flags` of this structure, allowing additional usage flags to be queried. The flags representable in [VkBufferUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags.html) are still returned in the query structure in this case.

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBufferUsageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
