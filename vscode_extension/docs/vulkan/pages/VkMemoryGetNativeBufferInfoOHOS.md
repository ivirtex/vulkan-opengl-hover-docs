[**VkMemoryGetNativeBufferInfoOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetNativeBufferInfoOHOS.html) — Structure describing an Open Harmony OS native buffer memory export operation

The `VkMemoryGetNativeBufferInfoOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkMemoryGetNativeBufferInfoOHOS {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemory memory;
} VkMemoryGetNativeBufferInfoOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `memory` is a valid `VkDeviceMemory` object from which the Open Harmony OS native buffer will be exported.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetMemoryNativeBufferOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryNativeBufferOHOS.html)
