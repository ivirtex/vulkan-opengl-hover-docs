[**VkImportScreenBufferInfoQNX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportScreenBufferInfoQNX.html) — Import memory from a QNX Screen buffer

To import memory created outside of the current Vulkan instance from a QNX Screen buffer, add a `VkImportScreenBufferInfoQNX` structure to the `pNext` chain of the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure. The `VkImportScreenBufferInfoQNX` structure is defined as:

```c
// Provided by VK_QNX_external_memory_screen_buffer
typedef struct VkImportScreenBufferInfoQNX {
    VkStructureType sType;
    const void* pNext;
    struct _screen_buffer* buffer;
} VkImportScreenBufferInfoQNX;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `buffer` is a pointer to a `struct` `_screen_buffer`, the QNX Screen buffer to import.

## Description

The implementation **may** not acquire a reference to the imported Screen buffer. Therefore, the application **must** ensure that the object referred to by `buffer` stays valid as long as the device memory to which it is imported is being used.

### Valid Usage

- If `buffer` is not `NULL`, QNX Screen Buffers **must** be supported for import, as reported by [VkExternalImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatProperties.html) or [VkExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalBufferProperties.html)
- If `buffer` is not `NULL`, it **must** be a pointer to a [valid QNX Screen buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-screen-buffer-validity)

## See Also

[VK\_QNX\_external\_memory\_screen\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QNX_external_memory_screen_buffer.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
