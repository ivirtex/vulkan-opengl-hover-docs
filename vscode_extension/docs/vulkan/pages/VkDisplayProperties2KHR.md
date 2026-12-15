[**VkDisplayProperties2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayProperties2KHR.html) — Structure describing an available display device

The `VkDisplayProperties2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_display_properties2
typedef struct VkDisplayProperties2KHR {
    VkStructureType sType;
    void* pNext;
    VkDisplayPropertiesKHR displayProperties;
} VkDisplayProperties2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `displayProperties` is a [VkDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPropertiesKHR.html) structure.

## See Also

[VK\_KHR\_get\_display\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_display_properties2.html), [VkDisplayPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPropertiesKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceDisplayProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDisplayProperties2KHR.html)
