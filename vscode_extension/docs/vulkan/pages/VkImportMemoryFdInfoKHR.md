[**VkImportMemoryFdInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryFdInfoKHR.html) — Import memory created on the same physical device from a file descriptor

To import memory from a POSIX file descriptor handle, add a [VkImportMemoryFdInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryFdInfoKHR.html) structure to the `pNext` chain of the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure. The `VkImportMemoryFdInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_external_memory_fd
typedef struct VkImportMemoryFdInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryHandleTypeFlagBits handleType;
    int fd;
} VkImportMemoryFdInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the handle type of `fd`.
- `fd` is the external handle to import.

## Description

Importing memory from a file descriptor transfers ownership of the file descriptor from the application to the Vulkan implementation. The application **must** not perform any operations on the file descriptor after a successful import. The imported memory object holds a reference to its payload.

Applications **can** import the same payload into multiple instances of Vulkan, into the same instance from which it was exported, and multiple times into a given Vulkan instance. In all cases, each import operation **must** create a distinct `VkDeviceMemory` object.

### Valid Usage

- If `handleType` is not `0`, it **must** be supported for import, as reported by [VkExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalTensorPropertiesARM.html), [VkExternalImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatProperties.html) or [VkExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalBufferProperties.html)
- The memory from which `fd` was exported **must** have been created on the same underlying physical device as `device`
- If `handleType` is not `0`, it **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_OPAQUE\_FD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_DMA\_BUF\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- If `handleType` is not `0`, `fd` **must** be a valid handle of the type specified by `handleType`
- The memory represented by `fd` **must** have been created from a physical device and driver that is compatible with `device` and `handleType`, as described in [external memory handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-memory-handle-types-compatibility)
- `fd` **must** obey any requirements listed for `handleType` in [external memory handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-memory-handle-types-compatibility)

## See Also

[VK\_KHR\_external\_memory\_fd](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_fd.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
