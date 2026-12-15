[**VkSparseImageFormatProperties2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html) — Structure specifying sparse image format properties

The `VkSparseImageFormatProperties2` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkSparseImageFormatProperties2 {
    VkStructureType sType;
    void* pNext;
    VkSparseImageFormatProperties properties;
} VkSparseImageFormatProperties2;
```

```c
// Provided by VK_KHR_get_physical_device_properties2
// Equivalent to VkSparseImageFormatProperties2
typedef VkSparseImageFormatProperties2 VkSparseImageFormatProperties2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `properties` is a [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html) structure which is populated with the same values as in [vkGetPhysicalDeviceSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties.html).

## See Also

[VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkSparseImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties2.html), [vkGetPhysicalDeviceSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties2.html)
