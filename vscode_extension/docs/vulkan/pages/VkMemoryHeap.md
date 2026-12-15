[**VkMemoryHeap**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) — Structure specifying a memory heap

The `VkMemoryHeap` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkMemoryHeap {
    VkDeviceSize size;
    VkMemoryHeapFlags flags;
} VkMemoryHeap;
```

## Members

- `size` is the total memory size in bytes in the heap.
- `flags` is a bitmask of [VkMemoryHeapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) specifying attribute flags for the heap.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkMemoryHeapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlags.html), [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)
