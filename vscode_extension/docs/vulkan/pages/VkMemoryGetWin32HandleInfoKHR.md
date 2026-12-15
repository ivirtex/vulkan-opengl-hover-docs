[**VkMemoryGetWin32HandleInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetWin32HandleInfoKHR.html) — Structure describing a Win32 handle memory export operation

The `VkMemoryGetWin32HandleInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_memory_win32
typedef struct VkMemoryGetWin32HandleInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemory memory;
    VkExternalMemoryHandleTypeFlagBits handleType;
} VkMemoryGetWin32HandleInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memory` is the memory object from which the handle will be exported.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of handle requested.

## Description

The properties of the handle returned depend on the value of `handleType`. See [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) for a description of the properties of the defined external memory handle types.

### Valid Usage

- `handleType` **must** have been included in [VkExportMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMemoryAllocateInfo.html)::`handleTypes` when `memory` was created
- If `handleType` is defined as an NT handle, [vkGetMemoryWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryWin32HandleKHR.html) **must** be called no more than once for each valid unique combination of `memory` and `handleType`
- `handleType` **must** be defined as an NT handle or a global share handle

## See Also

[VK\_KHR\_external\_memory\_win32](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_win32.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryWin32HandleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryWin32HandleKHR.html)
