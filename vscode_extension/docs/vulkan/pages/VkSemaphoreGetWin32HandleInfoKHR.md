[**VkSemaphoreGetWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreGetWin32HandleInfoKHR.html) — Structure describing a Win32 handle semaphore export operation

The `VkSemaphoreGetWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_semaphore_win32
typedef struct VkSemaphoreGetWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    VkExternalSemaphoreHandleTypeFlagBits handleType;
} VkSemaphoreGetWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is the semaphore from which state will be exported.
- `handleType` is a [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) value specifying the type of handle requested.

## Description

The properties of the handle returned depend on the value of `handleType`. See [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) for a description of the properties of the defined external semaphore handle types.

### Valid Usage

- `handleType` **must** have been included in [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html)::`handleTypes` when the `semaphore`’s current payload was created
- If `handleType` is defined as an NT handle, [vkGetSemaphoreWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreWin32HandleKHR.html) **must** be called no more than once for each valid unique combination of `semaphore` and `handleType`
- `semaphore` **must** not currently have its payload replaced by an imported payload as described below in [Importing Semaphore Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing) unless that imported payload’s handle type was included in [VkExternalSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreProperties.html)::`exportFromImportedHandleTypes` for `handleType`
- If `handleType` refers to a handle type with copy payload transference semantics, as defined below in [Importing Semaphore Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-importing), there **must** be no queue waiting on `semaphore`
- If `handleType` refers to a handle type with copy payload transference semantics, `semaphore` **must** be signaled, or have an associated [semaphore signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphores-signaling) pending execution
- `handleType` **must** be defined as an NT handle or a global share handle

## See Also

[VK\_KHR\_external\_semaphore\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_win32.html), [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetSemaphoreWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreWin32HandleKHR.html)
