[**VkMemoryHeapFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) — Bitmask specifying attribute flags for a heap

Bits which **may** be set in [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html)::`flags`, indicating attribute flags for the heap, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkMemoryHeapFlagBits {
    VK_MEMORY_HEAP_DEVICE_LOCAL_BIT = 0x00000001,
  // Provided by VK_VERSION_1_1
    VK_MEMORY_HEAP_MULTI_INSTANCE_BIT = 0x00000002,
  // Provided by VK_QCOM_tile_memory_heap
    VK_MEMORY_HEAP_TILE_MEMORY_BIT_QCOM = 0x00000008,
  // Provided by VK_KHR_device_group_creation
    VK_MEMORY_HEAP_MULTI_INSTANCE_BIT_KHR = VK_MEMORY_HEAP_MULTI_INSTANCE_BIT,
} VkMemoryHeapFlagBits;
```

## Description

- [VK\_MEMORY\_HEAP\_DEVICE\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) specifies that the heap corresponds to device-local memory. Device-local memory **may** have different performance characteristics than host-local memory, and **may** support different memory property flags.
- [VK\_MEMORY\_HEAP\_MULTI\_INSTANCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) specifies that in a logical device representing more than one physical device, there is a per-physical device instance of the heap memory. By default, an allocation from such a heap will be replicated to each physical device’s instance of the heap.
- [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) bit specifies that the heap corresponds to tile memory.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkMemoryHeapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlags.html)
