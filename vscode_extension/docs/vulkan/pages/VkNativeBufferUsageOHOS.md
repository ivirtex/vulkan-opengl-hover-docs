[**VkNativeBufferUsageOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferUsageOHOS.html) — The usage list of the OH_NativeBuffer object

To obtain optimal Open Harmony OS native buffer usage flags for specific image creation parameters, add a `VkNativeBufferUsageOHOS` structure to the `pNext` chain of a [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html) structure passed to [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html).

The `VkNativeBufferUsageOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkNativeBufferUsageOHOS {
    VkStructureType sType;
    void* pNext;
    uint64_t OHOSNativeBufferUsage;
} VkNativeBufferUsageOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `OHOSNativeBufferUsage` returns the Open Harmony OS buffer usage flags.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
