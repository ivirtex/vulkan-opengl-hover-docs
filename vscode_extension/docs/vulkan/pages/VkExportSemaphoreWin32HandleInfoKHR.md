[**VkExportSemaphoreWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreWin32HandleInfoKHR.html) — Structure specifying additional attributes of Windows handles exported from a semaphore

To specify additional attributes of NT handles exported from a semaphore, add a `VkExportSemaphoreWin32HandleInfoKHR` structure to the `pNext` chain of the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) structure. The `VkExportSemaphoreWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_semaphore_win32
typedef struct VkExportSemaphoreWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const SECURITY_ATTRIBUTES* pAttributes;
    DWORD dwAccess;
    LPCWSTR name;
} VkExportSemaphoreWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pAttributes` is a pointer to a Windows `SECURITY_ATTRIBUTES` structure specifying security attributes of the handle.
- `dwAccess` is a `DWORD` specifying access rights of the handle.
- `name` is a null-terminated UTF-16 string to associate with the underlying synchronization primitive referenced by NT handles exported from the created semaphore.

## Description

If [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html) is not included in the same `pNext` chain, this structure is ignored.

If [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html) is included in the `pNext` chain of [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) with a Windows `handleType`, but either `VkExportSemaphoreWin32HandleInfoKHR` is not included in the `pNext` chain, or it is included but `pAttributes` is `NULL`, default security descriptor values will be used, and child processes created by the application will not inherit the handle, as described in the MSDN documentation for “Synchronization Object Security and Access Rights”1. Further, if the structure is not present, the access rights used depend on the handle type.

For handles of the following types:

[VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html)

The implementation **must** ensure the access rights allow both signal and wait operations on the semaphore.

For handles of the following types:

[VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_D3D12\_FENCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html)

The access rights **must** be:

`GENERIC_ALL`

1. [https://docs.microsoft.com/en-us/windows/win32/sync/synchronization-object-security-and-access-rights](https://docs.microsoft.com/en-us/windows/win32/sync/synchronization-object-security-and-access-rights)

### Valid Usage

- If [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html)::`handleTypes` does not include [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_D3D12\_FENCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), `VkExportSemaphoreWin32HandleInfoKHR` **must** not be included in the `pNext` chain of [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html)

## See Also

[VK\_KHR\_external\_semaphore\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_win32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
