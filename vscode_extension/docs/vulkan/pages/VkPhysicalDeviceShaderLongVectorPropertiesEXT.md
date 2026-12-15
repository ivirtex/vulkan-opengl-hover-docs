[**VkPhysicalDeviceShaderLongVectorPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderLongVectorPropertiesEXT.html) — Structure describing long vector properties supported by an implementation

The `VkPhysicalDeviceShaderLongVectorPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_shader_long_vector
typedef struct VkPhysicalDeviceShaderLongVectorPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t maxVectorComponents;
} VkPhysicalDeviceShaderLongVectorPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxVectorComponents` indicates the maximum number of components that **can** be in a vector type.

## Description

If the `VkPhysicalDeviceShaderLongVectorPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_shader\_long\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_long_vector.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
