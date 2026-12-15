[**VkImportSemaphoreZirconHandleInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreZirconHandleInfoFUCHSIA.html) — Structure specifying Zircon event handle to import to a semaphore

The `VkImportSemaphoreZirconHandleInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_external_semaphore
typedef struct VkImportSemaphoreZirconHandleInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    VkSemaphoreImportFlags flags;
    VkExternalSemaphoreHandleTypeFlagBits handleType;
    zx_handle_t zirconHandle;
} VkImportSemaphoreZirconHandleInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is the semaphore into which the payload will be imported.
- `flags` is a bitmask of [VkSemaphoreImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBits.html) specifying additional parameters for the semaphore payload import operation.
- `handleType` is a [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) value specifying the type of `zirconHandle`.
- `zirconHandle` is the external handle to import.

## Description

The handle types supported by `handleType` are:

| Handle Type | Transference | Permanence Supported |
|---|---|---|
| [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_ZIRCON\_EVENT\_BIT\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) | Reference | Temporary,Permanent |

Table 1. Handle Types Supported by `VkImportSemaphoreZirconHandleInfoFUCHSIA`

### Valid Usage

- `handleType` **must** be a value included in the [Handle Types Supported by `VkImportSemaphoreZirconHandleInfoFUCHSIA`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphore-handletypes-fuchsia) table
- `zirconHandle` **must** obey any requirements listed for `handleType` in [external semaphore handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-semaphore-handle-types-compatibility)
- `zirconHandle` **must** have `ZX_RIGHTS_BASIC` and `ZX_RIGHTS_SIGNAL` rights
- The [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`semaphoreType` field **must** not be [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

### Host Synchronization

- Host access to `semaphore` **must** be externally synchronized

## See Also

[VK\_FUCHSIA\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_semaphore.html), [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkSemaphoreImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkImportSemaphoreZirconHandleFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportSemaphoreZirconHandleFUCHSIA.html)
