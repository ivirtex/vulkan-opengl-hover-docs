[**VkExternalTensorPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalTensorPropertiesARM.html) — Structure specifying supported external handle capabilities for a tensor

The `VkExternalTensorPropertiesARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkExternalTensorPropertiesARM {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryProperties externalMemoryProperties;
} VkExternalTensorPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `externalMemoryProperties` is a [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html) structure specifying various capabilities of the external handle type when used with the specified tensor creation parameters.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPhysicalDeviceExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalTensorPropertiesARM.html)
