[**VkExternalImageFormatProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatProperties.html) — Structure specifying supported external handle properties

The `VkExternalImageFormatProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkExternalImageFormatProperties {
    VkStructureType sType;
    void* pNext;
    VkExternalMemoryProperties externalMemoryProperties;
} VkExternalImageFormatProperties;
```

```c
// Provided by VK_KHR_external_memory_capabilities
// Equivalent to VkExternalImageFormatProperties
typedef VkExternalImageFormatProperties VkExternalImageFormatPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `externalMemoryProperties` is a [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html) structure specifying various capabilities of the external handle type when used with the specified image creation parameters.

## See Also

[VK\_KHR\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_capabilities.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
