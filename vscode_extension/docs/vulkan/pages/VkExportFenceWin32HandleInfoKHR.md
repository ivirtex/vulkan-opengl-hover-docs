[**VkExportFenceWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceWin32HandleInfoKHR.html) — Structure specifying additional attributes of Windows handles exported from a fence

To specify additional attributes of NT handles exported from a fence, add a [VkExportFenceWin32HandleInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceWin32HandleInfoKHR.html) structure to the `pNext` chain of the [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html) structure. The `VkExportFenceWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_fence_win32
typedef struct VkExportFenceWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const SECURITY_ATTRIBUTES* pAttributes;
    DWORD dwAccess;
    LPCWSTR name;
} VkExportFenceWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pAttributes` is a pointer to a Windows `SECURITY_ATTRIBUTES` structure specifying security attributes of the handle.
- `dwAccess` is a `DWORD` specifying access rights of the handle.
- `name` is a null-terminated UTF-16 string to associate with the underlying synchronization primitive referenced by NT handles exported from the created fence.

## Description

If [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html) is not included in the same `pNext` chain, this structure is ignored.

If [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html) is included in the `pNext` chain of [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html) with a Windows `handleType`, but either `VkExportFenceWin32HandleInfoKHR` is not included in the `pNext` chain, or it is included but `pAttributes` is `NULL`, default security descriptor values will be used, and child processes created by the application will not inherit the handle, as described in the MSDN documentation for “Synchronization Object Security and Access Rights”1. Further, if the structure is not present, the access rights will be

`DXGI_SHARED_RESOURCE_READ` | `DXGI_SHARED_RESOURCE_WRITE`

for handles of the following types:

[VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html)

1. [https://docs.microsoft.com/en-us/windows/win32/sync/synchronization-object-security-and-access-rights](https://docs.microsoft.com/en-us/windows/win32/sync/synchronization-object-security-and-access-rights)

### Valid Usage

- If [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html)::`handleTypes` does not include [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html), a `VkExportFenceWin32HandleInfoKHR` structure **must** not be included in the `pNext` chain of [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html)

## See Also

[VK\_KHR\_external\_fence\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_win32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
