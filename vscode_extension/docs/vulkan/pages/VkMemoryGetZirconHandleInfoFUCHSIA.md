[**VkMemoryGetZirconHandleInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetZirconHandleInfoFUCHSIA.html) — Structure specifying export parameters for Zircon handle to device memory

`VkMemoryGetZirconHandleInfoFUCHSIA` is defined as:

```c
// Provided by VK_FUCHSIA_external_memory
typedef struct VkMemoryGetZirconHandleInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemory memory;
    VkExternalMemoryHandleTypeFlagBits handleType;
} VkMemoryGetZirconHandleInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memory` is the [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) being exported.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of the handle pointed to by [vkGetMemoryZirconHandleFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandleFUCHSIA.html)::`pZirconHandle`.

### Valid Usage

- `handleType` **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ZIRCON\_VMO\_BIT\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- `handleType` **must** have been included in the `handleTypes` field of the `VkExportMemoryAllocateInfo` structure when the external memory was allocated

## See Also

[VK\_FUCHSIA\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryZirconHandleFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryZirconHandleFUCHSIA.html)
