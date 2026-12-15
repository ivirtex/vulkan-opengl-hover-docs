[**VkDisplayPlaneProperties2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneProperties2KHR.html) — Structure describing an available display plane

The `VkDisplayPlaneProperties2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_display_properties2
typedef struct VkDisplayPlaneProperties2KHR {
    VkStructureType sType;
    void* pNext;
    VkDisplayPlanePropertiesKHR displayPlaneProperties;
} VkDisplayPlaneProperties2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `displayPlaneProperties` is a [VkDisplayPlanePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlanePropertiesKHR.html) structure.

## See Also

[VK\_KHR\_get\_display\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_display_properties2.html), [VkDisplayPlanePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlanePropertiesKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceDisplayPlaneProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayPlaneProperties2KHR.html)
