[**VkImportNativeBufferInfoOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportNativeBufferInfoOHOS.html) — Import memory from an Open Harmony OS hardware buffer

To import memory created outside of the current Vulkan instance from an Open Harmony OS native buffer, add a `VkImportNativeBufferInfoOHOS` structure to the `pNext` chain of the [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html) structure. The `VkImportNativeBufferInfoOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkImportNativeBufferInfoOHOS {
    VkStructureType sType;
    const void* pNext;
    struct OH_NativeBuffer* buffer;
} VkImportNativeBufferInfoOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `buffer` is a pointer to a [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html) structure.

## Description

A reference to the imported native buffer should be acquired by the implementation if the [vkAllocateMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateMemory.html) command succeeds. Then the reference **must** be released when the device memory object is freed. If the command fails, the implementation **must** not retain a reference.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
