[**VkPhysicalDeviceMultiDrawPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiDrawPropertiesEXT.html) — Structure describing multidraw limits of an implementation

The `VkPhysicalDeviceMultiDrawPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_multi_draw
typedef struct VkPhysicalDeviceMultiDrawPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t maxMultiDrawCount;
} VkPhysicalDeviceMultiDrawPropertiesEXT;
```

## Members

The members of the `VkPhysicalDeviceMultiDrawPropertiesEXT` structure describe the following features:

## Description

- `maxMultiDrawCount` indicates the maximum number of draw calls which **can** be batched into a single multidraw.

If the `VkPhysicalDeviceMultiDrawPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_multi\_draw](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multi_draw.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
