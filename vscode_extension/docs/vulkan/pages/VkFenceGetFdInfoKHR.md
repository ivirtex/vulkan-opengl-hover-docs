[**VkFenceGetFdInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetFdInfoKHR.html) — Structure describing a POSIX FD fence export operation

The `VkFenceGetFdInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_fence_fd
typedef struct VkFenceGetFdInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkFence fence;
    VkExternalFenceHandleTypeFlagBits handleType;
} VkFenceGetFdInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fence` is the fence from which state will be exported.
- `handleType` is a [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) value specifying the type of handle requested.

## Description

The properties of the file descriptor returned depend on the value of `handleType`. See [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) for a description of the properties of the defined external fence handle types.

### Valid Usage

- `handleType` **must** have been included in [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html)::`handleTypes` when `fence`’s current payload was created
- If `handleType` refers to a handle type with copy payload transference semantics, `fence` **must** be signaled, or have an associated [fence signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-signaling) pending execution
- `fence` **must** not currently have its payload replaced by an imported payload as described below in [Importing Fence Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-importing) unless that imported payload’s handle type was included in [VkExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html)::`exportFromImportedHandleTypes` for `handleType`
- `handleType` **must** be defined as a POSIX file descriptor handle

### Host Synchronization

- Host access to `fence` **must** be externally synchronized

## See Also

[VK\_KHR\_external\_fence\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_fd.html), [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetFenceFdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceFdKHR.html)
