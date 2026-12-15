[**VkExportMemoryAllocateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMemoryAllocateInfoNV.html) — Specify memory handle types that may be exported

The [VkExportMemoryAllocateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMemoryAllocateInfoNV.html) structure is defined as:

```c
// Provided by VK_NV_external_memory
typedef struct VkExportMemoryAllocateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryHandleTypeFlagsNV handleTypes;
} VkExportMemoryAllocateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleTypes` is a bitmask of [VkExternalMemoryHandleTypeFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsNV.html) specifying one or more memory handle types that **may** be exported. Multiple handle types **may** be requested for the same allocation as long as they are compatible, as reported by [vkGetPhysicalDeviceExternalImageFormatPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalImageFormatPropertiesNV.html).

## See Also

[VK\_NV\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory.html), [VkExternalMemoryHandleTypeFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
