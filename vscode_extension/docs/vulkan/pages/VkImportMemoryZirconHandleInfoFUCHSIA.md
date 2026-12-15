[**VkImportMemoryZirconHandleInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryZirconHandleInfoFUCHSIA.html) — Structure specifying import parameters for Zircon handle to external memory

The `VkImportMemoryZirconHandleInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_external_memory
typedef struct VkImportMemoryZirconHandleInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryHandleTypeFlagBits handleType;
    zx_handle_t handle;
} VkImportMemoryZirconHandleInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of `handle`.
- `handle` is a `zx_handle_t` (Zircon) handle to the external memory.

### Valid Usage

- `handleType` **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ZIRCON\_VMO\_BIT\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- `handle` **must** be a valid VMO handle

## See Also

[VK\_FUCHSIA\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_memory.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
