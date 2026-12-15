[**VkSemaphoreGetZirconHandleInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreGetZirconHandleInfoFUCHSIA.html) — Structure describing a Zircon event handle semaphore export operation

The `VkSemaphoreGetZirconHandleInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_external_semaphore
typedef struct VkSemaphoreGetZirconHandleInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    VkExternalSemaphoreHandleTypeFlagBits handleType;
} VkSemaphoreGetZirconHandleInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is the semaphore from which state will be exported.
- `handleType` is a [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) value specifying the type of handle requested.

## Description

The properties of the Zircon event handle returned depend on the value of `handleType`. See [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) for a description of the properties of the defined external semaphore handle types.

### Valid Usage

- `handleType` **must** have been included in [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html)::`handleTypes` when `semaphore`’s current payload was created
- `semaphore` **must** not currently have its payload replaced by an imported payload as described below in [Importing Semaphore Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing) unless that imported payload’s handle type was included in [VkExternalSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreProperties.html)::`exportFromImportedHandleTypes` for `handleType`
- If `handleType` refers to a handle type with copy payload transference semantics, as defined below in [Importing Semaphore Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing), there **must** be no queue waiting on `semaphore`
- If `handleType` refers to a handle type with copy payload transference semantics, `semaphore` **must** be signaled, or have an associated [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) pending execution
- `handleType` **must** be defined as a Zircon event handle
- `semaphore` **must** have been created with a [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html) of [VK\_SEMAPHORE\_TYPE\_BINARY](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

## See Also

[VK\_FUCHSIA\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_external_semaphore.html), [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetSemaphoreZirconHandleFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreZirconHandleFUCHSIA.html)
