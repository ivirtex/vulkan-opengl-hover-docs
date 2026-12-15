[**VkImportFenceWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceWin32HandleInfoKHR.html) — (None)

The `VkImportFenceWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_fence_win32
typedef struct VkImportFenceWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkFence fence;
    VkFenceImportFlags flags;
    VkExternalFenceHandleTypeFlagBits handleType;
    HANDLE handle;
    LPCWSTR name;
} VkImportFenceWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fence` is the fence into which the state will be imported.
- `flags` is a bitmask of [VkFenceImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBits.html) specifying additional parameters for the fence payload import operation.
- `handleType` is a [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) value specifying the type of `handle`.
- `handle` is `NULL` or the external handle to import.
- `name` is `NULL` or a null-terminated UTF-16 string naming the underlying synchronization primitive to import.

## Description

The handle types supported by `handleType` are:

| Handle Type | Transference | Permanence Supported |
|---|---|---|
| [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) | Reference | Temporary,Permanent |
| [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_KMT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) | Reference | Temporary,Permanent |

Table 1. Handle Types Supported by `VkImportFenceWin32HandleInfoKHR`

### Valid Usage

- `handleType` **must** be a value included in the [Handle Types Supported by `VkImportFenceWin32HandleInfoKHR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fence-handletypes-win32) table
- If `handleType` is not [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_WIN32\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html), `name` **must** be `NULL`
- If `handle` is `NULL`, `name` **must** name a valid synchronization primitive of the type specified by `handleType`
- If `name` is `NULL`, `handle` **must** be a valid handle of the type specified by `handleType`
- If `handle` is not `NULL`, `name` **must** be `NULL`
- If `handle` is not `NULL`, it **must** obey any requirements listed for `handleType` in [external fence handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-fence-handle-types-compatibility)
- If `name` is not `NULL`, it **must** obey any requirements listed for `handleType` in [external fence handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-fence-handle-types-compatibility)

### Host Synchronization

- Host access to `fence` **must** be externally synchronized

## See Also

[VK\_KHR\_external\_fence\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_win32.html), [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkFenceImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkImportFenceWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceWin32HandleKHR.html)
