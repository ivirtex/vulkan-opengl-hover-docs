[**VkImportMemoryMetalHandleInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryMetalHandleInfoEXT.html) — Import Metal memory created on the same physical device

To import memory from a Metal handle, add a [VkImportMemoryMetalHandleInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMemoryMetalHandleInfoEXT.html) structure to the `pNext` chain of the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure.

The `VkImportMemoryMetalHandleInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_external_memory_metal
typedef struct VkImportMemoryMetalHandleInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkExternalMemoryHandleTypeFlagBits handleType;
    void* handle;
} VkImportMemoryMetalHandleInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `handleType` is a [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html) value specifying the type of `handle`.
- `handle` is `NULL` or the external handle to import.

## Description

Importing memory object payloads from Metal handles shares the ownership of the handle to the Vulkan implementation.

Applications **can** import the same payload into multiple instances of Vulkan, into the same instance from which it was exported, and multiple times into a given Vulkan instance. In all cases, each import operation **must** create a distinct `VkDeviceMemory` object.

### Valid Usage

- If `handleType` is not `0`, it **must** be supported for import, as reported by [VkExternalImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatProperties.html) or [VkExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalBufferProperties.html)
- The memory from which `handle` was exported **must** have been created on the same underlying physical device as `device`
- If `handleType` is not `0`, it **must** be [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLBUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLTEXTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html) or [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_MTLHEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- If `handleType` is not `0`, `handle` **must** be a valid non-NULL handle of the type specified by `handleType`
- `handle` **must** obey any requirements listed for `handleType` in [external memory handle types compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#external-memory-handle-types-compatibility)

## See Also

[VK\_EXT\_external\_memory\_metal](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_external_memory_metal.html), [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
