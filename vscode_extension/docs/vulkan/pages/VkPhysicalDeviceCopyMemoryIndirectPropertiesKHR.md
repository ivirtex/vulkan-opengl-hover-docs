[**VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR.html) — Structure describing supported queues for indirect copy

The `VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_copy_memory_indirect
typedef struct VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkQueueFlags supportedQueues;
} VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR;
```

```c
// Provided by VK_NV_copy_memory_indirect
// Equivalent to VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR
typedef VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR VkPhysicalDeviceCopyMemoryIndirectPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `supportedQueues` is a bitmask of [VkQueueFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) indicating the types of queues on which [indirect copy commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#indirect-copies) are supported. If a queue family supports any of the bits set in `supportedQueues`, then it **must** support at least one [indirect copy command](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#indirect-copies).

## Description

If the [`indirectMemoryCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indirectMemoryCopy) or [`indirectMemoryToImageCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-indirectMemoryToImageCopy) feature is supported, `supportedQueues` **must** return at least one supported queue type.

If the `VkPhysicalDeviceCopyMemoryIndirectPropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VK\_NV\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_copy_memory_indirect.html), [VkQueueFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
