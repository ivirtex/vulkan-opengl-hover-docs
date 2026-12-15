[**VkImportSemaphoreFdInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportSemaphoreFdInfoKHR.html) — Structure specifying POSIX file descriptor to import to a semaphore

The `VkImportSemaphoreFdInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_semaphore_fd
typedef struct VkImportSemaphoreFdInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    VkSemaphoreImportFlags flags;
    VkExternalSemaphoreHandleTypeFlagBits handleType;
    int fd;
} VkImportSemaphoreFdInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is the semaphore into which the payload will be imported.
- `flags` is a bitmask of [VkSemaphoreImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBits.html) specifying additional parameters for the semaphore payload import operation.
- `handleType` is a [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html) value specifying the type of `fd`.
- `fd` is the external handle to import.

## Description

The handle types supported by `handleType` are:

| Handle Type | Transference | Permanence Supported |
|---|---|---|
| [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) | Reference | Temporary,Permanent |
| [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) | Copy | Temporary |
| [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) | Reference | Permanent |

Table 1. Handle Types Supported by `VkImportSemaphoreFdInfoKHR`

### Valid Usage

- `handleType` **must** be a value included in the [Handle Types Supported by `VkImportSemaphoreFdInfoKHR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-semaphore-handletypes-fd) table
- `fd` **must** obey any requirements listed for `handleType` in [external semaphore handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-semaphore-handle-types-compatibility)
- If `handleType` is [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html)::`flags` field **must** match that of the semaphore from which `fd` was exported
- If `handleType` refers to a handle type with copy payload transference semantics, `flags` **must** contain [VK\_SEMAPHORE\_IMPORT\_TEMPORARY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBitsKHR.html)
- If `handleType` is [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`semaphoreType` field **must** match that of the semaphore from which `fd` was exported
- If `flags` contains [VK\_SEMAPHORE\_IMPORT\_TEMPORARY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBitsKHR.html), the [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`semaphoreType` field of the semaphore from which `fd` was exported **must** not be [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- If `handleType` is [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreDrmSyncobjFeaturesEXT.html)::`externalSemaphoreDrmSyncobj` feature **must** be enabled
- If `handleType` is [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_DRM\_SYNCOBJ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`semaphoreType` field **must** be [VK\_SEMAPHORE\_TYPE\_TIMELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)

If `handleType` is [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html), the special value `-1` for `fd` is treated like a valid sync file descriptor referring to an object that has already signaled. The import operation will succeed and the `VkSemaphore` will have a temporarily imported payload as if a valid file descriptor had been provided.

> This special behavior for importing an invalid sync file descriptor allows easier interoperability with other system APIs which use the convention that an invalid sync file descriptor represents work that has already completed and does not need to be waited for. It is consistent with the option for implementations to return a `-1` file descriptor when exporting a [VK\_EXTERNAL\_SEMAPHORE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBitsKHR.html) from a `VkSemaphore` which is signaled.

### Host Synchronization

- Host access to `semaphore` **must** be externally synchronized

## See Also

[VK\_KHR\_external\_semaphore\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_fd.html), [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkSemaphoreImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkImportSemaphoreFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportSemaphoreFdKHR.html)
