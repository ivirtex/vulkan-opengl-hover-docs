[**VkMemoryType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryType.html) — Structure specifying memory type

The `VkMemoryType` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkMemoryType {
    VkMemoryPropertyFlags propertyFlags;
    uint32_t heapIndex;
} VkMemoryType;
```

## Members

- `heapIndex` describes which memory heap this memory type corresponds to, and **must** be less than `memoryHeapCount` from the [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html) structure.
- `propertyFlags` is a bitmask of [VkMemoryPropertyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) of properties for this memory type.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkMemoryPropertyFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlags.html), [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)
