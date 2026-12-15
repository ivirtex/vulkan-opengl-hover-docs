[**VkNativeBufferPropertiesOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html) — Properties of external memory Open Harmony OS native buffer

The `VkNativeBufferPropertiesOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkNativeBufferPropertiesOHOS {
    VkStructureType sType;
    void* pNext;
    VkDeviceSize allocationSize;
    uint32_t memoryTypeBits;
} VkNativeBufferPropertiesOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `allocationSize` is the size of the external memory.
- `memoryTypeBits` is a bitmask containing one bit set for every memory type which the specified Open Harmony OS native buffer **can** be imported as.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetNativeBufferPropertiesOHOS.html)
