[**VkImportFenceFdInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportFenceFdInfoKHR.html) — (None)

The `VkImportFenceFdInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_fence_fd
typedef struct VkImportFenceFdInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkFence fence;
    VkFenceImportFlags flags;
    VkExternalFenceHandleTypeFlagBits handleType;
    int fd;
} VkImportFenceFdInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fence` is the fence into which the payload will be imported.
- `flags` is a bitmask of [VkFenceImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBits.html) specifying additional parameters for the fence payload import operation.
- `handleType` is a [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) value specifying the type of `fd`.
- `fd` is the external handle to import.

## Description

The handle types supported by `handleType` are:

| Handle Type | Transference | Permanence Supported |
|---|---|---|
| [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) | Reference | Temporary,Permanent |
| [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) | Copy | Temporary |

Table 1. Handle Types Supported by `VkImportFenceFdInfoKHR`

### Valid Usage

- `handleType` **must** be a value included in the [Handle Types Supported by `VkImportFenceFdInfoKHR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fence-handletypes-fd) table
- `fd` **must** obey any requirements listed for `handleType` in [external fence handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-fence-handle-types-compatibility)
- If `handleType` refers to a handle type with copy payload transference semantics, `flags` **must** contain [VK\_FENCE\_IMPORT\_TEMPORARY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBitsKHR.html)

If `handleType` is [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html), the special value `-1` for `fd` is treated like a valid sync file descriptor referring to an object that has already signaled. The import operation will succeed and the `VkFence` will have a temporarily imported payload as if a valid file descriptor had been provided.

> This special behavior for importing an invalid sync file descriptor allows easier interoperability with other system APIs which use the convention that an invalid sync file descriptor represents work that has already completed and does not need to be waited for. It is consistent with the option for implementations to return a `-1` file descriptor when exporting a [VK\_EXTERNAL\_FENCE\_HANDLE\_TYPE\_SYNC\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBitsKHR.html) from a `VkFence` which is signaled.

### Host Synchronization

- Host access to `fence` **must** be externally synchronized

## See Also

[VK\_KHR\_external\_fence\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_fd.html), [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkFenceImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkImportFenceFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkImportFenceFdKHR.html)
