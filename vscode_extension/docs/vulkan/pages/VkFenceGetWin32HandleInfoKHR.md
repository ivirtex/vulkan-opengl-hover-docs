[**VkFenceGetWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceGetWin32HandleInfoKHR.html) — Structure describing a Win32 handle fence export operation

The `VkFenceGetWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_fence_win32
typedef struct VkFenceGetWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkFence fence;
    VkExternalFenceHandleTypeFlagBits handleType;
} VkFenceGetWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `fence` is the fence from which state will be exported.
- `handleType` is a [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) value specifying the type of handle requested.

## Description

The properties of the handle returned depend on the value of `handleType`. See [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html) for a description of the properties of the defined external fence handle types.

### Valid Usage

- `handleType` **must** have been included in [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html)::`handleTypes` when the `fence`’s current payload was created
- If `handleType` is defined as an NT handle, [vkGetFenceWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceWin32HandleKHR.html) **must** be called no more than once for each valid unique combination of `fence` and `handleType`
- `fence` **must** not currently have its payload replaced by an imported payload as described below in [Importing Fence Payloads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-importing) unless that imported payload’s handle type was included in [VkExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html)::`exportFromImportedHandleTypes` for `handleType`
- If `handleType` refers to a handle type with copy payload transference semantics, `fence` **must** be signaled, or have an associated [fence signal operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-signaling) pending execution
- `handleType` **must** be defined as an NT handle or a global share handle

## See Also

[VK\_KHR\_external\_fence\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_win32.html), [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetFenceWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFenceWin32HandleKHR.html)
