[**VkDisplayModeProperties2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeProperties2KHR.html) — Structure describing an available display mode

The `VkDisplayModeProperties2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_display_properties2
typedef struct VkDisplayModeProperties2KHR {
    VkStructureType sType;
    void* pNext;
    VkDisplayModePropertiesKHR displayModeProperties;
} VkDisplayModeProperties2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `displayModeProperties` is a [VkDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModePropertiesKHR.html) structure.

## See Also

[VK\_KHR\_get\_display\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_display_properties2.html), [VkDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModePropertiesKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDisplayModeProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayModeProperties2KHR.html)
