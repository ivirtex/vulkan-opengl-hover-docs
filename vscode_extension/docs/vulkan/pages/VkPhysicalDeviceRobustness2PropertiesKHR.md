[**VkPhysicalDeviceRobustness2PropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRobustness2PropertiesKHR.html) — Structure describing robust buffer access properties supported by an implementation

The `VkPhysicalDeviceRobustness2PropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_robustness2
typedef struct VkPhysicalDeviceRobustness2PropertiesKHR {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize robustStorageBufferAccessSizeAlignment;
    VkDeviceSize robustUniformBufferAccessSizeAlignment;
} VkPhysicalDeviceRobustness2PropertiesKHR;
```

```c
// Provided by VK_EXT_robustness2
// Equivalent to VkPhysicalDeviceRobustness2PropertiesKHR
typedef VkPhysicalDeviceRobustness2PropertiesKHR VkPhysicalDeviceRobustness2PropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `robustStorageBufferAccessSizeAlignment` is the number of bytes that the range of a storage buffer descriptor is rounded up to when used for bounds-checking when the [`robustBufferAccess2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-robustBufferAccess2) feature is enabled. This value **must** be either 1 or 4.
- `robustUniformBufferAccessSizeAlignment` is the number of bytes that the range of a uniform buffer descriptor is rounded up to when used for bounds-checking when the [`robustBufferAccess2`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-robustBufferAccess2) feature is enabled. This value **must** be a power of two in the range \[1, 256].

## Description

If the `VkPhysicalDeviceRobustness2PropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_robustness2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_robustness2.html), [VK\_KHR\_robustness2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_robustness2.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
