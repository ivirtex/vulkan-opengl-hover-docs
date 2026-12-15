[**VkFormatProperties2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html) — Structure specifying image format properties

The `VkFormatProperties2` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkFormatProperties2 {
    VkStructureType sType;
    void* pNext;
    VkFormatProperties formatProperties;
} VkFormatProperties2;
```

```c
// Provided by VK_KHR_get_physical_device_properties2
// Equivalent to VkFormatProperties2
typedef VkFormatProperties2 VkFormatProperties2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `formatProperties` is a [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html) structure describing features supported by the requested format.

## See Also

[VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html), [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html)
